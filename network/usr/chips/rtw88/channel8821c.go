package rtw88

import (
	"fmt"
	"slices"
	"time"
)

// Each RTL8821C synthesizer write needs an idle baseband and a quiescent USB reader.
func (r *registers) synth8821C(value uint32) {
	r.bb(0x198c, 7, 7)
	r.write(0x8fc, 4, 0)
	r.poll(0xfa0, 4, 1<<17|1<<3, 0, 100*time.Millisecond)
	r.bb(0x198c, 7, 0)
	r.bb(0x8f8, 0x3c00000, 0)
	pause := r.read(0x522, 1)
	cckPath := r.read(0xa04, 4) & 0xf0000000
	r.bb(0x520, 0xff0000, 0xff)
	r.bb(0x838, 2, 1)
	r.bb(0x808, 1<<28, 0)
	r.bb(0xa04, 0xf0000000, 0)
	r.rfWrite(0, 0x18, value)
	r.write(0x522, 1, pause)
	r.bb(0x838, 2, 0)
	r.bb(0x808, 1<<28, 1)
	r.update(0xa04, 4, 0xf0000000, cckPath)
}

func (r *registers) band8821C(b Board8821CU, ch int) {
	rf := r.rfRead(0, 0x18)&^0x103ff | uint32(ch)
	band := 0
	selectRF := uint32(0x700000) // WLG
	if ch > 14 {
		band = 1
		rf |= 0x10100
		selectRF = 0xd00000 // WLA
		r.bb(0xa80, 1<<18, 1)
		r.bb(0x454, 1<<7, 1)
		r.bb(0x808, 1<<28, 0)
	} else {
		r.bb(0x808, 1<<28, 1)
		r.bb(0x454, 1<<7, 0)
		r.bb(0xa80, 1<<18, 0)
	}
	r.bb(0x814, 0xfc00, 15)
	r.bb(0x1080, 1<<16, 1)
	r.bb(0, 1<<26, 1)
	if band == 0 {
		if b.frontEnd().btg {
			selectRF = 0x10000
			r.bb(0xa84, 0xff0000, 0xe)
			r.bb(0xa80, 0xffff, 0xfc84)
		} else {
			r.bb(0xa84, 0xff0000, 0x12)
			r.bb(0xa80, 0xffff, 0x7532)
		}
	}
	r.update(0xcb8, 4, 0xf50000, selectRF)
	if band == 0 {
		r.rfField(0, 0xdf, 1<<6, 1)
		r.rfField(0, 0x64, 15, 15)
	} else {
		r.rfField(0, 0xdf, 1<<6, 0)
	}
	r.synth8821C(rf)
	swing := [...]uint32{0x200, 0x16a, 0x101, 0xb6}
	r.bb(0xc1c, 0xffe00000, swing[b.swing[band]])
}

type cckFilter8821C struct{ a24, a28, aac uint32 }

func (r *registers) cckFilter8821C() cckFilter8821C {
	return cckFilter8821C{r.read(0xa24, 4), r.read(0xa28, 4), r.read(0xaac, 4)}
}

func (r *registers) trim8821C(b Board8821CU, ch int) {
	if b.gainTrim[0] == 0xff {
		return
	}
	group := 0
	for _, end := range [...]int{14, 48, 64, 120, 144} {
		if ch <= end {
			break
		}
		group++
	}
	r.rfField(0, 0xde, 1, 1)
	r.rfField(0, 0xde, 1<<5, 1)
	r.rfField(0, 0x55, 1<<6, 1)
	r.rfField(0, 0x65, 1<<6, 1)
	gain := uint32(b.gainTrim[group] & 31)
	if group == 0 {
		gain &= 15
		btg := uint32(b.gainTrim[0] >> 4)
		r.rfField(0, 0x65, 1<<19, btg&1)
		r.rfField(0, 0x65, 0x7c000, btg>>1)
	}
	r.rfField(0, 0x55, 1<<19, gain&1)
	r.rfField(0, 0x55, 0x7c000, gain>>1)
}

func (r *registers) tune8821C(b Board8821CU, filter cckFilter8821C, ch, previous int) {
	if !slices.Contains(channels8822B[:], ch) {
		r.err = fmt.Errorf("RTL8821CU unsupported channel %d", ch)
		return
	}
	five := ch > 14
	if previous == 0 || (previous > 14) != five {
		r.band8821C(b, ch)
	}
	rf := r.rfRead(0, 0x18)&^0x600ff | uint32(ch)
	fc, agc := uint32(0x96a), uint32(0)
	switch {
	case !five:
		if ch == 14 {
			filter = cckFilter8821C{a24: 0xb81c, aac: 0x3667}
		}
		r.write(0xa24, 4, filter.a24)
		r.update(0xa28, 4, 0xffff, filter.a28)
		r.write(0xaac, 4, filter.aac)
	case ch <= 64:
		agc, fc = 1, 0x494
		if ch >= 52 {
			fc = 0x453
		}
	case ch <= 144:
		agc, fc = 2, 0x452
		if ch > 116 {
			fc = 0x412
		}
	default:
		agc, fc = 3, 0x412
	}
	if ch > 140 {
		rf |= 1 << 18
	} else if ch >= 100 {
		rf |= 1 << 17
	}
	r.bb(0xc1c, 0xf00, agc)
	r.bb(0x860, 0x1ffe0000, fc)
	if five {
		if ch == 153 {
			// 5760 MHz is 5 MHz below channel center (negative FFT tone 16).
			r.update(0x89e, 1, 1, 1)
			r.bb(0x874, 1, 1)
		} else {
			for reg := uint16(0x880); reg <= 0x89c; reg += 4 {
				r.write(reg, 4, 0)
			}
			r.bb(0x874, 1, 0)
		}
	}
	r.synth8821C(rf)
	if b.Cut == 0 {
		lock := uint32(1)
		if ch >= 57 && ch <= 75 {
			lock = 0
		}
		r.rfField(0, 0xb8, 1<<19, lock)
	}
	r.trim8821C(b, ch)
	r.write(0x483, 1, 0xa0)
	r.bb(reg_wmac_trxptcl_ctl, 0x180, 0)
	r.bb(0x24, 3<<20, 0)
	r.write(0x55c, 1, 0x50)
	r.write(0x638, 1, 0x50)
	bandBit := uint32(0)
	if five {
		bandBit = 0x80
	}
	r.update(0x454, 1, 0x80, bandBit)
	r.write(0x8ac, 4, r.read(0x8ac, 4)&0xffcffc00|0x10010000)
	r.bb(0x8c4, 1<<30, 1)
	rf |= 0xc00
	r.synth8821C(rf)
	r.bb(0x948, 3<<28, 2)
	r.bb(0x94c, 3<<28, 2)
	r.bb(0xc20, 1<<31, 1)
	r.bb(0x8f0, 1<<31, 0)
	r.bb(0x840, 0x1f, 0x10)
	expected := uint32(ch) | 0xc00
	if five {
		expected |= 0x10100
	}
	r.poll(0x2860, 4, 0x10dff, expected, 100*time.Millisecond)
}
