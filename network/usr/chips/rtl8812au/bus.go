// Package rtl8812au drives Realtek RTL8812AU, RTL8821AU, RTL8188EUS, RTL8188FTV, RTL8192CU, RTL8192EU, RTL8192FU and RTL8814AU USB monitor receivers.
package rtl8812au

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// registerIO owns one ordered sequence of EP0 transfers. A failed read stops
// subsequent writes, including read-modify-write operations on power controls.
type registerIO struct {
	powered bool // the sequence has started the RTL8188E power transition
	chip    chip
	ctx     context.Context
	usb     *usr.USB
	err     error
}

func (r *registerIO) transfer(write bool, reg uint16, data []byte) {
	if r.err != nil {
		return
	}
	if r.err = r.ctx.Err(); r.err != nil {
		return
	}
	fn := r.usb.ControlIn
	if write {
		fn = r.usb.ControlOut
	}
	if err := fn(5, reg, 0, data); err != nil {
		r.err = fmt.Errorf("%s: USB register %#04x: %w", r.chip, reg, err)
	}
}

func (r *registerIO) read8(reg uint16) byte {
	var p [1]byte
	r.transfer(false, reg, p[:])
	return p[0]
}
func (r *registerIO) read16(reg uint16) uint16 {
	var p [2]byte
	r.transfer(false, reg, p[:])
	return binary.LittleEndian.Uint16(p[:])
}
func (r *registerIO) read32(reg uint16) uint32 {
	var p [4]byte
	r.transfer(false, reg, p[:])
	return binary.LittleEndian.Uint32(p[:])
}
func (r *registerIO) write8(reg uint16, value byte) { r.transfer(true, reg, []byte{value}) }
func (r *registerIO) write16(reg, value uint16) {
	r.transfer(true, reg, binary.LittleEndian.AppendUint16(nil, value))
}
func (r *registerIO) write32(reg uint16, value uint32) {
	r.transfer(true, reg, binary.LittleEndian.AppendUint32(nil, value))
}
func (r *registerIO) update8(reg uint16, clear, set byte) {
	r.write8(reg, r.read8(reg)&^clear|set)
}

func (r *registerIO) delay(d time.Duration) {
	if r.err != nil {
		return
	}
	select {
	case <-time.After(d):
	case <-r.ctx.Done():
		r.err = r.ctx.Err()
	}
}

// Sample at least once, including when a preceding operation used most of a deadline.
func (r *registerIO) poll(reg uint16, width int, mask, want uint32, timeout time.Duration) {
	r.waitRegister(reg, width, timeout, func(v uint32) bool { return v&mask == want })
}

func (r *registerIO) waitRegister(reg uint16, width int, timeout time.Duration, ready func(uint32) bool) {
	deadline := time.Now().Add(timeout)
	var p [4]byte
	for r.err == nil {
		r.transfer(false, reg, p[:width])
		if ready(binary.LittleEndian.Uint32(p[:])) || r.err != nil {
			return
		}
		if time.Now().After(deadline) {
			r.err = fmt.Errorf("%s: register %#04x timed out, last value %#x", r.chip, reg, binary.LittleEndian.Uint32(p[:]))
			return
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// Closing a hardware gate must still run after cancellation or a short USB transfer.
func (r *registerIO) cleanup(f func(*registerIO)) {
	c := registerIO{ctx: context.Background(), usb: r.usb, chip: r.chip}
	f(&c)
	r.err = errors.Join(r.err, c.err)
}

// Matches reports whether the USB descriptor identifies an upstream RTL8812AU profile.
func Matches(vid, pid uint16) bool {
	for _, id := range usbIDs {
		if id.vid == vid && id.pid == pid {
			return true
		}
	}
	return false
}
