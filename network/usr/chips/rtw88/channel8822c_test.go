package rtw88

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"
)

func Test8822CUChannelPrograms(t *testing.T) {
	// Digest from wifit3.switch_channel with its receive configuration and
	// two independent initial register images. Include the full register file.
	var floors agcBounds8822C
	for i := range floors {
		floors[i] = uint32(3*i+7) & 31
	}
	ascending := channels8822B[:]
	descending := slices.Clone(ascending)
	slices.Reverse(descending)
	h := sha256.New()
	for _, seed := range []byte{3, 73} {
		d := testRadio(t)
		for i := range d.regs {
			d.regs[i] = byte(i*113) + seed
		}
		r := registers{ctx: context.Background(), usb: d.bus()}
		for _, ch := range slices.Concat(ascending, descending) {
			r.tune8822C(floors, ch)
			if r.err != nil {
				t.Fatal(ch, r.err)
			}
			h.Write(d.regs[:])
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "23670e18ff3e380960b9cc23c53c8e7cb9409d72c8ec1a576fd8a45b8f5af191" {
		t.Fatal(got)
	}
}

func Test8822CUAGCFloors(t *testing.T) {
	rows := []phyWord{
		{0x1d90, 0x14000000}, {0x1d94, 0x800014}, {0x1d90, 2<<22 | 5<<16 | 0x14},
		{0x1d90, 2<<22 | 7<<16 | 0x14}, {0x1d90, 3<<22 | 0x14},
	}
	f := agcBoundsFor8822C(rows)
	if f[2] != 5 || f[3] != 0 || f[0] != 13 {
		t.Fatal(f)
	}
}

func Test8822CUTuneChecksBothPaths(t *testing.T) {
	d := testRadio(t)
	u := d.bus()
	out := u.ControlOut
	u.ControlOut = func(req byte, addr, idx uint16, p []byte) error {
		if addr == 0x4c60 {
			return nil
		}
		return out(req, addr, idx, p)
	}
	r := registers{ctx: context.Background(), usb: u}
	r.tune8822C(agcBoundsFor8822C(nil), 149)
	if r.err == nil {
		t.Fatal("missed failed path B tune")
	}
}
