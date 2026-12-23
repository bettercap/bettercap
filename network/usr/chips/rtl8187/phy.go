// RTL8225 RF and baseband setup from FreeBSD urtw(4).
package rtl8187

import (
	"fmt"
	"time"
)

func (b board) calibrate(r *registers, check bool) {
	for range 2 {
		r.rfWrite(b.asic, 2, 0xc4d)
		r.delay(200 * time.Millisecond)
		r.rfWrite(b.asic, 2, 0x44d)
		r.delay(100 * time.Millisecond)
		if !check || r.err != nil || r.rfRead(6)&0x80 != 0 {
			return
		}
	}
	if r.err == nil {
		r.err = fmt.Errorf("rtl8187: RF calibration did not lock")
	}
}

func (b board) initPHY(r *registers) {
	z2 := b.b
	if !b.b {
		r.rfWrite(b.asic, 0, 0x1b7)
		sig8, sig9 := r.rfRead(8), r.rfRead(9)
		r.rfWrite(b.asic, 0, 0xb7)
		z2 = sig8 == 0x588 && sig9 == 0x700
	}
	initial, gain := rfOriginal[:], rxGainOriginal[:]
	switch {
	case b.b:
		initial, gain = rfZ2B[:], rxGainZ2[:]
	case z2:
		initial, gain = rfZ2[:], rxGainZ2[:]
	}
	for _, p := range initial {
		r.rfWrite(b.asic, p[0], p[1])
		r.delay(time.Millisecond)
	}
	r.delay(100 * time.Millisecond)
	if z2 {
		r.rfWrite(b.asic, 0, 0x1b7)
	} else {
		b.calibrate(r, true)
		r.rfWrite(b.asic, 0, 0x127)
	}
	for i, v := range gain {
		r.rfWrite(b.asic, 1, uint16(i+1))
		r.rfWrite(b.asic, 2, v)
	}
	if z2 {
		r.rfWrite(b.asic, 3, 0x80)
		r.rfWrite(b.asic, 5, 4)
		r.rfWrite(b.asic, 0, 0xb7)
		b.calibrate(r, !b.b)
		if !b.b {
			r.delay(200 * time.Millisecond)
		}
		r.rfWrite(b.asic, 0, 0x2bf)
	} else {
		r.rfWrite(b.asic, 0, 0x27)
		r.rfWrite(b.asic, 0, 0x22f)
	}
	if b.b {
		r.w8(URTW_TX_ANTENNA, 3)
		r.phy(false, 0x80, 0x12)
		for i, v := range agcB {
			r.phy(false, 0xf, byte(v))
			r.phy(false, 0xe, byte(i)+0x80)
			r.phy(false, 0xe, 0)
		}
		r.phy(false, 0x80, 0x10)
		for _, p := range ofdmZ2B {
			r.phy(false, byte(p[0]), byte(p[1]))
		}
		for _, p := range [][2]byte{{0x97, 0x46}, {0xa4, 0xb6}, {0x85, 0xfc}} {
			r.phy(false, p[0], p[1])
		}
		r.phy(true, 0xc1, 0x88)
		return
	}
	for i, v := range agcL {
		r.phy(false, 0xb, byte(v))
		r.phy(false, 0xa, byte(i)+0x80)
	}
	ofdm, cck := ofdmOriginal[:], cckOriginal[:]
	if z2 {
		ofdm, cck = ofdmZ2[:], cckZ2[:]
	}
	for _, p := range ofdm {
		r.phy(false, byte(p[0]), byte(p[1]))
	}
	if z2 {
		for i, reg := range []byte{0xb, 0x1b, 0x1d} {
			r.phy(false, reg, byte(gainZ2[4*3+i]))
		}
		r.phy(false, 0x21, 0x37)
	} else {
		for i, reg := range []byte{0xd, 0x23, 0x1b, 0x1d} {
			r.phy(false, reg, byte(gainOriginal[2*4+i]))
		}
	}
	for _, p := range cck {
		r.phy(true, byte(p[0]), byte(p[1]))
	}
	r.w8(0x5b, 0x0d)
	r.phy(true, 0x10, 0x9b)
	r.phy(false, 0x26, 0x90)
	r.w8(URTW_TX_ANTENNA, 3)
	r.w32(URTW_HSSI_PARA, 0x3dc00002)
}

func (b board) tune(r *registers, ch int) {
	r.w8(URTW_CMD, r.r8(URTW_CMD)&^(URTW_CMD_RX_ENABLE|URTW_CMD_TX_ENABLE))
	r.rfWrite(b.asic, 7, pllChannels[ch])
	r.delay(10 * time.Millisecond)
	r.w8(URTW_CMD, URTW_CMD_RX_ENABLE|URTW_CMD_TX_ENABLE)
}
