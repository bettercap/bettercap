// SPDX-License-Identifier: GPL-2.0-or-later
// Protocol derived from Linux rt73usb.c and rt2x00usb.c. See PROVENANCE.md.
package rt73usb

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	usbDeviceMode   = 1
	usbSingleWrite  = 2
	usbSingleRead   = 3
	usbMultiWrite   = 6
	usbMultiRead    = 7
	usbEEPROMRead   = 9
	usbModeFunction = 3
	usbModeFirmware = 8
	usbModeWakeup   = 9

	macCSR0           = 0x3000 // revision bits 0-3, chipset bits 4-19
	macCSR1           = 0x3004 // soft/bbp reset bits 0/1, host-ready bit 2?
	macCSR6           = 0x3018
	macCSR9           = 0x3024
	macCSR10          = 0x3028
	macCSR13          = 0x3034
	macCSR11          = 0x302c
	txrxCSR0          = 0x3040
	txrxCSR1          = 0x3044
	txrxCSR2          = 0x3048
	txrxCSR3          = 0x304c
	txrxCSR4          = 0x3050
	txrxCSR7          = 0x305c
	txrxCSR8          = 0x3060
	txrxCSR9          = 0x3064
	txrxCSR15         = 0x307c
	phyCSR1           = 0x3084
	phyCSR3           = 0x308c
	phyCSR4           = 0x3090
	phyCSR5           = 0x3094
	phyCSR6           = 0x3098
	phyCSR7           = 0x309c
	secCSR0           = 0x30a0
	secCSR1           = 0x30a4
	secCSR5           = 0x30b4
	staCSR0           = 0x30c0
	staCSR1           = 0x30c4
	staCSR2           = 0x30c8
	firmwareImageBase = 0x0800

	macCSR0RevisionMask = 0x0000000f
	macCSR0ChipsetMask  = 0x000ffff0
	macCSR1SoftReset    = 1 << 0
	macCSR1BBPReset     = 1 << 1
	macCSR1HostReady    = 1 << 2

	txrxCSR0AutoTXSeq    = 1 << 15
	txrxCSR0DisableRX    = 1 << 16
	txrxCSR0DropCRC      = 1 << 17
	txrxCSR0DropPhysical = 1 << 18
	txrxCSR0DropVersion  = 1 << 22
	txrxCSR0DropACKCTS   = 1 << 25

	phyCSR3Value       = 0x000000ff
	phyCSR3RegNum      = 0x00007f00
	phyCSR3ReadControl = 1 << 15
	phyCSR3Busy        = 1 << 16
	phyCSR4Value       = 0x00ffffff
	phyCSR4NumBits     = 0x1f000000
	phyCSR4IFSelect    = 1 << 29
	phyCSR4Busy        = 1 << 31

	eepromSize       = 0x0100
	eepromMACWord    = 0x0002
	eepromAntenna    = 0x0010
	eepromNIC        = 0x0011
	eepromBBPStart   = 0x0013
	eepromBBPSize    = 16
	eepromFreq       = 0x002f
	eepromRSSIOffBG  = 0x004d
	eepromRSSIOffA   = 0x004e
	eepromAntRFShift = 11
	eepromAntRFMask  = 0xf800

	rf5226 = 1
	rf2528 = 2
	rf5225 = 3
	rf2527 = 4
)

type registers struct {
	ctx context.Context
	usb *usr.USB
}

func (r registers) transfer(fn func(uint8, uint16, uint16, []byte) error, req uint8, value, index uint16, data []byte) error {
	until := time.Now().Add(100 * time.Millisecond)
	for {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		err := fn(req, value, index, data)
		if err == nil {
			return nil
		}
		if !errors.Is(err, gousb.ErrorPipe) || time.Now().After(until) {
			return fmt.Errorf("rt73usb: request %#x at %#04x: %w", req, index, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (r registers) read(reg uint16) (uint32, error) {
	var b [4]byte
	err := r.transfer(r.usb.ControlIn, usbMultiRead, 0, reg, b[:])
	return binary.LittleEndian.Uint32(b[:]), err
}
func (r registers) write(reg uint16, val uint32) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], val)
	return r.transfer(r.usb.ControlOut, usbMultiWrite, 0, reg, b[:])
}
func (r registers) update(reg uint16, clear, set uint32) error {
	v, err := r.read(reg)
	if err != nil {
		return err
	}
	return r.write(reg, v&^clear|set)
}
func (r registers) waitIdle(reg uint16, mask uint32) error {
	for range 100 {
		v, err := r.read(reg)
		if err != nil {
			return err
		}
		if v&mask == 0 {
			return nil
		}
		time.Sleep(10 * time.Microsecond)
	}
	return fmt.Errorf("rt73usb: register %#04x stayed busy", reg)
}
func (r registers) bbpWrite(reg, val byte) error {
	if err := r.waitIdle(phyCSR3, phyCSR3Busy); err != nil {
		return err
	}
	return r.write(phyCSR3, uint32(val)|uint32(reg)<<8|phyCSR3Busy)
}
func (r registers) bbpRead(reg byte) (byte, error) {
	if err := r.waitIdle(phyCSR3, phyCSR3Busy); err != nil {
		return 0, err
	}
	if err := r.write(phyCSR3, uint32(reg)<<8|phyCSR3Busy|phyCSR3ReadControl); err != nil {
		return 0, err
	}
	if err := r.waitIdle(phyCSR3, phyCSR3Busy); err != nil {
		return 0, err
	}
	v, err := r.read(phyCSR3)
	return byte(v), err
}
func (r registers) rfWrite(word int, value uint32) error {
	if err := r.waitIdle(phyCSR4, phyCSR4Busy); err != nil {
		return err
	}
	bits := uint32(20)
	return r.write(phyCSR4, value&phyCSR4Value|bits<<24|(uint32(word)&0xf)<<0|phyCSR4Busy)
}
func (r registers) eeprom() ([eepromSize]byte, error) {
	var out [eepromSize]byte
	err := r.transfer(r.usb.ControlIn, usbEEPROMRead, 0, 0, out[:])
	return out, err
}

func (r registers) sendMode(mode uint16) error {
	return r.transfer(r.usb.ControlOut, usbDeviceMode, 0, mode, nil)
}

// firmware uploads the RT2571 image in 64-byte register bursts, then asks
// the boot ROM to start it, matching rt73usb_load_firmware.
func (r registers) firmware(data []byte) error {
	if len(data) == 0 {
		return errors.New("rt73usb: empty firmware")
	}
	stable := false
	for range 100 {
		v, err := r.read(macCSR0)
		if err != nil {
			return err
		}
		if v != 0 {
			stable = true
			break
		}
		select {
		case <-r.ctx.Done():
			return r.ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
	if !stable {
		return errors.New("rt73usb: hardware did not become stable")
	}
	for off := 0; off < len(data); off += 64 {
		chunk := data[off:min(off+64, len(data))]
		if err := r.transfer(r.usb.ControlOut, usbMultiWrite, 0, uint16(firmwareImageBase+off), chunk); err != nil {
			return err
		}
	}
	if err := r.sendMode(usbModeFirmware); err != nil {
		return err
	}
	// The firmware resets the device mode and reloads the MAC registers.
	return r.sendMode(usbModeFunction)
}
