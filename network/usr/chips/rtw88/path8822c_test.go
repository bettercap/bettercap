package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"testing"
)

func Test8822CUReceiverPaths(t *testing.T) {
	for _, tc := range []struct {
		paths                         byte
		cck, ofdm, weight, mode, a, b uint32
	}{
		{0x11, 0, 1, 0x400, 0, 0x2300, 0x7077},
		{0x22, 5, 3, 1 << 22, 0x33312, 0x7770, 0x2030},
		{0x33, 1, 3, 0x400, 0x33312, 0x2300, 0x2030},
		{0x13, 1, 3, 0x400, 0x33312, 0x2300, 0x2030},
	} {
		d := testRadio(t)
		r := registers{ctx: context.Background(), usb: d.bus()}
		b := Board8822CU{Board: Board{RFE: 21}, TwoChains: true, AntennaCount: 2, PathBitmap: tc.paths}
		r.paths8822C(b)
		value := func(addr uint16) uint32 { return binary.LittleEndian.Uint32(d.regs[addr:]) }
		if value(0x4100)&0xfffff != tc.mode || (value(0x1a04)>>24)&15 != tc.cck || value(0x824)&0xf0f0000 != tc.ofdm*0x1010000 || value(0xcc0) != tc.weight || value(0xcc8) != tc.weight {
			t.Fatalf("path mask %#x", tc.paths)
		}
		r.frontEnd8822C(b, 36)
		if value(0x1840) != tc.a || value(0x4144) != tc.b {
			t.Fatalf("5 GHz switch %#x", tc.paths)
		}
		r.frontEnd8822C(b, 1)
		if value(0x1840) != 0x7770 || value(0x4144) != 0x7077 || r.err != nil {
			t.Fatalf("2.4 GHz switch: %v", r.err)
		}
	}
}
func Test8822CUCalibrationRelease(t *testing.T) {
	d := testRadio(t)
	u := d.bus()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := u.ControlOut
	var calls []uint32
	u.ControlOut = func(req byte, addr, idx uint16, p []byte) error {
		if addr == 0x1d4 || addr == 0x1d8 {
			v := binary.LittleEndian.Uint32(p)
			calls = append(calls, v)
			if v == 0x16d {
				cancel()
			}
		}
		return out(req, addr, idx, p)
	}
	r := registers{ctx: ctx, usb: u}
	r.receiverCalibration8822C()
	if !errors.Is(r.err, context.Canceled) || len(calls) != 2 || calls[0] != 0x16d || calls[1] != 0x6d {
		t.Fatalf("%x: %v", calls, r.err)
	}
}
