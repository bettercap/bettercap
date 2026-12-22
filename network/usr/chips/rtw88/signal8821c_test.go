package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Test8821CUSignal(t *testing.T) {
	for _, tc := range []struct {
		page, power, lna, vga byte
		newAGC, btg           bool
		want                  int8
	}{
		{0, 0, 4, 0, false, true, -6}, {0, 0, 4, 0, false, false, -31},
		{0, 0, 4, 3, false, true, -12}, {0, 0, 10, 0, false, false, -52},
		{0, 0, 15, 31, false, true, -106}, {0, 57, 0, 0, true, true, -43},
		{1, 49, 0, 0, false, true, -61}, {2, 60, 0, 0, true, true, -50},
	} {
		p := make([]byte, 16)
		p[0], p[1], p[2] = tc.page, tc.power, 100
		p[13], p[14] = (tc.lna&7)<<5|tc.vga, (tc.lna>>3)<<7
		if got := (cck8821C{tc.newAGC, tc.btg}).signal(p); got != tc.want {
			t.Fatalf("%+v got %d", tc, got)
		}
	}
	for _, p := range [][]byte{nil, {0}, {0, 40}, {1, 255}} {
		if (cck8821C{}).signal(p) != -128 {
			t.Errorf("malformed status %x", p)
		}
	}
}

func Test8821CUAggregate(t *testing.T) {
	record := func(w uint32, c2h bool) []byte {
		buf := make([]byte, 56)
		binary.LittleEndian.PutUint32(buf, w|9|2<<16|3<<24|1<<26)
		if c2h {
			buf[11] = 0x10
		}
		buf[12] = 11
		buf[24+13] = 4<<5 | 3
		copy(buf[43:], "test!FCS!")
		return buf
	}
	buf := bytes.Join([][]byte{record(1<<14, false), record(0, true), record(1<<15, false), record(0, false), record(0, false)[:49]}, nil)
	seq := decodeAggregate(buf, 2412, cck8821C{btg: true}.signal)
	for range 2 {
		frames := slices.Collect(seq)
		if len(frames) != 1 || string(frames[0].MPDU) != "test!" || frames[0].RSSI != -12 || frames[0].Freq != 2412 || frames[0].Rate != 108 {
			t.Fatal(frames)
		}
		frames[0].MPDU[0] = 0
	}
}

func TestSample8821CUChecksMonitorBeforeUSBRead(t *testing.T) {
	f := newFirmwareFixture8821C(t)
	u := f.usb
	u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Class: gousb.ClassVendorSpec, Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{0x84: {TransferType: gousb.TransferTypeBulk}}}}
	reached := errors.New("opened receive endpoint")
	u.In = func(endpoint int) (*gousb.InEndpoint, error) {
		if endpoint != 4 {
			t.Fatal(endpoint)
		}
		return nil, reached
	}
	sample := func() error { return Sample8821CU(context.Background(), u, Board8821CU{}, func(usr.Frame) {}) }
	if err := sample(); err == nil || errors.Is(err, reached) {
		t.Fatal("opened a cold monitor")
	}
	binary.LittleEndian.PutUint16(f.regs[0x80:], 0xc078)
	f.regs[0x100] = macRX
	binary.LittleEndian.PutUint32(f.regs[0x608:], 0x90000001)
	binary.LittleEndian.PutUint32(f.regs[0x2860:], 36)
	if err := sample(); err == nil || errors.Is(err, reached) {
		t.Fatal("sampled an unlocked band")
	}
	binary.LittleEndian.PutUint32(f.regs[0x2860:], 36|1<<16)
	if err := sample(); !errors.Is(err, reached) {
		t.Fatal(err)
	}
}
