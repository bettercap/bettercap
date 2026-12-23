package run

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

// ROM access. RT3572 and newer use an eFUSE, older parts a plain EEPROM; the
// driver picks at runtime exactly like run_read_eeprom() does.

type sromReader func(addr uint16) (uint16, error)

func (d *Driver) eepromRead2(addr uint16) (uint16, error) {
	var buf [2]byte

	// wIndex is a byte offset, not a word index.
	if err := d.usb.ControlIn(usbReqEEPROMRead, 0, addr*2, buf[:]); err != nil {
		return 0xffff, err
	}

	return binary.LittleEndian.Uint16(buf[:]), nil
}

func (d *Driver) efuseRead2(addr uint16) (uint16, error) {
	return d.efuseRead(addr, 2)
}

// efuseRead ports run_efuse_read(): read one 16-byte block into the
// EFUSE_DATA registers and pick the requested 16-bit word out of it.
func (d *Driver) efuseRead(addr uint16, count int) (uint16, error) {
	tmp, err := d.read(RT3070_EFUSE_CTRL)
	if err != nil {
		return 0, err
	}

	if count == 2 {
		addr *= 2
	}

	tmp &^= RT3070_EFSROM_MODE_MASK | RT3070_EFSROM_AIN_MASK
	tmp |= (uint32(addr) &^ 0xf) << RT3070_EFSROM_AIN_SHIFT
	tmp |= RT3070_EFSROM_KICK

	if err := d.write(RT3070_EFUSE_CTRL, tmp); err != nil {
		return 0, err
	}

	ready := false
	for i := 0; i < 100; i++ {
		if tmp, err = d.read(RT3070_EFUSE_CTRL); err != nil {
			return 0, err
		}
		if tmp&RT3070_EFSROM_KICK == 0 {
			ready = true
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if !ready {
		return 0, fmt.Errorf("run: timeout reading eFUSE")
	}

	if tmp&RT3070_EFUSE_AOUT_MASK == RT3070_EFUSE_AOUT_MASK {
		return 0xffff, nil // address not found
	}

	// Which of the four 32-bit DATA registers holds our word.
	reg := RT3070_EFUSE_DATA3 - (addr & 0xc)
	if tmp, err = d.read(reg); err != nil {
		return 0, err
	}

	tmp >>= 8 * (addr & 0x3)
	if addr&1 != 0 {
		return uint16(tmp >> 16), nil
	}
	return uint16(tmp & 0xffff), nil
}

// readEEPROM ports run_read_eeprom().
func (d *Driver) readEEPROM() error {
	if d.monitorMAC != 0 {
		return d.readBoard53xx()
	}
	read := d.eepromRead2

	// eFUSE vs EEPROM is decided by a bit the boot ROM sets, and by the
	// chip revision (RT3593 is always eFUSE).
	if d.macVer >= 0x3070 {
		if tmp, err := d.read(RT3070_EFUSE_CTRL); err == nil && tmp&RT3070_SEL_EFUSE != 0 {
			read = d.efuseRead2
		}
	}

	d.srom = read

	var val uint16
	var err error
	srom := func(addr uint16) uint16 {
		if err != nil {
			return 0xffff
		}
		val, err = read(addr)
		return val
	}

	// MAC address: three 16-bit words, little endian.
	mac := make(net.HardwareAddr, 6)
	for i := 0; i < 3; i++ {
		w := srom(uint16(RT2860_EEPROM_MAC01) + uint16(i))
		mac[i*2] = byte(w & 0xff)
		mac[i*2+1] = byte(w >> 8)
	}
	if err != nil {
		return err
	}
	d.mac = mac

	// Vendor BBP settings.
	if d.macVer < 0x3593 {
		for i := 0; i < 10; i++ {
			w := srom(uint16(RT2860_EEPROM_BBP_BASE) + uint16(i))
			d.bbp[i].val = byte(w & 0xff)
			d.bbp[i].reg = byte(w >> 8)
		}

		if d.macVer >= 0x3071 {
			for i := 0; i < 10; i++ {
				w := srom(uint16(RT3071_EEPROM_RF_BASE) + uint16(i))
				d.rf[i].val = byte(w & 0xff)
				d.rf[i].reg = byte(w >> 8)
			}
		}
	}

	// Frequency offset.
	if w := srom(RT2860_EEPROM_FREQ_LEDS); w&0xff != 0xff {
		d.freq = uint8(w & 0xff)
	}

	// Antenna / RF revision / chain counts.
	w := srom(RT2860_EEPROM_ANTENNA)
	if w == 0xffff {
		// Broken ROM: use the defaults run_read_eeprom() picks.
		d.rfRev = rt3070RF3020
		d.ntxchains = 1
		d.nrxchains = 1
	} else {
		d.rfRev = (w >> 8) & 0xf
		d.ntxchains = uint8((w >> 4) & 0xf)
		d.nrxchains = uint8(w & 0xf)
	}

	// Chip configuration flags.
	w = srom(RT2860_EEPROM_CONFIG)
	if w>>8 != 0xff {
		d.patchDAC = (w>>15)&1 != 0
	}
	if w&0xff != 0xff {
		d.ext2ghzLNA = (w>>2)&1 != 0
	}

	if err := d.readTxPower(); err != nil {
		return err
	}

	// Per-band TX power compensation from RT2860_EEPROM_DELTAPWR. Each byte
	// carries a 4-bit signed delta when bit 7 (valid) is set; bit 6 is the sign.
	deltaWord := srom(RT2860_EEPROM_DELTAPWR)
	delta2ghz, delta5ghz := int8(0), int8(0)
	if lo := deltaWord & 0xff; lo != 0xff && lo&0x80 != 0 {
		delta2ghz = int8(lo & 0xf)
		if lo&0x40 == 0 {
			delta2ghz = -delta2ghz
		}
	}
	if hi := deltaWord >> 8; hi != 0xff && hi&0x80 != 0 {
		delta5ghz = int8(hi & 0xf)
		if hi&0x40 == 0 {
			delta5ghz = -delta5ghz
		}
	}
	d.delta2ghz, d.delta5ghz = delta2ghz, delta5ghz

	// Per-rate TX power words (5 x 32 bit), programmed into TX_PWR_CFG*.
	// The 40MHz 2GHz/5GHz words apply the per-nibble compensation delta.
	for ridx := 0; ridx < 5; ridx++ {
		lo := srom(uint16(RT2860_EEPROM_RPWR) + uint16(ridx*2))
		hi := srom(uint16(RT2860_EEPROM_RPWR) + uint16(ridx*2+1))
		reg := uint32(lo) | uint32(hi)<<16
		d.txpow20[ridx] = reg
		d.txpow40mhz2g[ridx] = b4inc(reg, delta2ghz)
		d.txpow40mhz5g[ridx] = b4inc(reg, delta5ghz)
	}

	// RSSI offsets per antenna and band.
	if w = srom(RT2860_EEPROM_RSSI1_2GHZ); true {
		d.rssi2ghz[0] = int8(w & 0xff)
		d.rssi2ghz[1] = int8(w >> 8)
	}
	if w = srom(RT2860_EEPROM_RSSI2_2GHZ); d.macVer < 0x3070 {
		d.rssi2ghz[2] = int8(w & 0xff)
	}
	if w = srom(RT2860_EEPROM_RSSI1_5GHZ); true {
		d.rssi5ghz[0] = int8(w & 0xff)
		d.rssi5ghz[1] = int8(w >> 8)
	}
	if w = srom(RT2860_EEPROM_RSSI2_5GHZ); d.macVer != 0x3572 {
		d.rssi5ghz[2] = int8(w & 0xff)
	}

	// RSSI offsets / LNA gains.
	if w = srom(RT2860_EEPROM_RSSI2_2GHZ); d.macVer >= 0x3070 {
		// On RT3070 the low byte is the 2GHz TX mixer gain.
		if w&0xff != 0xff {
			d.txmixgain = uint8(w & 0x7)
		}
		d.lna[2] = uint8(w >> 8)
	}

	if w = srom(RT2860_EEPROM_RSSI2_5GHZ); d.macVer == 0x3572 {
		// On RT3572 the low byte is the 5GHz TX mixer gain.
		if w&0xff != 0xff {
			d.txmixgain5 = uint8(w & 0x7)
		}
	} else {
		d.lna[3] = uint8(w >> 8)
	}

	w = srom(RT2860_EEPROM_LNA)
	d.lna[0] = uint8(w & 0xff)
	d.lna[1] = uint8(w >> 8)

	if d.lna[2] == 0 || d.lna[2] == 0xff {
		d.lna[2] = d.lna[1]
	}
	if d.lna[3] == 0 || d.lna[3] == 0xff {
		d.lna[3] = d.lna[1]
	}

	return err
}

// readTxPower ports run_get_txpower() for the 2.4GHz and 5GHz tables.
func (d *Driver) readTxPower() error {
	var val uint16
	var err error

	for i := 0; i < 14; i += 2 {
		if val, err = d.srom(uint16(RT2860_EEPROM_PWR2GHZ_BASE1) + uint16(i/2)); err != nil {
			// eFUSE parts do not necessarily have this table there.
			break
		}
		d.txpow1[i+0] = int8(val & 0xff)
		d.txpow1[i+1] = int8(val >> 8)

		if val, err = d.srom(uint16(RT2860_EEPROM_PWR2GHZ_BASE2) + uint16(i/2)); err != nil {
			break
		}
		d.txpow2[i+0] = int8(val & 0xff)
		d.txpow2[i+1] = int8(val >> 8)
	}

	if err != nil {
		return err
	}

	// Fix broken entries the same way the reference driver does.
	for i := 0; i < 14; i++ {
		if d.txpow1[i] < 0 || d.txpow1[i] > 31 {
			d.txpow1[i] = 5
		}
		if d.txpow2[i] < 0 || d.txpow2[i] > 31 {
			d.txpow2[i] = 5
		}
	}

	for i := 0; i < 40; i += 2 {
		if val, err = d.srom(uint16(RT2860_EEPROM_PWR5GHZ_BASE1) + uint16(i/2)); err != nil {
			break
		}
		d.txpow1[14+i] = int8(val & 0xff)
		d.txpow1[14+i+1] = int8(val >> 8)

		if val, err = d.srom(uint16(RT2860_EEPROM_PWR5GHZ_BASE2) + uint16(i/2)); err != nil {
			break
		}
		d.txpow2[14+i] = int8(val & 0xff)
		d.txpow2[14+i+1] = int8(val >> 8)
	}

	if err != nil {
		return err
	}

	for i := 0; i < 40; i++ {
		if d.txpow1[14+i] < -7 || d.txpow1[14+i] > 15 {
			d.txpow1[14+i] = 5
		}
		if d.txpow2[14+i] < -7 || d.txpow2[14+i] > 15 {
			d.txpow2[14+i] = 5
		}
	}

	return nil
}

// b4inc ports if_run.c b4inc(): add a signed delta to each 4-bit sub-word of
// a 32-bit per-rate TX power word, clamping each nibble to 0..15.
func b4inc(b32 uint32, delta int8) uint32 {
	for i := 0; i < 8; i++ {
		b4 := int(int8(b32&0xf)) + int(delta)
		if b4 < 0 {
			b4 = 0
		} else if b4 > 0xf {
			b4 = 0xf
		}
		b32 = b32>>4 | uint32(b4)<<28
	}
	return b32
}
