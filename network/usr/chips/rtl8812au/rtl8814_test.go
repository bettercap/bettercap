package rtl8812au

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func fixture8814(t *testing.T, antenna, rfe, crystal byte, speed gousb.Speed) *fake8812 {
	t.Helper()
	f := new8812()
	f.usb.Dev = &gousb.Device{Desc: &gousb.DeviceDesc{Vendor: 0x0bda, Product: 0x8813, Speed: speed}}
	// Force the board reader to cross physical address 0x200. Normal empty
	// sections consume one byte. Extended sections below program the factory fields.
	otp := bytes.Repeat([]byte{0x1f}, 520)
	otp = append(otp, 0xef, 0x2c, 0, crystal, 0xff, 0xff, 0x2f, 0x3c, 0xff, antenna, rfe, 0xff,
		0x6f, 0x38, 2, 0x11, 0x22, 0x33, 0x44, 0x55, 0x6f, 0x3b, 0x66, 0x77, 0xff)
	binary.LittleEndian.PutUint16(f.reg[0x34:], 0xab12)
	f.usb.ControlOut = func(request byte, reg, idx uint16, p []byte) error {
		if request != 5 || idx != 0 {
			t.Fatal("invalid request")
		}
		switch reg {
		case 0xcf, 0x31, 0x32:
			if len(p) != 1 {
				t.Fatal("invalid eFuse register width")
			}
		case 0x34:
			if len(p) != 2 || binary.LittleEndian.Uint16(p) != 0xa812 {
				t.Fatal("invalid eFuse bank select")
			}
		case 0x33:
			if len(p) != 1 || p[0]&0x80 != 0 || f.reg[0xcf] != 0x69 || f.reg[0x35]&3 != 0 {
				t.Fatal("invalid eFuse read trigger")
			}
			addr := int(f.reg[0x31]) | int(f.reg[0x32]&3)<<8
			if addr >= len(otp) {
				t.Fatalf("read beyond terminator at %#x", addr)
			}
			f.reg[0x30], f.reg[0x33] = otp[addr], p[0]|0x80
			return nil
		default:
			t.Fatalf("unexpected register write %#x", reg)
		}
		copy(f.reg[reg:], p)
		return nil
	}
	return f
}

func TestInspect8814AU(t *testing.T) {
	for _, tc := range []struct {
		antenna, rfe, crystal byte
		speed                 gousb.Speed
		autoload              bool
		paths                 int
	}{
		{0xff, 1, 0x23, gousb.SpeedHigh, true, 4},
		{0xee, 5, 0x23, gousb.SpeedSuper, true, 3},
		{0x66, 0x82, 0xff, gousb.SpeedSuper, true, 4},
		{0xff, 0xff, 0xff, gousb.SpeedSuper, false, 4},
	} {
		f := fixture8814(t, tc.antenna, tc.rfe, tc.crystal, tc.speed)
		if !tc.autoload {
			f.reg[0xa] = 0
		}
		b, err := Inspect8814AU(context.Background(), &f.usb)
		rfe, crystal := tc.rfe, tc.crystal
		if rfe&0x80 != 0 {
			rfe = 1
		}
		if crystal == 0xff {
			crystal = 0x20
		}
		if err != nil || b.RXPaths != tc.paths || b.RFE != rfe || b.CrystalCap != crystal || b.Thermal != 0x18 || b.Autoload != tc.autoload || b.Cut != 1 || b.MAC.String() != "02:11:22:33:66:77" || f.reg[0xcf] != 0 {
			t.Fatalf("factory board %+v, error %v", b, err)
		}
	}
	if len(ids8814AU) != 14 || !Matches8814AU(0x0846, 0x9054) || Matches8814AU(0x0bda, 0x8812) {
		t.Fatal("invalid USB IDs")
	}
}

func TestInspect8814FailsClosed(t *testing.T) {
	f := fixture8814(t, 0xff, 1, 0x23, gousb.SpeedHigh)
	read := f.usb.ControlIn
	f.usb.ControlIn = func(request byte, reg, idx uint16, p []byte) error {
		if reg == 0x30 {
			return io.ErrShortBuffer
		}
		return read(request, reg, idx, p)
	}
	if _, err := Inspect8814AU(context.Background(), &f.usb); !errors.Is(err, io.ErrShortBuffer) || f.reg[0xcf] != 0 {
		t.Fatalf("eFuse read cleanup: %v", err)
	}
	if err := Sample8814AU(context.Background(), &f.usb, func(usr.Frame) { t.Fatal("cold card returned a frame") }); err == nil {
		t.Fatal("accepted a cold card for sampling")
	}
}

func Test8814Receive(t *testing.T) {
	b := Board{chip: rtl8814}
	buf := append(rxRecord(0, 1<<14, false, 1), rxRecord(0, 0, true, 1)...)
	buf = append(buf, rxRecord(1, 0, false, 1)...)
	buf = append(buf, rxRecord(2, 0, false, 10)...)
	buf = append(buf, 1, 2, 3)
	frames := slices.Collect(b.decode(buf, 36))
	if len(frames) != 2 || frames[0].RSSI != -96 || frames[1].RSSI != -50 || frames[0].Freq != 5180 || !bytes.Equal(frames[1].MPDU, bytes.Repeat([]byte{2}, 10)) {
		t.Fatal(frames)
	}
	for lna, want := range []int8{0, 0, -11, -18, 0, -38, 0, -48} {
		if got := b.cckRSSI(byte(lna<<5 | 5)); got != want {
			t.Fatalf("CCK gain %d: got %d, want %d", lna, got, want)
		}
	}
}
