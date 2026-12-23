// SPDX-License-Identifier: GPL-2.0-or-later
package rt73usb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

type board struct {
	eeprom   [eepromSize]byte
	revision uint16
	rf       uint16
	mac      net.HardwareAddr
	freqOff  byte
}

func (b *board) word(i int) uint16 { return binary.LittleEndian.Uint16(b.eeprom[2*i:]) }

func (b *board) identify(r registers) error {
	reg, err := r.read(macCSR0)
	if err != nil {
		return err
	}
	if reg>>4&0xffff != 0x2573 || reg&macCSR0RevisionMask == 0 {
		return fmt.Errorf("rt73usb: invalid RT2573 chip ID %#08x", reg)
	}
	b.revision = uint16(reg & macCSR0RevisionMask)
	rom, err := r.eeprom()
	if err != nil {
		return err
	}
	b.eeprom = rom
	b.mac = bytes.Clone(b.eeprom[2*eepromMACWord : 2*eepromMACWord+6])
	if b.mac[0]&1 != 0 || bytes.Equal(b.mac, make([]byte, 6)) {
		return fmt.Errorf("rt73usb: invalid factory MAC %s", b.mac)
	}
	word := b.word(eepromAntenna)
	if word == 0xffff {
		word = rf5226 << eepromAntRFShift
		binary.LittleEndian.PutUint16(b.eeprom[2*eepromAntenna:], word)
	}
	b.rf = (word & eepromAntRFMask) >> eepromAntRFShift
	if b.rf < rf5226 || b.rf > rf2527 {
		return fmt.Errorf("rt73usb: unsupported RF type %#x", b.rf)
	}
	b.freqOff = byte(b.word(eepromFreq))
	return nil
}

func loadFirmware() ([]byte, error) {
	img, err := firmware.Load("rt73.bin", nil, "rt73usb")
	if err != nil {
		return nil, err
	}
	return img.Data, nil
}

func (b board) initRegisters(r registers) error {
	// Mirror rt73usb_init_registers. Fields are grouped by register.
	if err := r.update(txrxCSR0, txrxCSR0DisableRX|txrxCSR0DropCRC|txrxCSR0DropPhysical|txrxCSR0DropVersion|txrxCSR0AutoTXSeq|txrxCSR0DropACKCTS, txrxCSR0AutoTXSeq); err != nil {
		return err
	}
	// TXRX_CSR1/2/3 BBP report selectors.
	if err := r.write(txrxCSR1, 0x9eaa9eaf); err != nil { // (30,42,30,47) each with VALID
		return err
	}
	if err := r.write(txrxCSR2, 0x8a8b8c8d); err != nil { // (10,11,12,13) each with VALID
		return err
	}
	if err := r.write(txrxCSR3, 0x00858687); err != nil { // (5,6,7) each with VALID
		return err
	}
	if err := r.write(txrxCSR7, 59|53<<8|49<<16|46<<24); err != nil {
		return err
	}
	if err := r.write(txrxCSR8, 44|42<<8|42<<16|42<<24); err != nil {
		return err
	}
	if err := r.write(txrxCSR9, 0); err != nil {
		return err
	}
	if err := r.write(txrxCSR15, 0x0f); err != nil {
		return err
	}
	if err := r.update(macCSR6, 0xfff, 0xfff); err != nil {
		return err
	}
	if err := r.write(macCSR10, 0x718); err != nil {
		return err
	}
	if err := r.sendMode(usbModeWakeup); err != nil {
		return err
	}
	if err := r.write(macCSR13, 0x7f00); err != nil {
		return err
	}
	for _, p := range [][2]uint32{{secCSR0, 0}, {secCSR1, 0}, {secCSR5, 0}} {
		if err := r.write(uint16(p[0]), p[1]); err != nil {
			return err
		}
	}
	phy1 := uint32(0x23b0)
	if b.rf == rf5225 || b.rf == rf2527 {
		phy1 |= 1 << 16
	}
	for _, p := range []struct {
		reg uint16
		val uint32
	}{{phyCSR1, phy1}, {phyCSR5, 0x40a06}, {phyCSR6, 0x80606}, {phyCSR7, 0x408}} {
		if err := r.write(p.reg, p.val); err != nil {
			return err
		}
	}
	if err := r.update(macCSR9, 1<<16, 0); err != nil {
		return err
	}
	for _, reg := range []uint16{0x2400, 0x2500, 0x2600, 0x2700} {
		if err := r.write(reg, 0); err != nil {
			return err
		}
	}
	for _, reg := range []uint16{staCSR0, staCSR1, staCSR2} {
		if _, err := r.read(reg); err != nil {
			return err
		}
	}
	if err := r.update(macCSR1, 0, macCSR1SoftReset|macCSR1BBPReset); err != nil {
		return err
	}
	if err := r.update(macCSR1, macCSR1SoftReset|macCSR1BBPReset, 0); err != nil {
		return err
	}
	return r.update(macCSR1, 0, macCSR1HostReady)
}

