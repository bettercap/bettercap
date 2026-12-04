// SPDX-License-Identifier: GPL-2.0-or-later
// Hardware sequences derived from Linux rt2500usb. See PROVENANCE.md.
package rt2500usb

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
	usbDeviceMode  = 1
	usbSingleWrite = 2
	usbMultiWrite  = 6
	usbMultiRead   = 7
	usbEEPROMRead  = 9
)

type registers struct {
	ctx context.Context
	usb *usr.USB
}

// A stalled control request on this full-speed part can succeed on retry.
// Disconnects and ambiguous transfer failures are reported to the caller.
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
			return fmt.Errorf("rt2500usb: request %#x at %#04x: %w", req, index, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (r registers) read(reg uint16) (uint16, error) {
	var b [2]byte
	err := r.transfer(r.usb.ControlIn, usbMultiRead, 0, reg, b[:])
	return binary.LittleEndian.Uint16(b[:]), err
}
func (r registers) write(reg, val uint16) error {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], val)
	return r.transfer(r.usb.ControlOut, usbMultiWrite, 0, reg, b[:])
}
func (r registers) update(reg, clear, set uint16) error {
	v, err := r.read(reg)
	if err != nil {
		return err
	}
	return r.write(reg, v&^clear|set)
}

func (r registers) waitIdle(reg, mask uint16) error {
	for range 20 {
		v, err := r.read(reg)
		if err != nil {
			return err
		}
		if v&mask == 0 {
			return nil
		}
		time.Sleep(100 * time.Microsecond)
	}
	return fmt.Errorf("rt2500usb: register %#04x remained busy", reg)
}

func (r registers) bbpWrite(reg, val byte) error {
	if err := r.waitIdle(PHY_CSR8, PHY_CSR8_BUSY); err != nil {
		return err
	}
	return r.write(PHY_CSR7, uint16(reg)<<8|uint16(val))
}
func (r registers) bbpRead(reg byte) (byte, error) {
	if err := r.waitIdle(PHY_CSR8, PHY_CSR8_BUSY); err != nil {
		return 0, err
	}
	if err := r.write(PHY_CSR7, PHY_CSR7_READ_CONTROL|uint16(reg)<<8); err != nil {
		return 0, err
	}
	if err := r.waitIdle(PHY_CSR8, PHY_CSR8_BUSY); err != nil {
		return 0, err
	}
	v, err := r.read(PHY_CSR7)
	return byte(v), err
}
func (r registers) rfWrite(command uint32) error {
	if err := r.waitIdle(PHY_CSR10, PHY_CSR10_RF_BUSY); err != nil {
		return err
	}
	if err := r.write(PHY_CSR9, uint16(command)); err != nil {
		return err
	}
	return r.write(PHY_CSR10, PHY_CSR10_RF_BUSY|20<<8|uint16(command>>16))
}

func (r registers) wake() error {
	// Both the BBP and the RF must report AWAKE in their current-state fields.
	const desired = 3<<1 | 3<<3
	const current = 3<<5 | 3<<7
	if err := r.write(MAC_CSR17, desired); err != nil {
		return err
	}
	for range 20 {
		if err := r.write(MAC_CSR17, desired|1); err != nil {
			return err
		}
		v, err := r.read(MAC_CSR17)
		if err != nil {
			return err
		}
		if v&current == current {
			return nil
		}
		time.Sleep(30 * time.Millisecond)
	}
	return errors.New("rt2500usb: RF/baseband power-up timed out")
}

const filter = TXRX_CSR2_DROP_CRC | TXRX_CSR2_DROP_PHYSICAL | TXRX_CSR2_DROP_VERSION_ERROR

func (r registers) initialize(revision uint16) error {
	if err := r.transfer(r.usb.ControlOut, usbDeviceMode, 4, 1, nil); err != nil {
		return err
	}
	if err := r.transfer(r.usb.ControlOut, usbSingleWrite, 0xf0, 0x308, nil); err != nil {
		return err
	}
	if err := r.write(TXRX_CSR2, filter|TXRX_CSR2_DISABLE_RX); err != nil {
		return err
	}
	if err := r.write(MAC_CSR13, 0x1111); err != nil {
		return err
	}
	if err := r.write(MAC_CSR14, 0x1e11); err != nil {
		return err
	}
	const reset = MAC_CSR1_SOFT_RESET | MAC_CSR1_BBP_RESET
	if err := r.update(MAC_CSR1, MAC_CSR1_HOST_READY, reset); err != nil {
		return err
	}
	if err := r.update(MAC_CSR1, reset|MAC_CSR1_HOST_READY, 0); err != nil {
		return err
	}
	for _, p := range [][2]uint16{{TXRX_CSR19, 0}, {TXRX_CSR21, 0xe78f}, {MAC_CSR9, 0xff1d}} {
		if err := r.write(p[0], p[1]); err != nil {
			return err
		}
	}
	if err := r.wake(); err != nil {
		return err
	}
	if err := r.update(MAC_CSR1, reset, MAC_CSR1_HOST_READY); err != nil {
		return err
	}
	if revision >= RT2570_VERSION_C {
		if err := r.update(PHY_CSR2, 2, 0); err != nil {
			return err
		}
	} else if err := r.write(PHY_CSR2, 0x3002); err != nil {
		return err
	}
	for _, p := range [][2]uint16{{MAC_CSR11, 2}, {MAC_CSR22, 0x53}, {MAC_CSR15, 0x1ee}, {MAC_CSR16, 0}} {
		if err := r.write(p[0], p[1]); err != nil {
			return err
		}
	}
	if err := r.update(MAC_CSR8, MAC_CSR8_MAX_FRAME_UNIT, frameSize); err != nil {
		return err
	}
	if err := r.update(TXRX_CSR0, 0x1fff, 24<<3); err != nil {
		return err
	}
	if err := r.update(MAC_CSR18, MAC_CSR18_AUTO_WAKE|0xff, 90); err != nil {
		return err
	}
	return r.update(PHY_CSR4, 0, 1)
}
