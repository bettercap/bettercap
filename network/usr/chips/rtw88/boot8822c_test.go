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
)

func TestFirmwareLayout8822C(t *testing.T) {
	fw, err := parse8822C(nic8822C)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(nic8822C)) != "87291ebb20f46c75b16bbab85572eb1d7487dc550814f5f4cba4e9f465a85b51" || fw.major != 9 || fw.minor != 17 || fw.syncClock || len(fw.dmem.data) != 0x4710 || len(fw.imem.data) != 0xd968 || len(fw.emem.data) != 0x1eef8 {
		t.Fatal("unexpected RTL8822CU image")
	}
	for _, image := range [][]byte{nic8822B, nic8821C, nic8822C[:len(nic8822C)-1]} {
		if _, err := parse8822C(image); err == nil {
			t.Fatal("accepted an incompatible firmware image")
		}
	}
	if _, err := parse8822B(nic8822C); err == nil {
		t.Fatal("8822B accepted 8822C firmware")
	}
}

func TestBoot8822CU(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cut   byte
		warm  bool
		fault string
	}{
		{"B cut", 1, false, ""}, {"warm D cut", 3, true, ""}, {"EMEM checksum", 3, false, "emem"}, {"board command failure", 3, false, "info"}, {"test silicon", 3, false, "silicon"}, {"busy command ring", 3, false, "ring"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testRadio(t)
			var err error
			d.fw, err = parse8822C(nic8822C)
			if err != nil {
				t.Fatal(err)
			}
			d.regs[0xfc], d.regs[0xf1], d.regs[0xf3], d.regs[0x29], d.regs[0xa], d.regs[0x1018] = 0x13, tc.cut<<4, 8, 0x85, 0x20, 7
			if tc.warm {
				d.regs[0x100], d.regs[0x80], d.regs[0x81] = 0, 0x78, 0xc0
			}
			if tc.fault == "ring" {
				d.regs[0x10d4] = 32
			}
			if tc.fault == "silicon" {
				d.regs[0xf2] = 0x10
			}
			copy(d.otp[:], bytes.Repeat([]byte{0xff}, len(d.otp)))
			copy(d.otp[:], []byte{0x0e, 0x29, 0x81, 0xef, 0x2e, 0xff, 0x35, 0x0f, 0x3e, 0xff, 0x20, 0x2f, 0x3c, 0xff, 0x33, 6, 0xff, 0x4f, 0x4e, 0x18, 0x21, 0x4f, 0x57, 0xff, 2, 0x6f, 0x58, 0x11, 0x22, 0x33, 0x44, 0x55, 0xff})
			u := d.bus()
			in, out := u.ControlIn, u.ControlOut
			cmds, reportBytes := 0, 0
			u.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
				if reg >= 0x1a2 && reg <= 0x1ae {
					if reg != 0x1a2+uint16(reportBytes) || d.regs[0x1a0] != 0x19 {
						t.Fatal("out of order capability report")
					}
					reportBytes++
				}
				return in(req, reg, idx, p)
			}
			u.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
				if reg == 9 || reg == 0x100 && p[0]&macGates != 0 {
					t.Fatalf("unexpected write to %#x: %x", reg, p)
				}
				if reg == 0x1d0 {
					if cmds != 2 || d.regs[0x1a0] != 0xfd || binary.LittleEndian.Uint32(p) != 0x64c|uint32(tc.cut)<<24 || binary.LittleEndian.Uint32(d.regs[0x1f0:]) != 0x11 {
						t.Fatalf("unexpected board mailbox: %x", p)
					}
					d.regs[0x1a0], d.regs[0x1a6], d.regs[0x1a7], d.regs[0x1a8] = 0x19, 0xf1, 0x97, 0x4c
				}
				return out(req, reg, idx, p)
			}
			send := func(ctx context.Context, p []byte) error {
				if p[5] != 0x13 {
					if tc.fault == "emem" && d.segment == 2 {
						d.checksumFault = true
					}
					return d.send(ctx, p)
				}
				if tc.fault == "info" {
					return io.ErrShortWrite
				}
				if len(p) != 80 || binary.LittleEndian.Uint16(p[28:]) != 0x1320 || d.ready != 1 || d.segment != 3 || d.pages != 50 {
					t.Fatalf("board command before MCU ready (pages %d)", d.pages)
				}
				if binary.LittleEndian.Uint32(d.regs[0x244:]) != 0x3e100 || binary.LittleEndian.Uint32(d.regs[0x248:]) != 0x3e500 || binary.LittleEndian.Uint16(d.regs[0x240:]) != 1745 || binary.LittleEndian.Uint16(d.regs[0x204:]) != 0x792 || binary.LittleEndian.Uint16(d.regs[0x169c:]) != 1998 {
					t.Fatal("unexpected FIFO layout")
				}
				var want [32]byte
				if cmds == 0 {
					copy(want[:], []byte{1, 0xff, 0xd, 0, 12, 0, 0, 0, 0, 0, 56})
					copy(d.regs[0x8100:], want[:4])
				} else {
					copy(want[:], []byte{1, 0xff, 0x11, 0, 16, 0, 1, 0, 6, 4, tc.cut, 0x11})
				}
				if !bytes.Equal(p[48:], want[:]) {
					t.Fatalf("invalid firmware command %x", p[48:])
				}
				cmds++
				return nil
			}
			b, err := boot8822C(context.Background(), u, d.fw, send)
			if tc.fault == "silicon" {
				if err == nil || d.pages != 0 || d.readFuse != 0 || d.powerDown != 0 {
					t.Fatal("touched test silicon", err)
				}
				return
			}
			stops := 1
			if tc.warm {
				stops++
			}
			if d.powerDown != stops || d.confirm || d.regs[0x100] != 0xea || binary.LittleEndian.Uint16(d.regs[0xaa:]) != 0x8000 || (d.regs[0x1018]&3 == 0) != (tc.cut == 1) {
				t.Fatalf("power state after firmware check, stops %d: %v", d.powerDown, err)
			}
			switch tc.fault {
			case "":
				if err != nil || b.PackageType != 7 || b.HardwareSubtype != 9 || b.AntennaCount != 2 || cmds != 2 || reportBytes != 13 || d.regs[0x1a0] != 0 {
					t.Fatalf("report %+v: %v", b, err)
				}
			case "emem":
				if err == nil || d.ready != 0 || d.pages != 50 || cmds != 0 || reportBytes != 0 {
					t.Fatalf("EMEM fault: %v", err)
				}
			case "ring":
				if err == nil || cmds != 0 || reportBytes != 0 || d.ready != 1 {
					t.Fatalf("busy ring: %v", err)
				}
			case "info":
				if !errors.Is(err, io.ErrShortWrite) || reportBytes != 0 {
					t.Fatal(err)
				}
			}
		})
	}
}
