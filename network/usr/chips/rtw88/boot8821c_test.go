package rtw88

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestFirmwareLayout8821C(t *testing.T) {
	fw, err := parse8821C(nic8821C)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(nic8821C)) != "e9f5168408b6ba80fd1ffa2450c82f694e50b8c741f640dbf5b9da8051e34665" || fw.major != 24 || fw.minor != 8 || len(fw.dmem.data) != 0x7cf0 || len(fw.imem.data) != 0xf5a0 || len(fw.emem.data) != 0xac18 {
		t.Fatal("unexpected RTL8821CU firmware")
	}
	for _, offset := range []int{0, 24, 32, 36, 48, 52, 56, 60} {
		b := bytes.Clone(nic8821C)
		b[offset] ^= 0x10
		if _, err := parse8821C(b); err == nil {
			t.Errorf("accepted invalid header at %d", offset)
		}
	}
	for _, offset := range []int{36, 48, 52} {
		b := bytes.Clone(nic8821C)
		binary.LittleEndian.PutUint32(b[offset:], 0xffffffff)
		if _, err := parse8821C(b); err == nil {
			t.Errorf("accepted oversized segment at %d", offset)
		}
	}
	if _, err := parse8821C(nic8822B); err == nil {
		t.Fatal("accepted RTL8822BU firmware")
	}
	for _, b := range [][]byte{nic8821C[:63], nic8821C[:len(nic8821C)-1], append(bytes.Clone(nic8821C), 0)} {
		if _, err := parse8821C(b); err == nil {
			t.Fatal("accepted malformed length")
		}
	}
}

type firmwareFixture8821C struct {
	*radio8822B
	usb         *usr.USB
	commands    int
	reportReads int
	fault       string
}

func newFirmwareFixture8821C(t *testing.T) *firmwareFixture8821C {
	f := &firmwareFixture8821C{radio8822B: testRadio(t)}
	var err error
	f.fw, err = parse8821C(nic8821C)
	if err != nil {
		t.Fatal(err)
	}
	f.regs[0xfc] = 9
	copy(f.otp[23:], []byte{0x0f, 0x3c, 0xff, 0x20, 0xff, 0x41, 0xff})
	binary.LittleEndian.PutUint32(f.regs[0x68:], 1<<18)
	f.usb = f.bus()
	in, out := f.usb.ControlIn, f.usb.ControlOut
	f.usb.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		if reg >= 0x1a2 && reg <= 0x1ae {
			if reg != 0x1a2+uint16(f.reportReads) || f.regs[0x1a0] != 0x19 {
				t.Fatal("invalid report read")
			}
			f.reportReads++
		}
		return in(req, reg, idx, p)
	}
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x100 && p[0]&macGates != 0 {
			t.Fatal("air MAC enabled during firmware check")
		}
		if reg == 0x1d0 {
			if f.commands != 2 || f.regs[0x1a0] != 0xfd || binary.LittleEndian.Uint32(p) != 0x0300034c || binary.LittleEndian.Uint32(f.regs[0x1f0:]) != 0x11 {
				t.Fatal("invalid by-register board info")
			}
			f.regs[0x1a0], f.regs[0x1a6] = 0x19, 0xd2
		}
		return out(req, reg, idx, p)
	}
	return f
}

func (f *firmwareFixture8821C) sendRecord(ctx context.Context, p []byte) error {
	if p[5] != 0x13 {
		if f.segment == 2 && f.fault == "emem" {
			f.checksumFault = true
		}
		return f.send(ctx, p)
	}
	if f.ready != 1 || f.segment != 3 || f.pages != 35 || len(p) != 80 || binary.LittleEndian.Uint16(p[28:]) != 0x1320 {
		f.t.Fatal("firmware not ready for board info", f.pages)
	}
	if binary.LittleEndian.Uint32(f.regs[0x244:]) != 64000 || binary.LittleEndian.Uint32(f.regs[0x248:]) != 65024 || binary.LittleEndian.Uint16(f.regs[0x240:]) != 411 || binary.LittleEndian.Uint32(f.regs[0x11c:]) != 16127 {
		f.t.Fatal("RTL8821C FIFO layout mismatch")
	}
	if f.fault == "info" {
		return io.ErrShortWrite
	}
	var want [32]byte
	if f.commands == 0 {
		copy(want[:], []byte{1, 0xff, 0xd, 0, 12, 0, 0, 0, 0, 0, 48})
		copy(f.regs[0x8a00:], want[:4])
	} else {
		copy(want[:], []byte{1, 0xff, 0x11, 0, 16, 0, 1, 0, 3, 4, 3, 0x11})
	}
	if !bytes.Equal(want[:], p[48:]) {
		f.t.Fatalf("unexpected firmware command %x", p[48:])
	}
	f.commands++
	return nil
}

func TestBoot8821CU(t *testing.T) {
	for _, fault := range []string{"", "emem", "info", "cancel"} {
		t.Run("fault="+fault, func(t *testing.T) {
			f := newFirmwareFixture8821C(t)
			f.fault = fault
			send := f.sendRecord
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if fault == "cancel" {
				send = func(context.Context, []byte) error { cancel(); return ctx.Err() }
			}
			b, err := boot8821C(ctx, f.usb, f.fw, send, false)
			if f.powerDown != 1 || f.confirm || f.regs[0x100] != 0xea || binary.LittleEndian.Uint16(f.regs[0xaa:]) != 0x8000 || f.regs[0xcb4] != 0x77 || f.regs[0xcb7]&0x30 != 0x20 || f.regs[0xfe08] != 0 {
				t.Fatalf("power/antenna cleanup failed, error %v", err)
			}
			switch fault {
			case "":
				if err != nil || b.PackageType != 5 || f.commands != 2 || f.reportReads != 13 || f.regs[0x1a0] != 0 {
					t.Fatalf("board %+v, report reads %d: %v", b, f.reportReads, err)
				}
			case "emem":
				if err == nil || f.ready != 0 || f.commands != 0 || f.pages != 35 {
					t.Fatalf("EMEM checksum fault: %v", err)
				}
			case "info":
				if !errors.Is(err, io.ErrShortWrite) || f.reportReads != 0 {
					t.Fatal(err)
				}
			case "cancel":
				if !errors.Is(err, context.Canceled) || f.ready != 0 {
					t.Fatal(err)
				}
			}
		})
	}
}
