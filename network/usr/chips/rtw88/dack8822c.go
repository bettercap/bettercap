package rtw88

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// The debug port returns signed ten-bit I/Q samples in bits 21:12 and 9:0.
func signed10(v uint32) int { return int((v&1023)^512) - 512 }

func (r *registers) sampleIQ8822C() (int, int) {
	v := r.read(0x2dbc, 4)
	return signed10(v >> 12), signed10(v)
}

func (r *registers) meanIQ8822C() (int, int) {
	var i, q [100]int
	count := 0
	for tries := 0; tries < 10000 && count < len(i) && r.err == nil; tries++ {
		a, b := r.sampleIQ8822C()
		if a >= -100 && a <= 100 && b >= -100 && b <= 100 {
			i[count], q[count] = a, b
			count++
		}
	}
	if r.err != nil {
		return 0, 0
	}
	if count != len(i) {
		r.err = errors.New("RTL8822CU could not collect 100 in-range I/Q samples")
		return 0, 0
	}
	for range 100 {
		slices.Sort(i[:])
		slices.Sort(q[:])
		if i[99]-i[0] <= 5 && q[99]-q[0] <= 5 {
			break
		}
		i[0], q[0] = r.sampleIQ8822C()
		i[99], q[99] = r.sampleIQ8822C()
		if r.err != nil {
			return 0, 0
		}
	}
	si, sq := 0, 0
	for n := 10; n < 90; n++ {
		si += i[n]
		sq += q[n]
	}
	return si / 80, sq / 80
}

type converter8822C struct {
	bank, status uint16
	debug, fifo  uint32
}

var converters8822C = [...]converter8822C{{0x1800, 0x2800, 0x88003, 8}, {0x4100, 0x4500, 0xa8003, 10}}

func packedIQ8822C(i, q int) uint32 { return uint32(i)&1023 | (uint32(q)&1023)<<10 }
func smallIQ8822C(i, q int) bool    { return i > -5 && i < 5 && q > -5 && q < 5 }

func (r *registers) calibrateADC8822C(p converter8822C) (word, bias uint32) {
	var bi, bq int
	for range 10 {
		r.write(0x1c3c, 4, p.debug)
		r.write(0x1c24, 4, 0x10002)
		i, q := r.meanIQ8822C()
		if i != 0 {
			bi = -i
		}
		if q != 0 {
			bq = -q
		}
		word = packedIQ8822C(-i, -q)
		r.write(p.bank+0x68, 4, word)
		r.write(0x1c3c, 4, p.debug|0x100)
		i, q = r.meanIQ8822C()
		if r.err != nil || smallIQ8822C(i, q) {
			return word, packedIQ8822C(bi+16, bq+16)
		}
	}
	r.err = fmt.Errorf("RTL8822CU ADC calibration did not converge at %#x", p.bank)
	return
}
func dacCode8822C(sample int) uint32 {
	if sample > 0 {
		return uint32(0x7f-sample*12/5) & 255
	}
	return uint32(0x80-sample*12/5) & 255
}

func (r *registers) dacPulse8822C(p converter8822C, trimmed bool, ic, qc uint32) {
	b := p.bank
	r.write(b+0xb8, 4, 0x60000000)
	r.delay(2 * time.Millisecond)
	if trimmed {
		r.bb(b+0xbc, 0xe, 6)
	} else {
		r.write(b+0xbc, 4, 0xaff8d)
	}
	r.delay(2 * time.Millisecond)
	r.write(b+0xb0, 4, 0xa11fb89)
	r.write(b+0xcc, 4, 0xa11fb89)
	r.delay(time.Millisecond)
	r.write(b+0xb8, 4, 0x62000000)
	r.write(b+0xd4, 4, 0x62000000)
	r.delay(time.Millisecond)
	if trimmed {
		r.poll(p.status+0x24, 4, 0x7f80000, ic<<19, 200*time.Millisecond)
		r.poll(p.status+0x50, 4, 0x7f80000, qc<<19, 200*time.Millisecond)
	} else {
		r.poll(p.status+8, 4, 0x7fff80, 0x7fff80, 200*time.Millisecond)
		r.poll(p.status+0x34, 4, 0x7fff80, 0x7fff80, 200*time.Millisecond)
	}
	r.write(b+0xb8, 4, 0x02000000)
	r.delay(time.Millisecond)
}

