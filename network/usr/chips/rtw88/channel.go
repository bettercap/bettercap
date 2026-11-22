package rtw88

import (
	"fmt"
	"math/bits"
	"slices"
	"time"
)

var channels8822B = [...]int{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14,
	36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165,
}

func (r *registers) bb(addr uint16, mask, value uint32) {
	if mask == 0xffffffff {
		r.write(addr, 4, value)
		return
	}
	r.update(addr, 4, mask, value<<bits.TrailingZeros32(mask))
}

func (r *registers) rfRead(path int, addr byte) uint32 {
	return r.read(uint16(0x2800+path*0x400)+4*uint16(addr), 4) & 0xfffff
}
func (r *registers) rfWrite(path int, addr byte, value uint32) {
	r.write(uint16(0xc90+path*0x200), 4, uint32(addr)<<20|value&0xfffff)
}
func (r *registers) rfField(path int, addr byte, mask, value uint32) {
	v := r.rfRead(path, addr)
	r.rfWrite(path, addr, v&^mask|(value<<bits.TrailingZeros32(mask))&mask)
}

func (r *registers) toggleGain() {
	igi := r.read(0xc50, 4) & 0x7f
	for _, reg := range [...]uint16{0xc50, 0xe50} {
		r.bb(reg, 0x7f, igi-2)
		r.bb(reg, 0x7f, igi)
	}
}

func (r *registers) cca(b Board, ch int) {
	band := 0
	if ch > 14 {
		band = 1
	}
	table := ccaInternal[band]
	external := false
	switch b.RFE {
	case 1, 4, 6, 7, 11:
		external = true
	case 2, 9:
		external = band == 1
	case 3, 5, 12, 15, 16, 17, 19:
		table = ccaInternalRFE[band]
	}
	if external {
		table = ccaExternal[band]
	}
	if b.RFE == 5 && band == 1 {
		table[1] = 0x79a0ea28
	}
	for i, addr := range [...]uint16{0x82c, 0x830, 0x838} {
		r.write(addr, 4, table[i])
	}
	if external && b.Cut != 1 {
		r.write(0x83c, 4, 0x9194b2b9)
	}
	if b.RFE == 16 && band == 0 {
		r.bb(0x8c8, 0xe, 3)
	}
	if ch >= 52 && ch <= 144 {
		r.bb(0x838, 0xf0, 5)
	}
}

// Both RF chains need their antenna pins, inversion bits and switch truth table.
func (r *registers) antennas(b Board, five bool) {
	mux, pins, truth := uint32(0x745774), uint32(0x57), uint32(0xa501)
	if five {
		mux, pins, truth = 0x477547, 0x75, 0xa5a5
	}
	var invert, polarity, clearSwitch uint32
	switch b.RFE {
	case 1, 2, 6, 7, 9:
		truth = 0xa501
		if five {
			mux, clearSwitch = 0x177517, 1<<5
		} else {
			mux, clearSwitch = 0x705770, 1<<4
		}
		if b.Cut == 1 && b.RFE == 1 {
			mux, pins, truth, clearSwitch = 0x704570, 0x45, 0xa555, 0
			if five {
				mux = 0x174517
			}
			r.bb(0x810, 0xfff00000, 0x211)
		}
	case 4, 11:
		truth = 0xa501
		if !five {
			invert, polarity, truth = 8, 2, 0xf050
		}
	}
	for _, base := range [...]uint16{0xc00, 0xe00} {
		r.bb(base+0xb0, 0xffffff, mux)
		r.bb(base+0xb4, 0xff00, pins)
		if clearSwitch != 0 {
			r.bb(base+0xb8, clearSwitch, 0)
		}
		r.bb(base+0xbc, 0x3f, invert)
		r.bb(base+0xbc, 0xc00, polarity)
		r.bb(base+0xa0, 0xffff, truth)
	}
}

