// Package rtw88 implements USB bring-up for Realtek HALMAC radios.
package rtw88

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// The 8822BU needs a separate page-confirm write for each ON-section access,
// including reads. Keep the value and its confirmation in the same sequence.
type registers struct {
	ctx context.Context
	usb *usr.USB
	err error
}

func (r *registers) transfer(write bool, reg uint16, p []byte) {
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
	if err := fn(5, reg, 0, p); err != nil {
		r.err = fmt.Errorf("RTL8822BU register %#04x: %w", reg, err)
		return
	}
	if reg <= 0xff || reg >= 0x1000 && reg <= 0x10ff {
		if err := r.usb.ControlOut(5, reg_page_switch_confirm, 0, p[:1]); err != nil {
			r.err = fmt.Errorf("RTL8822BU confirming register %#04x: %w", reg, err)
		}
	}
}

func (r *registers) read(reg uint16, width int) uint32 {
	var buf [4]byte
	r.transfer(false, reg, buf[:width])
	return binary.LittleEndian.Uint32(buf[:])
}
func (r *registers) write(reg uint16, width int, v uint32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	r.transfer(true, reg, buf[:width])
}
func (r *registers) update(reg uint16, width int, mask, bits uint32) {
	r.write(reg, width, (r.read(reg, width)&^mask)|(bits&mask))
}
func (r *registers) delay(d time.Duration) {
	if r.err != nil {
		return
	}
	select {
	case <-r.ctx.Done():
		r.err = r.ctx.Err()
	case <-time.After(d):
	}
}
func (r *registers) poll(reg uint16, width int, mask, expected uint32, timeout time.Duration) uint32 {
	deadline := time.Now().Add(timeout)
	for r.err == nil {
		v := r.read(reg, width)
		if r.err != nil || v&mask == expected {
			return v
		}
		if time.Now().After(deadline) {
			r.err = fmt.Errorf("RTL8822BU register %#04x timed out, got %#x (mask %#x, expected %#x)", reg, v, mask, expected)
			break
		}
		r.delay(100 * time.Microsecond)
	}
	return 0
}
