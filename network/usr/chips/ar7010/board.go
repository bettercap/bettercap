// SPDX-License-Identifier: ISC
package ar7010

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"net"
	"slices"
	"time"
)

const (
	defModal5G    = 128
	defModal2G    = 232
	defModalLen   = 104
	e9287Modal    = 96
	e9287ModalLen = 99
)

type Board struct {
	MAC           net.HardwareAddr
	Revision      byte
	FirmwareMajor uint16
	FirmwareMinor uint16
	EEPROMVersion uint16
	RXMask        byte
	TXMask        byte
	RxGainType    byte
	TxGainType    byte
	FracN5G       byte
	OpenLoopPwr   bool
	eeprom        []byte
	family        string
	olc           *olcState
}

func (b *Board) olcState() *olcState {
	if b.olc == nil {
		b.olc = &olcState{}
	}
	return b.olc
}

func eepromLayout(family string) (words int, modal []int) {
	if family == "AR7010+AR9287" {
		return sizeEeprom9287, []int{e9287Modal}
	}
	return sizeEepromDef, []int{defModal5G, defModal2G}
}

func (c *control) identify(ctx context.Context, family string) (*Board, error) {
	rsp, err := c.command(ctx, wmiGetVersion, nil)
	if err != nil {
		return nil, err
	}
	if len(rsp) != 4 {
		return nil, fmt.Errorf("AR7010: invalid firmware version reply %x", rsp)
	}
	b := &Board{family: family, FirmwareMajor: be.Uint16(rsp), FirmwareMinor: be.Uint16(rsp[2:])}
	if b.FirmwareMajor != 1 || b.FirmwareMinor < 3 {
		return nil, fmt.Errorf("AR7010: unsupported firmware %d.%d", b.FirmwareMajor, b.FirmwareMinor)
	}
	if err := c.readEEPROM(ctx, b); err != nil {
		return nil, fmt.Errorf("AR7010: EEPROM: %w", err)
	}
	return b, nil
}

func (c *control) powerOn(ctx context.Context) error {
	wake := setting{arRTCForceWake, arRTCForceWakeVal}
	if err := c.set(ctx, wake, setting{arRC, arRCAHB}, setting{arRTCReset, 0}); err != nil {
		return err
	}
	time.Sleep(2 * time.Microsecond)
	if err := c.set(ctx, setting{arRC, 0}, setting{arRTCReset, 1}); err != nil {
		return err
	}
	if _, err := c.waitReg(ctx, arRTCStatus, arRTCStatusMask, arRTCStatusOn); err != nil {
		return err
	}
	return c.set(ctx, setting{arRTCReset, 0})
}

func (c *control) macReset(ctx context.Context, kind uint32) error {
	wake := setting{arRTCForceWake, arRTCForceWakeVal}
	if err := c.set(ctx, wake, setting{arRC, arRCAHB}, setting{arRTCRc, kind}); err != nil {
		return err
	}
	time.Sleep(100 * time.Microsecond)
	if err := c.set(ctx, setting{arRTCRc, 0}); err != nil {
		return err
	}
	if _, err := c.waitReg(ctx, arRTCRc, 3, 0); err != nil {
		return err
	}
	return c.set(ctx, setting{arRC, 0})
}

func (c *control) readEEPROM(ctx context.Context, b *Board) error {
	words, _ := eepromLayout(b.family)
	b.eeprom = make([]byte, words*2)
	var addrs [8]uint32
	for start := 0; start < words; start += len(addrs) {
		batch := addrs[:min(len(addrs), words-start)]
		for i := range batch {
			batch[i] = arEepromOffset + uint32(eepromStartLoc+start+i)<<arEepromShift
		}
		vals, err := c.readRegs(ctx, batch)
		if err != nil {
			return err
		}
		for i, v := range vals {
			binary.LittleEndian.PutUint16(b.eeprom[(start+i)*2:], uint16(v))
		}
	}
	if _, err := c.reg(ctx, arEepromOffset); err != nil {
		return err
	}
	v, err := c.waitReg(ctx, arEepromStatusData, 0x10000|0x40000, 0)
	if err != nil {
		return err
	}
	return b.decodeEEPROM(uint16(v))
}

func widths16(data []byte, offsets ...int) {
	for _, i := range offsets {
		if i+2 <= len(data) {
			slices.Reverse(data[i : i+2])
		}
	}
}

func widths32(data []byte, offsets ...int) {
	for _, i := range offsets {
		if i+4 <= len(data) {
			slices.Reverse(data[i : i+4])
		}
	}
}

func (b *Board) decodeEEPROM(magic uint16) error {
	data := b.eeprom
	if len(data) < 32 {
		return fmt.Errorf("truncated EEPROM map")
	}
	switch magic {
	case arEepromMagic:
	case bits.ReverseBytes16(arEepromMagic):
		for i := 0; i+1 < len(data); i += 2 {
			data[i], data[i+1] = data[i+1], data[i]
		}
	default:
		return fmt.Errorf("invalid magic %#04x", magic)
	}
	big := data[7]&1 != 0
	size := int(binary.LittleEndian.Uint16(data))
	if big {
		size = int(be.Uint16(data))
	}
	if size < 32 || size%2 != 0 || size > len(data) {
		return fmt.Errorf("invalid length %d", size)
	}
	var checksum uint16
	for i := 0; i < size; i += 2 {
		checksum ^= binary.LittleEndian.Uint16(data[i:])
	}
	if checksum != 0xffff {
		return fmt.Errorf("invalid checksum %#04x", checksum)
	}
	if big {
		widths16(data, 0, 2, 4, 8, 10, 20, 22, 24)
		if b.family == "AR7010+AR9287" {
			widths32(data, e9287Modal, e9287Modal+4, e9287Modal+8)
			for i := 0; i < 5; i++ {
				widths16(data, e9287Modal+79+4*i)
			}
		} else {
			for _, m := range []int{defModal5G, defModal2G} {
				widths32(data, m+12)
				for i := 0; i < 3; i++ {
					widths32(data, m+4*i)
					widths16(data, m+76+2*i)
				}
				for i := 0; i < 5; i++ {
					widths16(data, m+84+4*i)
				}
			}
		}
	}
	version := binary.LittleEndian.Uint16(data[4:])
	if version>>12 != 0xe || version&0xfff < 1 {
		return fmt.Errorf("unsupported EEPROM version %#04x", version)
	}
	mac := net.HardwareAddr(data[12:18])
	if mac[0]&1 != 0 || slices.Equal(mac, make([]byte, 6)) {
		return fmt.Errorf("invalid factory MAC %s", mac)
	}
	b.EEPROMVersion = version
	b.MAC = slices.Clone(mac)
	b.RXMask = data[18]
	b.TXMask = data[19]
	if b.family == "AR7010+AR9287" {
		b.OpenLoopPwr = data[31] != 0
	} else {
		b.RxGainType = data[34]
		b.OpenLoopPwr = data[36] != 0
		b.TxGainType = data[38]
		b.FracN5G = data[42]
	}
	return nil
}
