// SPDX-License-Identifier: BSD-3-Clause-Clear
// Copyright (C) 2018 Lorenzo Bianconi <lorenzo.bianconi83@gmail.com>
// See LICENSE.mt7610-mcu and PROVENANCE.md.

package mt76

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	ep7610RX       = 0x84
	ep7610Response = 0x85
	ep7610Command  = 0x08
	ep7610Probe    = 0x09
)

type bulkReader interface {
	ReadContext(context.Context, []byte) (int, error)
}
type bulkWriter interface {
	WriteContext(context.Context, []byte) (int, error)
}

type mt76x02USB struct {
	*usr.USB
	response bulkReader
	command  bulkWriter
	seq      uint8
}

type usb7610 struct {
	mt76x02USB
	rx    bulkReader
	probe bulkWriter
}

func open7610USB(u *usr.USB, receiveOnly bool) (*usb7610, error) {
	endpoints := []gousb.EndpointAddress{ep7610RX, ep7610Response, ep7610Command}
	if !receiveOnly {
		endpoints = append(endpoints, ep7610Probe)
	}
	for _, addr := range endpoints {
		ep, ok := u.Intf.Setting.Endpoints[addr]
		if !ok || ep.TransferType != gousb.TransferTypeBulk {
			return nil, fmt.Errorf("mt7610: missing bulk endpoint %#02x", addr)
		}
	}
	b := &usb7610{mt76x02USB: mt76x02USB{USB: u}}
	var err error
	if b.rx, err = u.In(ep7610RX & 15); err != nil {
		return nil, err
	}
	if b.response, err = u.In(ep7610Response & 15); err != nil {
		return nil, err
	}
	if b.command, err = u.Out(ep7610Command); err != nil {
		return nil, err
	}
	if receiveOnly {
		return b, nil
	}
	if b.probe, err = u.Out(ep7610Probe); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *mt76x02USB) read(reg uint16) (uint32, error) {
	var data [4]byte
	err := b.ControlIn(MTW_READ_REGION_1, 0, reg, data[:])
	return binary.LittleEndian.Uint32(data[:]), err
}
func (b *mt76x02USB) write(reg uint16, value uint32) error {
	var data [4]byte
	putLE32(data[:], value)
	return b.ControlOut(MTW_WRITE_REGION_1, 0, reg, data[:])
}
func (b *mt76x02USB) update(reg uint16, clear, set uint32) error {
	v, err := b.read(reg)
	if err != nil {
		return err
	}
	return b.write(reg, v&^clear|set)
}
func (b *mt76x02USB) poll(ctx context.Context, reg uint16, accept func(uint32) bool, timeout time.Duration) (uint32, error) {
	return pollRegister(ctx, b.read, reg, accept, timeout)
}

func pollRegister(ctx context.Context, read func(uint16) (uint32, error), reg uint16, accept func(uint32) bool, timeout time.Duration) (uint32, error) {
	deadline := time.Now().Add(timeout)
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		v, err := read(reg)
		if err != nil {
			return 0, err
		}
		if v != 0xffffffff && accept(v) {
			return v, nil
		}
		if time.Now().After(deadline) {
			return 0, fmt.Errorf("mt76: timed out polling register %#04x (last %#08x)", reg, v)
		}
		time.Sleep(time.Millisecond)
	}
}

func writeBulk(ctx context.Context, endpoint bulkWriter, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	n, err := endpoint.WriteContext(ctx, data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

type regValue struct{ reg, val uint32 }

const mcuWLAN = 0x410000
const mcuRF = 0x80000000

func mcuPacket(header uint32, payload []byte) []byte {
	aligned := (len(payload) + 3) &^ 3
	packet := make([]byte, 4+aligned+4)
	putLE32(packet, header|2<<27|1<<30|uint32(len(payload)))
	copy(packet[4:], payload)
	return packet
}

func (b *mt76x02USB) mcu(ctx context.Context, cmd uint8, payload []byte, reply bool) ([]byte, error) {
	var seq uint8
	if reply {
		b.seq = b.seq%15 + 1
		seq = b.seq
	}
	if err := writeBulk(ctx, b.command, mcuPacket(uint32(cmd)<<20|uint32(seq)<<16, payload)); err != nil {
		return nil, err
	}
	if !reply {
		return nil, nil
	}
	wait, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	buf := make([]byte, 1024)
	for {
		n, err := b.response.ReadContext(wait, buf)
		if err != nil {
			return nil, fmt.Errorf("mt76: MCU command %d response: %w", cmd, err)
		}
		if n < 8 {
			return nil, fmt.Errorf("mt76: short MCU response (%d bytes)", n)
		}
		info := binary.LittleEndian.Uint32(buf)
		if uint8(info>>16)&15 == seq && (info>>20)&15 == 0 {
			return buf[4 : n-4], nil
		}
	}
}
func mcuPair(a, b uint32) []byte {
	var buf [8]byte
	putLE32(buf[:], a)
	putLE32(buf[4:], b)
	return buf[:]
}
func (b *mt76x02USB) writeRegs(ctx context.Context, base uint32, regs []regValue) error {
	for len(regs) > 0 {
		n := min(len(regs), 24)
		var data [24 * 8]byte
		for i, p := range regs[:n] {
			putLE32(data[i*8:], base+p.reg)
			putLE32(data[i*8+4:], p.val)
		}
		regs = regs[n:]
		if _, err := b.mcu(ctx, 12, data[:n*8], len(regs) == 0); err != nil {
			return err
		}
	}
	return nil
}

func (b *usb7610) rfUpdate(ctx context.Context, reg, mask, set uint32) error {
	result, err := b.mcu(ctx, 10, mcuPair(mcuRF+reg, 0), true)
	if err != nil {
		return err
	}
	if len(result) < 8 || binary.LittleEndian.Uint32(result) != mcuRF+reg {
		return fmt.Errorf("mt7610: malformed RF response for %#x", reg)
	}
	v := binary.LittleEndian.Uint32(result[4:])
	return b.writeRegs(ctx, mcuRF, []regValue{{reg, v&^mask | set}})
}
