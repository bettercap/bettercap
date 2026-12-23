package rtl8812au

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func fixture92C(sys uint32, bonded bool, board byte, image []byte) *receiverFixture {
	f := monitorFixture()
	f.expected = image[32:]
	f.blockSize = 64
	f.reg[4] = 2
	f.reg[0xfe66] = 0x21 // high, normal
	f.reg[0xa] = 0x20
	binary.LittleEndian.PutUint32(f.reg[0xf0:], sys)
	if bonded {
		f.reg[0xee] = 0x40
	}
	copy(f.fuse[:], []byte{0x0e, 0x29, 0x81, 0x27, 0x02, 0x12, 0x3c, 0x34, 0x56, 0x78, 0x9a, 0xfe, 0x12, board << 5, 0xff})
	f.fuse[0x1fa] = 0xec
	write := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		old := f.reg[0x80]
		if err := write(req, reg, idx, p); err != nil {
			return err
		}
		if reg >= 0x1000 && reg < 0x2000 {
			f.reg[0x80] &^= 4 // 92C checksum is reported when the gate closes
		}
		switch reg {
		case R92C_HMETFR + 3:
			if p[0] == 0x20 {
				f.reg[3] &^= 4
			}
		case R92C_MCUFWDL:
			if len(p) == 4 && p[0]&5 == 5 {
				f.offset = 0
				f.attempts++
				f.reg[0x80] &^= 4
			}
			if len(p) == 4 && old&1 != 0 && p[0]&1 == 0 && f.checksum && bytes.Equal(f.ram[:f.offset], f.expected) {
				f.reg[0x80] |= 4
			}
			// NIC ROM acknowledges RDY itself. No 8812 MCU wrapper reset.
			if len(p) == 4 && p[0]&3 == 2 && f.reg[3]&4 != 0 && f.checksum && f.initialized && bytes.Equal(f.ram[:f.offset], f.expected) {
				f.reg[0x80] |= 0xc0
			}
		case 0x840, 0x844:
			if len(p) == 4 {
				v := binary.LittleEndian.Uint32(p)
				path := int(reg-0x840) / 4
				f.rf[path][byte(v>>20)&63] = v & 0xfffff
				if byte(v>>20) == 0x18 {
					f.rf[path][0x18] &^= R92C_RF_CHNLBW_LCSTART
				}
			}
		case 0x824, 0x82c:
			if len(p) == 4 && p[3]&0x80 != 0 {
				path := int(reg-0x824) / 8
				v := f.rf[path][byte(binary.LittleEndian.Uint32(p)>>23)&63]
				binary.LittleEndian.PutUint32(f.reg[0x8a0+path*4:], v)
				binary.LittleEndian.PutUint32(f.reg[0x8b8+path*4:], v)
			}
		case 0xe48, 0xe60:
			if len(p) == 4 {
				path := 0
				if reg == 0xe60 {
					path = 1
				}
				for i, v := range []uint32{0x100, 1, 0xfc, 0x3f4} {
					binary.LittleEndian.PutUint32(f.reg[0xe94+32*path+8*i:], v<<16)
				}
			}
		}
		return nil
	}
	return f
}

