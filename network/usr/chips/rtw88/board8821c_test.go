package rtw88

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/google/gousb"
)

func Test8821CUFactory(t *testing.T) {
	for _, tc := range []struct {
		board, bt, otp   byte
		enabled, coexist bool
		antennas, path   byte
		offset           int
	}{
		{0x20, 0x41, 0xe9, true, true, 1, 1, 4},
		{0x20, 0, 0xe8, false, false, 2, 0, -4},
		{0, 0xff, 0xff, true, false, 1, 0, 0},
	} {
		d := testRadio(t)
		d.regs[0xfc] = 9
		// Section 24, words 0 and 1, holds both the board type and BT wiring.
		copy(d.otp[23:], []byte{0x0f, 0x3c, 0xff, tc.board, 0xff, tc.bt, 0xff})
		d.otp[0x1ef] = tc.otp
		if tc.enabled {
			binary.LittleEndian.PutUint32(d.regs[0x68:], 1<<18)
		}
		u := d.bus()
		u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Number: 2, Class: gousb.ClassVendorSpec}}
		b, err := Inspect8821CU(context.Background(), u)
		if err != nil || b.RFE != 3 || b.Cut != 3 || b.ROM != 2 || b.CrystalCap != 0x2a || b.MAC.String() != "02:11:22:33:44:55" || b.Bluetooth != tc.coexist || b.Antennas != tc.antennas || b.SingleAntennaPath != tc.path || b.ThermalOffset != tc.offset || d.confirm || d.readFuse != 512 || d.regs[0x37]&0x80 != 0 || d.pages != 0 {
			t.Fatalf("board %+v, reads %d, err %v", b, d.readFuse, err)
		}
	}
}

func Test8821CUIdentity(t *testing.T) {
	if len(ids8821CU) != 14 || !Matches8821CU(0x2001, 0x331d) || Matches8821CU(0x0bda, 0x1a2b) {
		t.Fatal("Wi-Fi USB ID table")
	}
	d := testRadio(t)
	u := d.bus()
	if _, err := Inspect8821CU(context.Background(), u); err == nil || d.readFuse != 0 {
		t.Fatal("accessed eFuse on a different chip")
	}
	d.regs[0xfc] = 9
	u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Class: 0xe0}}
	if _, err := Inspect8821CU(context.Background(), u); err == nil || d.readFuse != 0 {
		t.Fatal("accepted a Bluetooth interface")
	}
}
