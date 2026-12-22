package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Test8822CUJaguar3Signal(t *testing.T) {
	// Reference digest from rtl8822cu.rx._phy_rssi, converting None and dBm
	// outside the signed-byte range to the values representable by usr.Frame.
	h := sha256.New()
	for _, n := range []int{0, 2, 3, 8, 16, 20, 32} {
		for _, c := range []cck8822C{{0, 0}, {0, 63}, {5, 37}, {25, 49}, {63, 63}} {
			for kind := range 8 {
				for a := range 256 {
					var p [32]byte
					p[0], p[1], p[2], p[16], p[19] = byte(kind)|0xb0, byte(a), byte(137*a+11), byte(103*a+31), byte(5*a+91)
					h.Write([]byte{byte(c.signal(p[:n]))})
				}
			}
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "3fced02c6105a03aca4a921a6d633b6a3bee7a81981f267a2ea6054977559b99" {
		t.Fatal(got)
	}
}

func Test8822CULiveMonitor(t *testing.T) {
	d := testRadio(t)
	d.regs[0xfc] = 0x13
	u := d.bus()
	u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Class: gousb.ClassVendorSpec, Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{0x84: {TransferType: gousb.TransferTypeBulk}}}}
	opened := errors.New("opened receive endpoint")
	u.In = func(n int) (*gousb.InEndpoint, error) {
		if n != 4 {
			t.Fatal(n)
		}
		return nil, opened
	}
	run := func() error { return Sample8822CU(context.Background(), u, func(usr.Frame) {}) }
	if err := run(); err == nil || errors.Is(err, opened) {
		t.Fatal("sampled cold device", err)
	}
	binary.LittleEndian.PutUint16(d.regs[0x80:], 0xc078)
	d.regs[0x100] = macRX
	binary.LittleEndian.PutUint32(d.regs[0x608:], 0x90000001)
	binary.LittleEndian.PutUint32(d.regs[0x1a98:], 0xc040)
	binary.LittleEndian.PutUint32(d.regs[0x1a70:], 0x0e000000)
	binary.LittleEndian.PutUint32(d.regs[0x1aa8:], 0x00030000)
	r := registers{ctx: context.Background(), usb: u}
	if got := r.cckBounds8822C(); got != (cck8822C{30, 51}) || r.err != nil {
		t.Fatal(got, r.err)
	}
	binary.LittleEndian.PutUint32(d.regs[0x2860:], 36|1<<16)
	binary.LittleEndian.PutUint32(d.regs[0x3c60:], 36)
	if err := run(); err == nil || errors.Is(err, opened) {
		t.Fatal("read the wrong RF window or sampled the wrong band", err)
	}
	binary.LittleEndian.PutUint32(d.regs[0x3c60:], 36|1<<16)
	if err := run(); !errors.Is(err, opened) {
		t.Fatal(err)
	}
}
