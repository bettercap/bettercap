package rtw88

import (
	"fmt"
	"time"
)

type agcBounds8822C [16]uint32

// The first RXBB_MAX_GAIN row in each AGC bank defines its OFDM floor.
func agcBoundsFor8822C(agc []phyWord) agcBounds8822C {
	var floors agcBounds8822C
	var seen [16]bool
	for i := range floors {
		floors[i] = 0xd
	}
	for _, r := range agc {
		bank := (r.value >> 22) & 15
		if r.addr == 0x1d90 && r.value&31 == 0x14 && !seen[bank] {
			floors[bank] = r.value >> 16 & 63
			seen[bank] = true
		}
	}
	return floors
}

func (r *registers) serial8822C(enable bool) {
	if !enable {
		r.bb(0x1c90, 1<<8, 0)
		return
	}
	r.bb(0x1c90, 1<<8, 1)
	r.bb(0x1830, 1<<29, 1)
	r.bb(0x4130, 1<<29, 1)
}
func (r *registers) resetBB8822C() {
	for _, v := range [...]uint32{1, 0, 1} {
		r.bb(0, 1<<16, v)
	}
}
func (r *registers) applyChannel8822C() {
	r.resetBB8822C()
	gain := r.read(0x1d70, 4)
	r.write(0x1d70, 4, gain-0x202)
	r.write(0x1d70, 4, gain)
}
func (r *registers) selectAGC8822C(floors agcBounds8822C, ch int) {
	bank := uint32(6)
	switch {
	case ch <= 14:
		for _, reg := range [...]uint16{0x18ac, 0x41ac} {
			r.bb(reg, 0xf000, 5)
		}
	case ch <= 64:
		bank = 1
	case ch <= 144:
		bank = 2
	default:
		bank = 3
	}
	for _, reg := range [...]uint16{0x18ac, 0x41ac} {
		r.bb(reg, 0x1f0, bank)
	}
	r.bb(0x828, 0xf8, floors[bank])
}
func clockOffset8822C(ch int) uint32 {
	for _, b := range [...]struct {
		last int
		word uint32
	}{{10, 0x9aa}, {12, 0x96a}, {14, 0x969}, {51, 0x494}, {55, 0x493}, {111, 0x453}, {119, 0x452}, {172, 0x412}} {
		if ch <= b.last {
			return b.word
		}
	}
	return 0x411
}

func (r *registers) cckChannel8822C(ch int) {
	if ch > 14 {
		r.bb(0x1a80, 1<<18, 1)
		r.bb(0x454, 1<<7, 1)
		r.bb(0x1a9c, 1<<20, 0)
		r.bb(0x1a14, 0x300, 3)
		r.bb(0x1c80, 0x3f000000, 0x22)
		return
	}
	// Channel 14 uses a narrower CCK filter.
	for _, w := range [...]struct {
		reg                uint16
		mask, normal, ch14 uint32
	}{
		{0x1a20, 0xffff0000, 0x5284, 0x3da0}, {0x1a24, 0xffffffff, 0x3e18fec8, 0x4962c931},
		{0x1a28, 0xffff, 0xa88, 0x6aa3}, {0x1a98, 0xffff0000, 0xacc4, 0xaa7b},
		{0x1a9c, 0xffff, 0xc8b2, 0xf3d7}, {0x1aa0, 0xffffffff, 0xfaf0de, 0},
		{0x1aac, 0xffffffff, 0x122344, 0xfe012577}, {0x1ab0, 0xffffffff, 0xfffffff, 0xffff},
		{0x818, 0xf8000000, 0x18, 0x1f},
	} {
		v := w.normal
		if ch == 14 {
			v = w.ch14
		}
		r.bb(w.reg, w.mask, v)
	}
	r.bb(0x1a9c, 1<<20, 1)
	r.bb(0x1a14, 0x300, 0)
	r.bb(0x454, 1<<7, 0)
	r.bb(0x1a80, 1<<18, 0)
	r.bb(0x1c80, 0x3f000000, 15)
}

func (r *registers) bandwidth8822C(floors agcBounds8822C, ch int) {
	word := r.read(0x3c60, 4)&0xfffff | 0x3000
	r.bb(0x810, 0x3ff0, 0x19b)
	r.bb(0x9b0, 0xffc0, 0)
	r.bb(0x9b4, 0x700, 7)
	r.bb(0x9b4, 0x700000, 6)
	r.bb(0x9b0, 15, 0)
	r.bb(0xcbc, 1<<21, 0)
	r.bb(0x1abc, 1<<30, 0)
	r.bb(0x1ae8, 1<<31, 1)
	r.bb(0x1aec, 15, 6)
	r.bb(0x88c, 0xf000, 1)
	if ch <= 14 {
		r.selectAGC8822C(floors, ch)
	}
	r.serial8822C(false)
	for _, window := range [...]uint16{0x3c00, 0x4c00} {
		r.bb(window+0xee*4, 4, 1)
		r.bb(window+0x33*4, 31, 0x12)
		r.bb(window+0x3f*4, 0xfffff, 0x18)
		r.bb(window+0xee*4, 4, 0)
	}
	r.bb(0x3c60, 0xfffff, word)
	r.bb(0x4c60, 0xfffff, word)
	r.serial8822C(true)
	r.bb(0x878, 0xc0000000, 0)
	r.bb(0x878, 1<<28, 1)
	r.applyChannel8822C()
}

func (r *registers) tune8822C(floors agcBounds8822C, ch int) {
	// Keep the live synthesizer trims in bits outside the band/channel fields.
	word := r.read(0x3c60, 4)&0xfffff&^0x703ff | uint32(ch)
	low, dfir1, dfir2 := uint32(1), uint32(1), uint32(1)
	if ch == 11 {
		dfir1 = 3
	}
	if ch == 13 {
		dfir2 = 3
	}
	if ch > 14 {
		low, dfir2 = 0, 3
		word |= 1<<16 | 1<<8
		if ch > 144 {
			word |= 1 << 18
		} else if ch >= 80 {
			word |= 1 << 17
		}
	}
	r.serial8822C(false)
	r.bb(0x3c60, 0xfffff, word)
	r.bb(0x4c60, 0xfffff, word)
	r.bb(0x3f7c, 1<<18, low)
	r.serial8822C(true)
	r.selectAGC8822C(floors, ch)
	r.bb(0xc30, 0xfff, clockOffset8822C(ch))
	r.bb(0x808, 0x700000, dfir1)
	r.bb(0x808, 0x70, dfir2)
	r.cckChannel8822C(ch)
	r.applyChannel8822C()

	r.write(0x483, 1, 0xa0)
	r.bb(0x668, 0x180, 0)
	r.bb(0x24, 3<<20, 0)
	r.write(0x55c, 1, 80)
	r.write(0x638, 1, 80)
	r.update(0x454, 1, 0x80, (1-low)<<7)
	r.bandwidth8822C(floors, ch)
	for _, reg := range [...]uint16{0x3c60, 0x4c60} {
		r.poll(reg, 4, 0x733ff, (word|0x3000)&0x733ff, 50*time.Millisecond)
		if r.err != nil {
			r.err = fmt.Errorf("RTL8822CU tuning channel %d: %w", ch, r.err)
			return
		}
	}
}
