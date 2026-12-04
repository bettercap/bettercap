package rtw88

import (
	"context"
	"errors"
	"time"
)

// On one-antenna boards path A still supplies the synthesizer. OFDM keeps
// both chains clocked when the only connected receive antenna is path B.
func (r *registers) paths8822C(b Board8822CU) {
	paths := b.radioInfo().antennas
	rx := uint32(paths & 15)
	mode := uint32(0x33312)
	if rx == 1 {
		mode = 0
		if paths>>4 != 1 {
			mode = 0x11112
		}
	}
	r.bb(0x4100, 0xfffff, mode)
	var cck, cckClock, barker, cca uint32
	switch rx {
	case 2:
		cck, cckClock, cca = 5, 1, 1
	case 3:
		cck, barker, cca = 1, 1, 1
	}
	r.bb(0x1a04, 0xf000000, cck)
	r.bb(0x1a2c, 1<<5, cckClock)
	r.bb(0x1a2c, 0x60000, barker)
	r.bb(0x1a2c, 0x600000, cca)
	r.resetBB8822C()
	weight, bOnly := uint32(0x400), uint32(0)
	if rx == 2 {
		weight, bOnly = 0, 1
	}
	for _, reg := range [...]uint16{0xcc0, 0xcc8} {
		r.bb(reg, 0x7ff, weight)
		r.bb(reg, 1<<22, bOnly)
	}
	mrc, ofdm := uint32(0), uint32(1)
	if rx != 1 {
		mrc, ofdm = 1, 3
	}
	r.bb(0x1d30, 0x300, mrc)
	r.bb(0x1d30, 0x600000, mrc)
	r.bb(0xc44, 1<<17, mrc)
	r.bb(0xc54, 1<<20, mrc)
	r.bb(0xc38, 1<<24, mrc)
	r.bb(0x824, 0xf0000, ofdm)
	r.bb(0x824, 0xf000000, ofdm)
	r.resetBB8822C()
	r.applyChannel8822C()
}

func (r *registers) frontEnd8822C(b Board8822CU, ch int) {
	if b.RFE != 21 && b.RFE != 22 {
		return
	}
	a, bb := uint32(0x7770), uint32(0x7077)
	if ch > 14 {
		paths := b.radioInfo().antennas & 15
		if paths&1 != 0 {
			a = 0x2300
		}
		if paths&2 != 0 {
			bb = 0x2030
		}
	}
	r.bb(0x1840, 0xffff, a)
	r.bb(0x4144, 0xffff, bb)
}

// The RTL8822C MCU brackets receiver DC calibration with a Bluetooth
// grant handshake. Mailbox zero was consumed by the board information.
func (r *registers) receiverCalibration8822C() {
	r.poll(0xa8, 4, 3<<21, 0, 600*time.Millisecond)
	r.poll(0x1cc, 1, 1<<1, 0, 100*time.Millisecond)
	if r.err != nil {
		return
	}
	r.write(0x1f4, 4, 0)
	r.write(0x1d4, 4, 0x16d)
	r.poll(0x49c, 4, 1, 1, 100*time.Millisecond)
	// Release the calibration grant even after cancellation or a lost ACK.
	release := registers{ctx: context.Background(), usb: r.usb}
	release.poll(0x1cc, 1, 1<<2, 0, 100*time.Millisecond)
	release.write(0x1f8, 4, 0)
	release.write(0x1d8, 4, 0x6d)
	release.poll(0x49c, 4, 1, 0, 100*time.Millisecond)
	r.err = errors.Join(r.err, release.err)
	if r.err != nil {
		return
	}
	r.delay(time.Millisecond)
	if r.read(0x3c00+0xb8*4, 4)&(1<<15) != 0 {
		r.bb(0x3c00+0xb8*4, 0xfffff, 0xc4440)
		r.bb(0x3c00+0xba*4, 0xfffff, 0x6840d)
		r.bb(0x3c00+0xb8*4, 0xfffff, 0x80440)
		r.delay(time.Millisecond)
	}
}