func (r *registers) band8822B(b Board, five bool) {
	rf := r.rfRead(0, 0x18) &^ 0x10300
	if five {
		r.bb(0xa80, 1<<18, 1)
		r.bb(0x454, 1<<7, 1)
		r.bb(0x808, 1<<28, 0)
		r.bb(0x814, 0xfc00, 0x22)
		rf |= 0x10100
	} else {
		r.bb(0x808, 1<<28, 1)
		r.bb(0x454, 1<<7, 0)
		r.bb(0xa80, 1<<18, 0)
		r.bb(0x814, 0xfc00, 0xf)
	}
	soml := r.read(0x19a8, 4)>>31 != 0
	high := !slices.Contains([]byte{1, 6, 7, 9}, b.RFE)
	if soml {
		high = !five && slices.Contains([]byte{3, 5, 8, 17}, b.RFE)
	}
	hp, enabled := uint32(0x08108000), uint32(0)
	if high {
		hp, enabled = 0x08108492, 1
	}
	r.bb(0xc04, 1<<18|1<<21, 0)
	r.bb(0xe04, 1<<18|1<<21, 0)
	r.write(0x8cc, 4, hp)
	if !five || !soml {
		r.bb(0x8d8, 1<<19, 0)
	}
	r.bb(0x8d8, 1<<27, enabled)
	if b.RFE == 12 || b.RFE == 19 {
		filter := uint32(0x3c360)
		if five {
			filter = 0xfc760
		}
		for path := range 2 {
			r.rfWrite(path, 0xb3, filter)
		}
	}
	for path := range 2 {
		r.rfWrite(path, 0x18, rf)
	}
	r.antennas(b, five)
}

func (r *registers) tune8822B(b Board, ch, previous int) {
	if !slices.Contains(channels8822B[:], ch) {
		r.err = fmt.Errorf("RTL8822BU unsupported channel %d", ch)
		return
	}
	five := ch > 14
	if previous == 0 || (previous > 14) != five {
		r.band8822B(b, five)
	}
	rf := r.rfRead(0, 0x18)&^0x600ff | uint32(ch)
	fc, agc, subBand := uint32(0x96a), uint32(0), byte(0)
	switch {
	case ch <= 14:
		filter, tail := uint32(0x384f6577), uint32(0x1525)
		if ch == 14 {
			filter, tail = 0x6577, 0
		}
		r.write(0xa24, 4, filter)
		r.bb(0xa28, 0xffff, tail)
	case ch <= 64:
		agc, fc, subBand = 1, 0x494, rfLow[(ch-36)/2]
		if ch >= 52 {
			fc = 0x453
		}
	case ch <= 144:
		agc, fc, subBand = 2, 0x452, rfMiddle[(ch-100)/2]
		if ch >= 120 {
			fc = 0x412
		}
		rf |= 1 << 17
	default:
		agc, fc, subBand = 3, 0x412, rfHigh[(ch-149)/2]
		rf |= 1 << 18
	}
	r.bb(0x958, 0x1f, agc)
	r.bb(0x860, 0x1ffe0000, fc)
	r.rfField(0, 0xbe, 0x38000, uint32(subBand))
	df := uint32(0)
	if ch == 144 {
		df = 1
	}
	r.rfField(0, 0xdf, 1<<18, df)
	for path := range 2 {
		r.rfWrite(path, 0x18, rf)
	}
	r.rfField(0, 0xb8, 1<<19, 0)
	r.rfField(0, 0xb8, 1<<19, 1)
	r.toggleGain()

	r.write(0x483, 1, 0xa0)
	r.bb(reg_wmac_trxptcl_ctl, 0x180, 0)
	r.bb(0x24, 3<<20, 0)
	r.write(0x55c, 1, 0x50)
	r.write(0x638, 1, 0x50)
	r.update(0x454, 1, 0x80, (rf>>1)&0x80)
	r.update(0x8ac, 4, ^uint32(0xffcffc00), 0)
	r.bb(0x8c4, 1<<30, 1)
	rf |= 0xc00
	for path := range 2 {
		r.rfWrite(path, 0x18, rf)
	}
	for _, reg := range [...]uint16{0x948, 0x94c} {
		r.bb(reg, 3<<28, 2)
	}
	for _, reg := range [...]uint16{0xc20, 0xe20} {
		r.bb(reg, 1<<31, 1)
		r.bb(reg, 1<<28, 0)
	}
	r.cca(b, ch)
	// Clear narrow-band interference masks when moving to a different channel.
	r.bb(0x87c, 1<<13, 0)
	for addr := uint16(0x880); addr <= 0x89c; addr += 4 {
		r.write(addr, 4, 0)
	}
	r.bb(0x874, 1, 0)
	r.bb(0x840, 0xf, 0)
	r.bb(0x840, 1<<4, 1)
	r.bb(0x808, 0xff, 0)
	r.bb(0x808, 0xff, 0x33)
	r.toggleGain()
	ant := uint32(2)
	if five {
		ant = 1
	}
	r.bb(0xcbc, 0x300, ant)
	for path := range 2 {
		reg := uint16(0x2860 + path*0x400)
		r.poll(reg, 4, 0x70dff, rf&0x70d00|uint32(ch), 100*time.Millisecond)
	}
}