func Test92CBoards(t *testing.T) {
	const single = 0x04400735 // SYS_CFG on the upstream 0bda:8176 board
	for _, tc := range []struct {
		sys             uint32
		bonded          bool
		option          byte
		chains, variant int
		firmware, hash  string
	}{
		{single, false, 0, 1, rtl8188cuBoard, "rtl8192cufw_TMSC.bin", "c083f2db36ef33d0ffffc979aba1d40f55fa9dc38dce50f26e0108a21c080286"},
		{single | 1<<19, false, 1, 1, rtl8188ruBoard, "rtl8192cufw_A.bin", "32846065b017c8b1d2d448e8c0ea2f5e741424809be49f2c6a6261339cd0b0cf"},
		{single | 1<<19 | 1<<12, false, 2, 1, rtl8188ceBoard, "rtl8192cufw_B.bin", "479e5e6732b0e07cfcab4cc190b8c30465c0b7f8c0ed22d742bedd4412cbcf2a"},
		{single | 1<<19 | 1<<27, true, 2, 2, rtl8192ceBoard, "rtl8192cufw_A.bin", "32846065b017c8b1d2d448e8c0ea2f5e741424809be49f2c6a6261339cd0b0cf"},
		{single | 1<<19 | 1<<27, false, 0, 2, rtl8192cuBoard, "rtl8192cufw_TMSC.bin", "c083f2db36ef33d0ffffc979aba1d40f55fa9dc38dce50f26e0108a21c080286"},
	} {
		f := fixture92C(tc.sys, tc.bonded, tc.option, fw92cTSMC)
		d := driver{chip: rtl8192cu}
		if err := d.Prepare(context.Background(), &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		name, img := d.board.firmware92C()
		fw, err := rtl8192cu.parseFirmware(img)
		if d.MAC().String() != "02:12:34:56:78:9a" || d.board.cu.paBias != 0xec || d.board.chains92C() != tc.chains || d.board.variant92C() != tc.variant ||
			name != tc.firmware || fmt.Sprintf("%x", sha256.Sum256(img)) != tc.hash || err != nil || fw.version != 88 || fw.subversion != 2 || f.reg[0xcf] != 0 || f.reg[0x100] != 0 {
			t.Fatalf("board %+v firmware %s %v", d.board, name, err)
		}
	}
	for _, why := range []string{"autoload", "external EEPROM", "prototype", "bad ROM", "invalid MAC", "short eFuse write"} {
		t.Run(why, func(t *testing.T) {
			f := fixture92C(single, false, 0, fw92cTSMC)
			switch why {
			case "autoload":
				f.reg[0xa] = 0
			case "external EEPROM":
				f.reg[0xa] |= 0x10
			case "prototype":
				f.reg[0xf2] |= 0x80
			case "bad ROM":
				f.fuse[1] = 0
			case "invalid MAC":
				f.fuse[4] = 0xff
			case "short eFuse write":
				f.fail = 0x31
			}
			d := driver{chip: rtl8192cu}
			err := d.Prepare(context.Background(), &f.usb, nil)
			if err == nil || d.usb != nil || f.reg[0xcf] != 0 || f.reg[0x100] != 0 {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func Test92CMonitor(t *testing.T) {
	if len(usbIDs92C) != 72 {
		t.Fatalf("got %d USB profiles", len(usbIDs92C))
	}
	for _, id := range usbIDs92C {
		dev, ok := usr.Lookup(id.vid, id.pid)
		if !ok || dev.Info.ReceiveOnly || !slices.Equal(dev.Info.Bands, []int{2}) || dev.New().(*driver).chip != rtl8192cu {
			t.Fatalf("invalid profile %+v", id)
		}
	}
	for _, dual := range []bool{false, true} {
		t.Run(fmt.Sprint("dual=", dual), func(t *testing.T) {
			id := uint16(0x8176)
			sys := uint32(0x04400735)
			image := fw92cTSMC
			if dual {
				id = 0x8178
				sys |= 1<<27 | 1<<19 | 1<<12
				image = fw92cB
			}
			profile, _ := usr.Lookup(0x0bda, id)
			d := profile.New().(*driver)
			f := fixture92C(sys, false, 0, image)
			d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
			d.openTX = nil
			t.Cleanup(func() { _ = d.Close() })
			for run := range 2 {
				if err := d.Prepare(context.Background(), &f.usb, nil); err != nil {
					t.Fatal(err)
				}
				if run == 0 {
					f.interruptAt = 4096 + 64
				}
				if err := d.Open(context.Background()); err != nil {
					t.Fatal(err)
				}
				waitFor(t, f.reads)
				if f.offset != len(image)-32 || f.pages[248] != 255 || f.pages[255] != 249 || f.reg[0x100]&0xc0 != 0x80 || f.reg[0x115] != 0 || binary.LittleEndian.Uint16(f.reg[0x116:]) != 0x27ff ||
					f.reg[0x200] != 9 || f.reg[0x214] != 8 || !bytes.Equal(d.MAC(), f.reg[0x610:0x616]) || f.reg[0xfe55]&8 != 0 {
					t.Fatal("firmware, queues, MAC or DMA incorrect")
				}
				if run == 0 && f.attempts != 2 {
					t.Fatalf("firmware attempts=%d", f.attempts)
				}
				for path := range d.board.chains92C() {
					iq := binary.LittleEndian.Uint16(f.reg[0xc14+8*path:])
					if iq != 0xd0fc || f.rf[path][0x15] != 0xcf406 {
						t.Fatalf("path %d RX IQ=%x RF bias=%x", path, iq, f.rf[path][0x15])
					}
				}
				f.fail = 0x603
				if err := d.SetChannel(6, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0xc0 != 0 {
					t.Fatalf("retune failure: %v", err)
				}
				if len(d.Channels()) != 14 || d.SetChannel(36, true) == nil {
					t.Fatal("unexpected supported channels")
				}
				for _, ch := range d.Channels() {
					if err := d.SetChannel(ch, true); err != nil {
						t.Fatal(err)
					}
					if f.rf[0][0x18]&0xfff != 0x400|uint32(ch) || (dual && f.rf[1][0x18]&0x3ff != uint32(ch)) {
						t.Fatalf("wrong channel %d", ch)
					}
				}
				pkt := rxRecord(0x55, 0, false, 4)
				pkt[30] = 116 // combined-power report after two shift bytes
				f.packets <- pkt
				waitFor(t, f.reads)
				f.packets <- pkt
				frame := waitFor(t, d.Frames())
				if frame.Freq != 2484 || frame.RSSI != -42 || frame.Rate != 12 || !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{0x55}, 10)) {
					t.Fatalf("frame %+v", frame)
				}
				waitFor(t, f.reads)
				f.packets <- nil
				<-d.Disconnected()
				if err := d.Close(); err != nil || f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[0x1c] != 14 || binary.LittleEndian.Uint16(f.reg[4:]) != 0x4802 {
					t.Fatalf("close: %v", err)
				}
			}
		})
	}
}

func Test92CWarmUMC(t *testing.T) {
	for _, bonded := range []bool{false, true} {
		sys := uint32(1 << 19)
		if bonded {
			sys |= 1 << 27
		}
		f := fixture92C(sys, bonded, 1, fw92cA)
		f.reg[3] |= 4
		f.reg[0x80] = 0xc2 // an earlier owner left the MCU running from RAM
		ctx := context.Background()
		d := driver{chip: rtl8192cu, openRX: func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }}
		if err := d.Prepare(ctx, &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		waitFor(t, f.reads)
		gain := f.rf[0][0x1a]
		pathMask := f.reg[0xc04]
		paths := d.board.chains92C()
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
		if (!bonded && (paths != 1 || gain != 0x30255)) || (bonded && (paths != 2 || pathMask != 0x23)) {
			t.Fatalf("bonded=%v paths=%d gain=%x OFDM=%x", bonded, paths, gain, pathMask)
		}
	}
}

func Test92CPrograms(t *testing.T) {
	// SHA-256 over LE uint32 (address,value) pairs emitted by a C walker
	// compiled against FreeBSD's original conditional BB, AGC and RF programs.
	for variant, want := range []string{
		"b829e25b5ecda79980b0351d450394df2fd5d7fa942e481bc60403e38a09633d",
		"ebef4ebbe6e6b4aeac77b935f1a626ea2520216480da3668037e646005dead8a",
		"cdb2c96295117d59e0efc196692e9277c5d804fa6c5fce7d63099273e4af0a7b",
		"c8d9a41e9e7444d59a816928411c1eb3bf08f6fda5d16024f47ec7edc8424dcd",
		"a6cbf639d5af9da6c97be7d7e4db2f0a4b9b2e5e386309938106b8f1db379c05",
	} {
		p := programs92C[variant]
		groups := [][]tableRow{mac92C, p.bb, p.agc, p.radio}
		if variant == rtl8192cuBoard || variant == rtl8192ceBoard {
			groups = append(groups, radioB92C)
		}
		h := sha256.New()
		for _, group := range groups {
			for _, row := range group {
				pair := binary.LittleEndian.AppendUint32(nil, row.reg)
				h.Write(binary.LittleEndian.AppendUint32(pair, row.value))
			}
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
			t.Errorf("variant %d got %s want %s", variant, got, want)
		}
	}
}

func Test92CFailedOpen(t *testing.T) {
	for _, failure := range []string{"checksum", "firmware-ready", "USB SIE", "short calibration write", "cancelled upload"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			d := driver{chip: rtl8192cu}
			f := fixture92C(0x04400735, false, 1, fw92cTSMC)
			switch failure {
			case "checksum":
				f.checksum = false
			case "firmware-ready":
				f.initialized = false
			case "USB SIE":
				f.reg[0xfe66] = 0
			case "short calibration write":
				f.fail = 0xe48
			case "cancelled upload":
				f.cancel = cancel
			}
			if err := d.Prepare(ctx, &f.usb, nil); err != nil {
				t.Fatal(err)
			}
			if err := d.Open(ctx); err == nil || d.cancel != nil || f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[0xe2b] != 0 {
				t.Fatalf("err=%v CR=%x MCUFWDL=%x IQK=%x", err, f.reg[0x100], f.reg[0x80], f.reg[0xe2b])
			} else if failure == "cancelled upload" && !errors.Is(err, context.Canceled) {
				t.Fatalf("unexpected error %v", err)
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func Test92CReceiveDescriptor(t *testing.T) {
	b := Board{chip: rtl8192cu}
	p := rxRecord(4, 0, true, 2)
	p[13] = 1
	p[31] = 0x42
	test := func(want int8) {
		t.Helper()
		got := slices.Collect(b.decode(append(bytes.Clone(p), p...), 1))
		if len(got) != 1 || len(got[0].MPDU) != 10 || !got[0].ShortPreamble || got[0].RSSI != want {
			t.Fatalf("frames %+v want RSSI %d", got, want)
		}
	}
	test(-4)
	b.cu.cckHigh = true
	test(-20)
	p[1] |= 0x80 // ICV error still has a valid FCS
	test(-20)
	p[1] |= 0x40
	if len(slices.Collect(b.decode(p, 1))) != 0 {
		t.Fatal("accepted failed FCS")
	}
	p[1] &^= 0x40
	for end := 0; end < len(p); end++ {
		if len(slices.Collect(b.decode(p[:end], 1))) != 0 {
			t.Fatalf("accepted truncation at %d", end)
		}
	}
}
