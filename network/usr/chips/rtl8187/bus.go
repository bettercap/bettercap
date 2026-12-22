// Register and serial-bus protocols for Realtek RTL8187. See PROVENANCE.md.
package rtl8187

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// A sequence stops issuing transfers after its first error. Multi-step RF and
// PHY commands must never write back a value derived from a failed read.
type registers struct {
	ctx context.Context
	usb *usr.USB
	err error
}

func (r *registers) transfer(write bool, value, index uint16, p []byte) {
	if r.err != nil {
		return
	}
	if r.err = r.ctx.Err(); r.err != nil {
		return
	}
	op := r.usb.ControlIn
	if write {
		op = r.usb.ControlOut
	}
	if err := op(URTW_8187_SETREGS_REQ, value, index, p); err != nil {
		r.err = fmt.Errorf("rtl8187: register %#04x page %#x: %w", value, index, err)
	}
}
func (r *registers) access(write bool, reg uint16, p []byte) {
	if reg >= 0xfe00 {
		r.transfer(write, reg, 0, p)
		return
	}
	r.transfer(write, 0xff00|reg&255, reg>>8, p)
}
func (r *registers) r8(reg uint16) byte { var b [1]byte; r.access(false, reg, b[:]); return b[0] }
func (r *registers) r16(reg uint16) uint16 {
	var b [2]byte
	r.access(false, reg, b[:])
	return binary.LittleEndian.Uint16(b[:])
}
func (r *registers) r32(reg uint16) uint32 {
	var b [4]byte
	r.access(false, reg, b[:])
	return binary.LittleEndian.Uint32(b[:])
}
func (r *registers) w8(reg uint16, v byte) { r.access(true, reg, []byte{v}) }
func (r *registers) w16(reg, v uint16) {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], v)
	r.access(true, reg, b[:])
}
func (r *registers) w32(reg uint16, v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	r.access(true, reg, b[:])
}
func (r *registers) delay(t time.Duration) {
	if r.err != nil {
		return
	}
	timer := time.NewTimer(t)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-r.ctx.Done():
		r.err = r.ctx.Err()
	}
}
func (r *registers) cleanup(f func(*registers)) {
	c := registers{ctx: context.Background(), usb: r.usb}
	f(&c)
	r.err = errors.Join(r.err, c.err)
}

// The 93C46 and 93C56 share the same serial read opcode and use six or eight address bits.
func (r *registers) word(addr, width int) uint16 {
	const prog, cs, clk, di, do = 0x80, 8, 4, 2, 1
	line := func(v byte) { r.w8(URTW_EPROM_CMD, prog|v) }
	line(cs)
	line(cs | clk)
	line(cs)
	command := 6<<width | addr
	for i := width + 2; i >= 0; i-- {
		v := byte(cs)
		if command&(1<<i) != 0 {
			v |= di
		}
		line(v)
		line(v | clk)
		line(v)
	}
	var value uint16
	for range 16 {
		line(cs | clk)
		value = value<<1 | uint16(r.r8(URTW_EPROM_CMD)&do)
		line(cs)
	}
	line(0)
	line(clk)
	line(0)
	return value
}

func (r *registers) phy(cck bool, reg, value byte) {
	bank := byte(0)
	if cck {
		bank = 1
	}
	r.w8(URTW_PHY_MAGIC1+3, bank)
	r.w8(URTW_PHY_MAGIC1+2, 0)
	r.w8(URTW_PHY_MAGIC1+1, value)
	r.w8(URTW_PHY_MAGIC1, reg|0x80)
	r.delay(time.Millisecond)
}

func (r *registers) rfWrite(asic byte, addr, data uint16) {
	out := r.r16(URTW_RF_PINS_OUTPUT) &^ 12
	en := r.r16(URTW_RF_PINS_ENABLE)
	sel := r.r16(URTW_RF_PINS_SELECT)
	if r.err != nil {
		return
	}
	pin := func(v uint16) { r.w16(URTW_RF_PINS_OUTPUT, out|v) }
	if asic != 0 {
		sel &^= 15
	}
	r.w16(URTW_RF_PINS_ENABLE, en|7)
	r.w16(URTW_RF_PINS_SELECT, sel|7)
	r.delay(10 * time.Microsecond)
	pin(4)
	r.delay(2 * time.Microsecond)
	pin(0)
	r.delay(10 * time.Microsecond)
	if asic != 0 {
		var p [2]byte
		binary.LittleEndian.PutUint16(p[:], data)
		r.transfer(true, addr, 0x8225, p[:])
	} else {
		word := data<<4 | addr&15
		for i := 15; i >= 0; i-- {
			bit := word >> i & 1
			if i%2 != 0 {
				pin(bit)
			}
			pin(bit | 2)
			pin(bit | 2)
			if i%2 == 0 {
				pin(bit)
			}
		}
	}
	pin(4)
	r.delay(10 * time.Microsecond)
	pin(4)
	r.w16(URTW_RF_PINS_SELECT, sel)
	if r.err != nil {
		r.cleanup(func(c *registers) {
			c.w16(URTW_RF_PINS_OUTPUT, out|4)
			c.w16(URTW_RF_PINS_ENABLE, en)
			c.w16(URTW_RF_PINS_SELECT, sel)
		})
	}
}

func (r *registers) rfRead(addr uint16) uint16 {
	out := r.r16(URTW_RF_PINS_OUTPUT) &^ 15
	en := r.r16(URTW_RF_PINS_ENABLE)
	sel := r.r16(URTW_RF_PINS_SELECT)
	if r.err != nil {
		return 0
	}
	r.w16(URTW_RF_PINS_ENABLE, en|15)
	r.w16(URTW_RF_PINS_SELECT, sel|15)
	pin := func(v uint16) { r.w16(URTW_RF_PINS_OUTPUT, out|v) }
	pin(4)
	r.delay(5 * time.Microsecond)
	pin(0)
	r.delay(5 * time.Microsecond)
	for i := 4; i >= 0; i-- {
		bit := addr >> i & 1
		if i%2 == 0 {
			pin(bit)
		}
		pin(bit | 2)
		pin(bit | 2)
		if i%2 != 0 {
			pin(bit)
		}
	}
	pin(10)
	pin(8)
	pin(8)
	var value uint16
	for range 12 {
		pin(8)
		pin(10)
		pin(10)
		pin(10)
		value = value<<1 | (r.r16(URTW_RF_PINS_INPUT)>>1)&1
		pin(8)
	}
	pin(12)
	r.cleanup(func(c *registers) {
		c.w16(URTW_RF_PINS_ENABLE, en)
		c.w16(URTW_RF_PINS_SELECT, sel)
		c.w16(URTW_RF_PINS_OUTPUT, 0x3a0)
	})
	return value
}
