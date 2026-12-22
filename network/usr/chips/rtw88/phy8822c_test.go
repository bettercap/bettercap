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

func TestRTL8822CURadioInfo(t *testing.T) {
	for _, tc := range []struct {
		dual                        bool
		ants, paths, want, rf, mail byte
	}{
		{true, 2, 0, 0x33, 2, 2}, {true, 1, 0x11, 0x22, 4, 0}, {true, 1, 0x13, 0x22, 4, 0},
		{false, 3, 0x33, 0x11, 4, 0}, {true, 2, 0x13, 0x13, 0, 1}, {true, 2, 0x23, 0x23, 0, 1},
		{false, 0, 0, 0x33, 2, 2}, {true, 1, 0x22, 0x22, 4, 0},
	} {
		b := Board8822CU{TwoChains: tc.dual, AntennaCount: tc.ants, PathBitmap: tc.paths, PackageType: 5}
		if got := b.radioInfo(); got != (fwRadioInfo{tc.rf, tc.mail, tc.want, 5}) {
			t.Fatalf("board %+v, info %+v", tc, got)
		}
	}
}

func TestOperationalPHY8822CU(t *testing.T) {
	for _, fault := range []string{"", "checksum", "status", "unplug", "cancel"} {
		t.Run("fault="+fault, func(t *testing.T) {
			d := testRadio(t)
			d.regs[0xfc] = 0x13
			var err error
			d.fw, err = parse8822C(nic8822C)
			if err != nil {
				t.Fatal(err)
			}
			u := d.bus()
			emulateConverters8822C(d, u)
			out := u.ControlOut
			u.ControlOut = func(req byte, addr, idx uint16, p []byte) error {
				if addr == 0x1d4 || addr == 0x1d8 {
					if p[0] != 0x6d {
						t.Fatal("unexpected calibration command")
					}
					d.regs[0x49c] = p[1] & 1
				}
				return out(req, addr, idx, p)
			}
			b := Board8822CU{Board: Board{Cut: 3, RFE: 6, CrystalCap: 53}, TwoChains: true, PathBitmap: 0x33, AntennaCount: 2, PackageType: 7}
			firmwareHash, phyHash := sha256.New(), sha256.New()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			h2c, acks := 0, 0
			var ack []byte
			send := func(_ context.Context, p []byte) error {
				t.Helper()
				if ack != nil {
					t.Fatal("reused the configuration page before the MCU acknowledged it")
				}
				if d.regs[0x100]&macTX != 0 {
					t.Fatal("enabled RF transmit during receiver setup")
				}
				if d.segment < 3 {
					firmwareHash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(p))))
					firmwareHash.Write(p)
					d.pages++
					d.page = bytes.Clone(p)
					d.regs[0x205] |= 0x80
					return nil
				}
				if h2c < 2 {
					if d.ready != 1 || d.pages != 50 || p[5] != 0x13 {
						t.Fatal("incomplete MCU boot")
					}
					h2c++
					if h2c == 1 {
						copy(d.regs[0x8100:], p[48:52])
					} else if !bytes.Equal(p[56:62], []byte{6, 2, 3, 0x33, 0, 7}) {
						t.Fatalf("operational board info %x", p[56:62])
					}
					return nil
				}
				phyHash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(p))))
				phyHash.Write(p)
				if p[5] == 0x10 {
					d.page = bytes.Clone(p[48:])
					d.regs[0x205] |= 0x80
					return nil
				}
				count := int(binary.LittleEndian.Uint16(p[56:]))
				if p[5] != 0x13 || p[48] != 0x81 || p[50] != 8 || p[58] != 1 || count == 0 || count > 337 || len(d.page) != count*12 || int(binary.LittleEndian.Uint16(p[54:])) != acks+2 {
					t.Fatal("invalid configuration command")
				}
				var offsets, values uint32
				for row := d.page; len(row) >= 12; row = row[12:] {
					switch row[1] & 0x7f {
					case 7, 10:
						offsets += uint32(binary.LittleEndian.Uint16(row[2:]))
						values += binary.LittleEndian.Uint32(row[4:])
					case 0x10, 0x11:
					default:
						t.Fatalf("unexpected PHY opcode %d", row[1])
					}
				}
				// Include descriptor shift and driver information in the ACK.
				ack = make([]byte, 56)
				binary.LittleEndian.PutUint32(ack, 20|1<<16|1<<24)
				ack[11] = 0x10
				body := ack[33:]
				body[0], body[2], body[5], body[6] = 0xff, 1, 0xff, 8
				binary.LittleEndian.PutUint16(body[8:], uint16(acks+2))
				if fault == "checksum" {
					values++
				}
				if fault == "status" {
					body[4] = 2
				}
				binary.LittleEndian.PutUint32(body[12:], offsets)
				binary.LittleEndian.PutUint32(body[16:], values)
				return nil
			}
			read := func(_ context.Context, p []byte) (int, error) {
				if ack == nil {
					t.Fatal("reading without outstanding batch")
				}
				if fault == "unplug" {
					return 0, io.EOF
				}
				if fault == "cancel" {
					cancel()
					return 0, context.Canceled
				}
				// An unrelated packet, a stale ACK and the expected ACK share this URB.
				other := make([]byte, 32)
				other[0] = 8
				n := copy(p, other)
				n += copy(p[n:], ack)
				p[32+33+8]--
				n += copy(p[n:], ack)
				ack = nil
				acks++
				return n, nil
			}
			err = checkReceiver8822C(ctx, u, b, d.fw, send, read)
			if d.confirm || d.powerDown != 1 || d.regs[0x100] != 0xea {
				t.Fatal("receiver cleanup", err)
			}
			if got := fmt.Sprintf("%x", firmwareHash.Sum(nil)); got != "2a1831e7bf66efd57ce061a2df53cd1be5e7aba5455d0fe7b7156bccac2a787a" {
				t.Fatalf("operational MCU transfer digest %s", got)
			}
			if fault != "" {
				if err == nil || acks > 1 || fault == "unplug" && !errors.Is(err, io.EOF) || fault == "cancel" && !errors.Is(err, context.Canceled) {
					t.Fatal(fault, acks, err)
				}
				return
			}
			if err != nil || acks != 24 || h2c != 2 || binary.LittleEndian.Uint32(d.regs[0x1040:])&0xfffc00 != (53|53<<7)<<10 || d.regs[0x1c3c]&3 != 3 {
				t.Fatalf("receiver startup: %d ACKs, %v", acks, err)
			}
			if got := fmt.Sprintf("%x", phyHash.Sum(nil)); got != "d68e0b03171f904757ea29dc27b5f5e31f3bf9315d9854a9420a33df2dd9e8e1" {
				t.Fatalf("PHY transfer digest %s", got)
			}
		})
	}
}
