// SPDX-License-Identifier: GPL-2.0-or-later
package rt2500usb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"
)

type board struct {
	rom             [EEPROM_SIZE]byte
	revision, rf    uint16
	mac             net.HardwareAddr
	antenna, offset byte
}

func (b *board) word(i int) uint16 { return binary.LittleEndian.Uint16(b.rom[2*i:]) }

func (b *board) identify(r registers) error {
	rev, err := r.read(MAC_CSR0)
	if err != nil {
		return err
	}
	if rev == 0 || rev > 15 {
		return fmt.Errorf("rt2500usb: invalid RT2570 MAC revision %#04x", rev)
	}
	b.revision = rev
	if err := r.transfer(r.usb.ControlIn, usbEEPROMRead, 0, 0, b.rom[:]); err != nil {
		return err
	}
	b.mac = bytes.Clone(b.rom[2*EEPROM_MAC_ADDR_0 : 2*EEPROM_MAC_ADDR_0+6])
	if b.mac[0]&1 != 0 || bytes.Equal(b.mac, make([]byte, 6)) {
		return fmt.Errorf("rt2500usb: invalid factory MAC %s", b.mac)
	}
	antenna := b.word(EEPROM_ANTENNA)
	if antenna == 0xffff {
		// rt2500usb_validate_eeprom defaults a blank antenna word to RF2522 with diversity.
		antenna = 0
	}
	b.rf = antenna >> 11
	if _, ok := channelRF[b.rf]; !ok {
		return fmt.Errorf("rt2500usb: unknown EEPROM RF type %#x", b.rf)
	}
	// BBP R14 encodes antenna A/B and hardware diversity differently from the EEPROM.
	b.antenna = [4]byte{1, 0, 2, 1}[(antenna>>4)&3]
	b.offset = DEFAULT_RSSI_OFFSET
	if v := b.word(EEPROM_CALIBRATE_OFFSET); v != 0xffff {
		b.offset = byte(v)
	}
	return nil
}

func (b *board) initBBP(r registers) error {
	for i := 0; ; i++ {
		v, err := r.bbpRead(0)
		if err != nil {
			return err
		}
		if v != 0 && v != 0xff {
			break
		}
		if i == 19 {
			return errors.New("rt2500usb: baseband did not wake")
		}
		time.Sleep(100 * time.Microsecond)
	}
	for _, p := range bbpDefaults {
		if err := r.bbpWrite(p[0], p[1]); err != nil {
			return err
		}
	}
	for i := range EEPROM_BBP_SIZE {
		v := b.word(EEPROM_BBP_START + i)
		if v != 0 && v != 0xffff {
			if err := r.bbpWrite(byte(v>>8)&0x7f, byte(v)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *board) resetTuner(r registers) error {
	for _, p := range []struct{ reg, word, fallback byte }{
		{24, EEPROM_BBPTUNE_R24, 0x40}, {25, EEPROM_BBPTUNE_R25, 0x40},
		{61, EEPROM_BBPTUNE_R61, 0x60}, {17, EEPROM_BBPTUNE_VGC, 0x40},
	} {
		v := b.word(int(p.word))
		val := byte(v)
		if v == 0xffff {
			val = p.fallback
		}
		if err := r.bbpWrite(p.reg, val); err != nil {
			return err
		}
	}
	return nil
}

func (b *board) tune(r registers, ch int) error {
	if err := r.write(TXRX_CSR2, filter|TXRX_CSR2_DISABLE_RX); err != nil {
		return err
	}
	rf := channelRF[b.rf][ch-1]
	if b.rf == RF2525E {
		if err := r.rfWrite(halfBand2525E[ch-1]); err != nil {
			return err
		}
		if err := r.rfWrite(rf[3]); err != nil {
			return err
		}
	}
	for _, cmd := range rf {
		if cmd != 0 {
			if err := r.rfWrite(cmd); err != nil {
				return err
			}
		}
	}
	if err := r.waitIdle(PHY_CSR10, PHY_CSR10_RF_BUSY); err != nil {
		return err
	}
	if err := b.resetTuner(r); err != nil {
		return err
	}
	v, err := r.bbpRead(14)
	if err != nil {
		return err
	}
	if b.rf == RF2525E {
		v &^= 4
	} // This receiver needs the non-inverted I/Q pair.
	if err := r.bbpWrite(14, v&^3|b.antenna); err != nil {
		return err
	}
	if err := b.resetTuner(r); err != nil {
		return err
	}
	return r.write(TXRX_CSR2, filter)
}