func (r *registers) calibrateDAC8822C(p converter8822C, word, bias uint32) {
	b := p.bank
	for range 10 {
		r.write(b+0x68, 4, word)
		r.write(b+0xc, 4, 0xdff00220)
		if p == converters8822C[0] {
			r.write(b+0x60, 4, 0xf0040ff0)
			r.write(0x1c38, 4, 0xffffffff)
		}
		r.write(b+0x10, 4, 0x2d508c5)
		r.write(0x9b4, 4, 0xdb66db00)
		for _, ctrl := range [...]uint16{b + 0xb0, b + 0xcc} {
			r.write(ctrl, 4, 0xa11fb88)
			r.write(ctrl+12, 4, 0x8ff81)
			r.write(ctrl+16, 4, 0x3d208)
		}
		r.dacPulse8822C(p, false, 0, 0)
		r.write(b+0xbc, 4, 0x8ff87)
		r.write(0x9b4, 4, 0xdb6db600)
		r.write(b+0x10, 4, 0x2d508c5)
		r.write(b+0xbc, 4, 0x8ff87)
		r.write(b+0x60, 4, 0xf0000000)
		for _, dc := range [...]uint16{b + 0xbc, b + 0xd8} {
			r.bb(dc, 0xf0000000, 0)
			r.bb(dc+4, 15, 8)
		}
		r.write(0x1b00, 4, p.fifo)
		r.write(0x1bcc, 1, 0x3f)
		r.write(b+0xc, 4, 0xdff00220)
		r.write(b+0x10, 4, 0x2d508c5)
		r.write(0x1c3c, 4, p.debug|0x100)
		i, q := r.meanIQ8822C()
		ic, qc := dacCode8822C(i), dacCode8822C(q)
		r.write(b+0xc, 4, 0xdff00220)
		r.write(b+0x10, 4, 0x2d508c5)
		r.write(0x9b4, 4, 0xdb66db00)
		for lane, code := range [...]uint32{ic, qc} {
			ctrl := b + 0xb0 + uint16(lane)*0x1c
			r.write(ctrl, 4, 0xa11fb88)
			r.write(ctrl+12, 4, 0xc008ff81|uint32(lane)<<29)
			r.write(ctrl+16, 4, 0x3d208)
			r.bb(ctrl+12, 0xf0000000, code&15)
			r.bb(ctrl+16, 15, code>>4)
		}
		r.dacPulse8822C(p, true, ic, qc)
		r.bb(b+0xbc, 0xe, 3)
		r.write(0x9b4, 4, 0xdb6db600)
		r.write(b+0x68, 4, bias)
		r.write(b+0x10, 4, 0x2d508c5)
		r.write(b+0x60, 4, 0xf0000000)
		i, q = r.meanIQ8822C()
		if r.err != nil || smallIQ8822C(signed10(uint32(i-16)), signed10(uint32(q-16))) {
			return
		}
	}
	r.err = fmt.Errorf("RTL8822CU DAC calibration did not converge at %#x", b)
}

func (r *registers) calibrateConverters8822C() {
	if r.err != nil {
		return
	}
	// Restore the BB and RF routing even if USB cancels during a measurement.
	regs := [...]uint16{0x180c, 0x1810, 0x410c, 0x4110, 0x1c3c, 0x1c24, 0x1d70, 0x9b4, 0x1a00, 0x1a14, 0x1d58, 0x1c38, 0x1e24, 0x1e28, 0x1860, 0x4160, 0x3e3c, 0x4e3c}
	var saved [len(regs)]uint32
	for i, addr := range regs {
		saved[i] = r.read(addr, 4)
	}
	if r.err != nil {
		return
	}
	defer func() {
		restore := registers{ctx: context.Background(), usb: r.usb}
		for _, path := range converters8822C {
			restore.write(0x1b00, 4, path.fifo)
			restore.write(0x1bcc, 1, 0)
			restore.bb(path.bank+0x30, 1<<30, 1)
		}
		for i, addr := range regs {
			restore.write(addr, 4, saved[i])
		}
		r.err = errors.Join(r.err, restore.err)
	}()
	r.bb(0x1d58, 0xff8, 0x1ff)
	r.bb(0x1a00, 3, 2)
	r.bb(0x1a14, 0x300, 3)
	r.write(0x1d70, 4, 0x7e7e7e7e)
	for _, p := range converters8822C {
		r.bb(p.bank+0xc, 3, 0)
	}
	for _, p := range converters8822C {
		r.write(0x1b00, 4, p.fifo)
		r.write(0x1bcc, 1, 0x3f)
	}
	r.bb(0x1e24, 1<<31, 0)
	r.bb(0x1e28, 15, 3)
	for path, p := range converters8822C {
		b := p.bank
		r.bb(b+0x30, 1<<30, 0)
		if path == 1 {
			r.write(b+0x30, 4, 0x30db8041)
		}
		r.write(b+0x60, 4, 0xf0040ff0)
		r.write(b+0xc, 4, 0xdff00220)
		r.write(b+0x10, 4, 0x2dd08c4)
		r.write(b+0xc, 4, 0x10000260)
		r.write(0x1808, 4, 0x10000)
		r.write(0x4108, 4, 0x10000)
		word, bias := r.calibrateADC8822C(p)
		r.write(0x1c3c, 4, 3)
		r.write(b+0xc, 4, 0x10000260)
		r.write(b+0x10, 4, 0x2d508c4)
		r.bb(uint16(0x3e3c+path*0x1000), 1<<13, 1)
		r.calibrateDAC8822C(p, word, bias)
		r.write(b+0x68, 4, 0)
		r.write(b+0x10, 4, 0x2d508c4)
		r.bb(b+0xbc, 1, 0)
		r.bb(b+0x30, 1<<30, 1)
		if r.err != nil {
			return
		}
	}
}
