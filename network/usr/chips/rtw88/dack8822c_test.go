package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func emulateConverters8822C(d *radio8822B, u *usr.USB) {
	in := u.ControlIn
	word := func(a uint16) uint32 { return binary.LittleEndian.Uint32(d.regs[a:]) }
	for _, p := range converters8822C {
		for _, off := range [...]uint16{8, 0x34} {
			binary.LittleEndian.PutUint32(d.regs[p.status+off:], 0x7fff80)
		}
	}
	u.ControlIn = func(req byte, a, idx uint16, buf []byte) error {
		switch a {
		case 0x2dbc:
			v := uint32(0)
			debug := word(0x1c3c)
			for _, p := range converters8822C {
				switch {
				case debug == p.debug:
					v = uint32(3<<12 | 1022) // ADC I=3, Q=-2
				case debug == p.debug|0x100 && word(p.bank+0x68) == packedIQ8822C(13, 18):
					v = 16<<12 | 16
				case debug == p.debug|0x100 && word(p.bank+0xc) == 0xdff00220:
					v = uint32(4<<12 | 1020)
				}
			}
			binary.LittleEndian.PutUint32(d.regs[a:], v)
		case 0x2824, 0x2850, 0x4524, 0x4550:
			for _, p := range converters8822C {
				for lane, off := range [...]uint16{0x24, 0x50} {
					if a != p.status+off {
						continue
					}
					dc := p.bank + 0xbc + uint16(lane)*0x1c
					code := word(dc)>>28 | (word(dc+4)&15)<<4
					binary.LittleEndian.PutUint32(d.regs[a:], code<<19)
				}
			}
		}
		return in(req, a, idx, buf)
	}
}

func TestRTL8822CConverterCalibration(t *testing.T) {
	for _, fault := range []string{"", "cancel", "DAC readback"} {
		t.Run(fault, func(t *testing.T) {
			d := testRadio(t)
			u := d.bus()
			emulateConverters8822C(d, u)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			samples := 0
			read := u.ControlIn
			u.ControlIn = func(req byte, a, idx uint16, buf []byte) error {
				if a == 0x2dbc {
					samples++
					if fault == "cancel" && samples == 150 {
						cancel()
					}
				}
				if fault == "DAC readback" && a == 0x4524 {
					return errors.New("DAC readback unplug")
				}
				return read(req, a, idx, buf)
			}
			r := registers{ctx: ctx, usb: u}
			binary.LittleEndian.PutUint32(d.regs[0x1c24:], 0xd1a3c)
			binary.LittleEndian.PutUint32(d.regs[0x4e3c:], 0xab123)
			r.calibrateConverters8822C()
			if binary.LittleEndian.Uint32(d.regs[0x1c24:]) != 0xd1a3c || binary.LittleEndian.Uint32(d.regs[0x4e3c:]) != 0xab123 || d.regs[0x1bcc] != 0 {
				t.Fatal("failed to restore RF and sample routing")
			}
			if fault != "" {
				if r.err == nil || fault == "cancel" && !errors.Is(r.err, context.Canceled) {
					t.Fatal(fault, r.err)
				}
				return
			}
			if r.err != nil || samples != 800 {
				t.Fatalf("%d samples: %v", samples, r.err)
			}
			for _, p := range converters8822C {
				for n, off := range [...]uint16{0x24, 0x50} {
					code := binary.LittleEndian.Uint32(d.regs[p.status+off:]) >> 19 & 255
					if code != [...]uint32{118, 137}[n] {
						t.Fatalf("path %#x converter trim %#x", p.bank, code)
					}
				}
			}
		})
	}
}

func TestRTL8822CTrimmedMean(t *testing.T) {
	d := testRadio(t)
	u := d.bus()
	in := u.ControlIn
	samples := 0
	u.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x2dbc {
			samples++
			i, q := 1, -2
			switch {
			case samples <= 3:
				i = 107 // rejected
			case samples <= 13:
				i, q = 3, -3
			case samples <= 23:
				i, q = -1, 0
			}
			binary.LittleEndian.PutUint32(d.regs[reg:], (uint32(i)&1023)<<12|uint32(q)&1023)
		}
		return in(req, reg, idx, p)
	}
	r := registers{ctx: context.Background(), usb: u}
	i, q := r.meanIQ8822C()
	if r.err != nil || samples != 103 || i != 1 || q != -2 {
		t.Fatal(i, q, samples, r.err)
	}
}
