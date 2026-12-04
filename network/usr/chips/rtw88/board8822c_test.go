package rtw88

import (
	"bytes"
	"context"
	"testing"

	"github.com/google/gousb"
)

func Test8822CUBoard(t *testing.T) {
	for _, tc := range []struct{ board, b9, lo, hi, paths, wantCap, wantPaths byte }{
		{0, 0xff, 0x11, 0x12, 0x4f, 0x3f, 0}, {0x20, 0xff, 0x18, 0x21, 0x33, 0x18, 0x33},
		{0x20, 0xff, 0x18, 0x40, 0x23, 0x40, 0x23}, {0x20, 0x99, 0x40, 0x7f, 0x11, 0x19, 0x11},
	} {
		d := testRadio(t)
		d.regs[0xfc], d.regs[0xf3], d.regs[0xa], d.regs[0x29] = 0x13, 8, 0x20, 0x85
		// Section 42 ends with the first MAC octet at logical 0x157.
		raw := []byte{0x0e, 0x29, 0x81, 0xef, 0x2e, 0xff, tc.b9, 0x0f, 0x3e, 0xff, tc.board, 0x2f, 0x3c, 0xff, tc.paths, 6, 0xff, 0x4f, 0x4e, tc.lo, tc.hi, 0x4f, 0x57, 0xff, 2, 0x6f, 0x58, 0x11, 0x22, 0x33, 0x44, 0x55, 0xff}
		copy(d.otp[:], bytes.Repeat([]byte{0xff}, len(d.otp)))
		copy(d.otp[:], raw)
		// Fill up to the protected tail with no-data headers. The tail must
		// never be parsed as EEPROM records.
		for i := len(raw); i < 388; i++ {
			d.otp[i] = 0x1f
		}
		copy(d.otp[388:], []byte{0xe, 0, 0, 0xff})
		b, err := Inspect8822CU(context.Background(), d.bus())
		if err != nil || b.MAC.String() != "02:11:22:33:44:55" || b.Cut != 3 || b.ROM != 2 || b.RFE != 6 || !b.Autoload || !b.TwoChains || b.Bluetooth != (tc.board == 0x20) || b.PathBitmap != tc.wantPaths || b.CrystalCap != tc.wantCap || d.readFuse != 512 || d.regs[0x29] != 0x84 || d.regs[0x37] != 0x80 {
			t.Fatalf("board %+v, want %+v, err %v", b, tc, err)
		}
	}
	d := testRadio(t)
	if _, err := Inspect8822CU(context.Background(), d.bus()); err == nil || d.readFuse != 0 {
		t.Fatal("unexpected chip reached OTP")
	}
}

func Test8822CUSharedUSBID(t *testing.T) {
	if len(ids8822CU) != 7 {
		t.Fatal("USB IDs")
	}
	d := &gousb.DeviceDesc{Vendor: 0x2357, Product: 0x0137}
	if Matches8822CU(d) {
		t.Fatal("shared ID without descriptors")
	}
	ep := map[gousb.EndpointAddress]gousb.EndpointDesc{0x84: {TransferType: gousb.TransferTypeBulk}}
	d.Configs = map[int]gousb.ConfigDesc{1: {Interfaces: []gousb.InterfaceDesc{{AltSettings: []gousb.InterfaceSetting{{Class: gousb.ClassVendorSpec, Endpoints: ep}}}}}}
	if !Matches8822CU(d) {
		t.Fatal("Realtek WLAN layout")
	}
	ep[0x85] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
	if Matches8822CU(d) {
		t.Fatal("matched a MediaTek board")
	}
	ep[0x85] = gousb.EndpointDesc{TransferType: gousb.TransferTypeInterrupt}
	if !Matches8822CU(d) {
		t.Fatal("interrupt endpoint counted as bulk")
	}
	d.Vendor, d.Product = 0x2001, 0x3329
	if !Matches8822CU(d) {
		t.Fatal("missing D-Link reference ID")
	}
}