func (b board) initBBP(r registers) error {
	for i := 0; i < 100; i++ {
		v, err := r.bbpRead(0)
		if err != nil {
			return err
		}
		if v != 0 && v != 0xff {
			break
		}
		if i == 99 {
			return errors.New("rt73usb: baseband did not wake")
		}
		time.Sleep(10 * time.Microsecond)
	}
	for _, p := range [][2]byte{{3, 0x80}, {15, 0x30}, {21, 0xc8}, {22, 0x38}, {23, 0x06}, {24, 0xfe}, {25, 0x0a}, {26, 0x0d}, {32, 0x0b}, {34, 0x12}, {37, 0x07}, {39, 0xf8}, {41, 0x60}, {53, 0x10}, {54, 0x18}, {60, 0x10}, {61, 0x04}, {62, 0x04}, {75, 0xfe}, {86, 0xfe}, {88, 0xfe}, {90, 0x0f}, {99, 0x00}, {102, 0x16}, {107, 0x04}} {
		if err := r.bbpWrite(p[0], p[1]); err != nil {
			return err
		}
	}
	for i := range eepromBBPSize {
		v := b.word(eepromBBPStart + i)
		if v != 0xffff && v != 0 {
			if err := r.bbpWrite(byte(v>>8)&0x7f, byte(v)); err != nil {
				return err
			}
		}
	}
	return nil
}

// rf2528 2.4 GHz values from rt73usb.c; RF5226 and RF5225 use the same
// 2.4 GHz programming on this family.
var rfBG = [15][5]uint32{
	{}, {1, 0x2c0c, 0x786, 0x68255, 0xfea0b}, {2, 0x2c0c, 0x786, 0x68255, 0xfea1f},
	{3, 0x2c0c, 0x78a, 0x68255, 0xfea0b}, {4, 0x2c0c, 0x78a, 0x68255, 0xfea1f},
	{5, 0x2c0c, 0x78e, 0x68255, 0xfea0b}, {6, 0x2c0c, 0x78e, 0x68255, 0xfea1f},
	{7, 0x2c0c, 0x792, 0x68255, 0xfea0b}, {8, 0x2c0c, 0x792, 0x68255, 0xfea1f},
	{9, 0x2c0c, 0x796, 0x68255, 0xfea0b}, {10, 0x2c0c, 0x796, 0x68255, 0xfea1f},
	{11, 0x2c0c, 0x79a, 0x68255, 0xfea0b}, {12, 0x2c0c, 0x79a, 0x68255, 0xfea1f},
	{13, 0x2c0c, 0x79e, 0x68255, 0xfea0b}, {14, 0x2c0c, 0x7a2, 0x68255, 0xfea13},
}

var rfBG2527 = [15][5]uint32{
	{}, {1, 0x2ccc, 0x4786, 0x68455, 0xffa0b}, {2, 0x2ccc, 0x4786, 0x68455, 0xffa1f},
	{3, 0x2ccc, 0x478a, 0x68455, 0xffa0b}, {4, 0x2ccc, 0x478a, 0x68455, 0xffa1f},
	{5, 0x2ccc, 0x478e, 0x68455, 0xffa0b}, {6, 0x2ccc, 0x478e, 0x68455, 0xffa1f},
	{7, 0x2ccc, 0x4792, 0x68455, 0xffa0b}, {8, 0x2ccc, 0x4792, 0x68455, 0xffa1f},
	{9, 0x2ccc, 0x4796, 0x68455, 0xffa0b}, {10, 0x2ccc, 0x4796, 0x68455, 0xffa1f},
	{11, 0x2ccc, 0x479a, 0x68455, 0xffa0b}, {12, 0x2ccc, 0x479a, 0x68455, 0xffa1f},
	{13, 0x2ccc, 0x479e, 0x68455, 0xffa0b}, {14, 0x2ccc, 0x47a2, 0x68455, 0xffa13},
}

func (b board) tune(r registers, channel int) error {
	if channel < 1 || channel > 14 {
		return fmt.Errorf("rt73usb: unsupported channel %d", channel)
	}
	table := rfBG
	if b.rf == rf5225 || b.rf == rf2527 {
		table = rfBG2527
	}
	values := table[channel]
	smart := b.rf != rf5225 && b.rf != rf2527
	r3, err := r.bbpRead(3)
	if err != nil {
		return err
	}
	if smart {
		r3 |= 1 // BBP_R3_SMART_MODE
	} else {
		r3 &^= 1
	}
	if err := r.bbpWrite(3, r3); err != nil {
		return err
	}
	if err := r.bbpWrite(94, 6); err != nil {
		return err
	}
	rf3 := values[3]&^0x00003e00 | uint32(24)<<9 // default TX power 24
	rf4 := values[4]&^0x0003f000 | uint32(b.freqOff)<<12
	write := func(reg3 uint32) error {
		for word, value := range []uint32{values[1], values[2], reg3, rf4} {
			if err := r.rfWrite(word+1, value); err != nil {
				return err
			}
		}
		return nil
	}
	if err := write(rf3 &^ 4); err != nil {
		return err
	}
	if err := write(rf3 | 4); err != nil {
		return err
	}
	if err := write(rf3 &^ 4); err != nil {
		return err
	}
	time.Sleep(10 * time.Microsecond)
	return nil
}
