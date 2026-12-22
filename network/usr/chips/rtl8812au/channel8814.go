package rtl8812au

import "time"

func (b Board) band8814(r *registerIO, five bool) {
	r.update8(0x1002, 1, 0) // gate the CCK/OFDM clocks while switching the front end
	band, mode, cck := 0, uint32(3), uint32(5)
	if five {
		band, mode, cck = 1, 2, 15
		r.write8(0x454, 0x80)
		r.update32(0xa80, 1<<18, 1<<18)
	} else {
		r.update32(0x958, 31, 0)
	}
	rfe := b.RFE
	if rfe > 2 {
		rfe = 0
	}
	mux := antennaMux8814[band][rfe]
	for _, reg := range [...]uint16{0xcb0, 0xeb0, 0x18b4} {
		r.write32(reg, mux[0])
	}
	if mux[1] != 0 {
		r.write32(0x1ab4, mux[1])
	}
	r.update32(0x1abc, 0xff<<20, mux[2]<<20)
	r.update32(0xa04, 15<<24, cck<<24)
	r.update32(0x808, 3<<28, mode<<28)
	if !five {
		r.write8(0x454, 0)
		r.update32(0xa80, 1<<18, 0)
	}
	r.update32(0x8ac, 3, 0)
	r.update32(0x82c, 15<<12, 6<<12)
	r.update8(0x1002, 1, 1)
}

func (b Board) notch8814(r *registerIO, ch int) {
	special := b.RFE <= 2 && ch == 153
	tap, enable := uint32(0x7e), uint32(0)
	if special {
		tap, enable = 0xf, 1
	}
	r.update32(0x87c, 0xfe000, tap<<13)
	r.update32(0x874, 1, enable)
	for _, reg := range [...]uint16{0x880, 0x884, 0x898} {
		r.write32(reg, 0)
	}
	if special {
		r.update32(0x89c, 1<<16, 1<<16)
	} else {
		r.write32(0x89c, 0)
	}
	switch b.RFE {
	case 0, 1, 6, 7:
		if ch < len(spurIndex8814) && spurIndex8814[ch] != 0 {
			r.update32(0x87c, 0xfc000, uint32(spurIndex8814[ch])<<14)
			r.update32(0x87c, 1<<13, 1<<13)
		} else {
			r.update32(0x87c, 1<<13, 0)
		}
	}
}

func (b Board) tune8814(r *registerIO, ch int, changeBand bool) {
	if changeBand || (r.read8(0x454)&0x80 != 0) != (ch > 14) {
		b.band8814(r, ch > 14)
	}
	fc, rfBand, agc := uint32(0x96a), uint32(0), uint32(0)
	switch {
	case ch >= 149:
		fc, rfBand, agc = 0x412, 0x501, 3
	case ch == 144:
		fc, rfBand, agc = 0x412, 0x501, 2
	case ch >= 120:
		fc, rfBand, agc = 0x412, 0x301, 2
	case ch >= 100:
		fc, rfBand, agc = 0x452, 0x301, 2
	case ch >= 52:
		fc, rfBand, agc = 0x453, 0x101, 1
	case ch >= 36:
		fc, rfBand, agc = 0x494, 0x101, 1
	}
	r.update32(0x860, 0x1ffe0000, fc<<17)
	rf := rfBand<<8 | uint32(ch) | 0xc00
	for path := range rfReadBase8814 {
		v := r.rfRead8814(path, 0x18)
		r.rfWrite8814(path, 0x18, v&^0x70fff|rf)
	}
	if ch > 14 {
		r.update32(0x958, 31, agc)
	}
	r.write16(0x668, r.read16(0x668)&^0x180)
	r.write8(0x483, 0)
	r.update32(0x8ac, 3, 0)
	r.update32(0x82c, 15<<12, 6<<12)
	b.notch8814(r, ch)
	for _, base := range rfReadBase8814 {
		r.poll(base+0x18*4, 4, 0x70fff, rf, 100*time.Millisecond)
	}
}
