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
	"github.com/google/gousb"
)

func fixture92F(rfe byte) *receiverFixture {
	f := fixture92EF(rtl8192fu, false)
	f.expected, f.blockSize, f.fwBase = nicImage92F[32:], 254, 0x4000
	f.reg[0x35] = 3 // multifunction chip starts on the Bluetooth bank
	copy(f.fuse[:], []byte{0x0e, 0x29, 0x81, 0xef, 0x2e, 0xff, 0x25, 0x2f, 0x3d, rfe, 0xff, 0x0f, 0x47, 0, 2, 0x2f, 0x48, 1, 2, 3, 4, 5, 0xff, 0xff})
	f.fuse[0x1ec], f.fuse[0x1ee], f.fuse[0x1ea] = 0x21, 0x43, 0xff
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{
		0x81: {TransferType: gousb.TransferTypeBulk, MaxPacketSize: 512},
		2:    {TransferType: gousb.TransferTypeBulk}, 4: {TransferType: gousb.TransferTypeBulk}, 6: {TransferType: gousb.TransferTypeBulk},
	}}}
	write := f.usb.ControlOut
	word := func(offset int) uint32 { return binary.LittleEndian.Uint32(f.reg[offset:]) }
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x33 && f.reg[0x35]&3 != 0 {
			return errors.New("read wrong eFuse bank")
		}
		if err := write(req, reg, idx, p); err != nil {
			return err
		}
		switch reg {
		case 0x840:
			f.rf[0][0x18] &^= 1 << 15 // LC completes on hardware
		case 0xe48:
			if word(0xe48) != 0xf8005800 {
				break
			}
			for path := range 2 {
				offset := 32 * path
				var report int
				switch {
				case word(0xe30+offset) == 0x18008c1c && word(0xe38+offset) == 0x82160027:
					report = 0xe98
					binary.LittleEndian.PutUint32(f.reg[0xe94+offset:], 0x104<<16)
					binary.LittleEndian.PutUint32(f.reg[0xe9c+offset:], 0x12<<16)
				case word(0xe34+offset) == 0x18008c1c && word(0xe40) == 0x81047c12 && word(0xe38+offset) == 0x82170000:
					report = 0xea8
					binary.LittleEndian.PutUint32(f.reg[0xea4+offset:], uint32(0x102+path)<<16)
					binary.LittleEndian.PutUint32(f.reg[0xeac+offset:], uint32(0x82+path)<<16)
				default:
					continue
				}
				binary.LittleEndian.PutUint32(f.reg[report+offset:], 1)
			}
		}
		return nil
	}
	return f
}

func Test92FMonitor(t *testing.T) {
	fw, err := rtl8192fu.parseFirmware(nicImage92F)
	if err != nil || fw.version != 7 || fw.subversion != 3 || fmt.Sprintf("%x", sha256.Sum256(nicImage92F)) != "3001f8b50176ede76d0cde20c7c7ff84ebe12331049e65e1a1a768b1d45b74de" {
		t.Fatalf("firmware v%d.%d: %v", fw.version, fw.subversion, err)
	}
	ids := []usbID{{0xbda, 0xf192}, {0xb05, 0x18f1}, {0x7392, 0xb722}, {0xbda, 0x318b}, {0x2357, 0x0135}, {0x2001, 0x3328}}
	if len(usbIDs92F) != len(ids) {
		t.Fatalf("%d IDs", len(usbIDs92F))
	}
	for _, id := range ids {
		d, ok := usr.Lookup(id.vid, id.pid)
		if !ok || !slices.Equal(d.Info.Bands, []int{2}) || d.Info.ReceiveOnly || d.New().(*driver).chip != rtl8192fu {
			t.Fatalf("bad profile %04x:%04x", id.vid, id.pid)
		}
	}
	ctx := context.Background()
	dev, _ := usr.Lookup(0x2001, 0x3328)
	for _, rfe := range []byte{5, 7} {
		t.Run(fmt.Sprintf("RFE%d", rfe), func(t *testing.T) {
			d := dev.New().(*driver)
			f := fixture92F(rfe)
			d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
			d.openTX = nil
			t.Cleanup(func() { _ = d.Close() })
			for run := range 2 {
				if err := d.Prepare(ctx, &f.usb, nil); err != nil {
					t.Fatal(err)
				}
				if d.board.RFE != rfe || d.board.CrystalCap != 0x25 || d.MAC().String() != "02:01:02:03:04:05" || f.reg[0xcf] != 0 {
					t.Fatalf("invalid factory data %+v", d.board)
				}
				f.interruptAt = 4096 + 254
				if err := d.Open(ctx); err != nil {
					t.Fatal(err)
				}
				waitFor(t, f.reads)
				if f.attempts != 2*(run+1) || !bytes.Equal(f.expected, f.ram[:f.offset]) || f.reg[0x1cc] != 0x0f {
					t.Fatal("firmware download")
				}
				if f.reg[0x100]&0xc0 != 0x80 || binary.LittleEndian.Uint16(f.reg[0x116:]) != 0x3f3f || f.reg[0x104] != 0x22 || binary.LittleEndian.Uint32(f.reg[0x10c:]) != 0x1b2530 {
					t.Fatalf("DMA layout CR=%x PBP=%x map=%x", f.reg[0x100], f.reg[0x104], f.reg[0x10c:0x110])
				}
				if rfe == 7 && binary.LittleEndian.Uint32(f.reg[0x920:]) != 0x03000003 {
					t.Fatal("external front end")
				}
				if f.rf[0][0xb9] != 0xc0008 || f.rf[1][0x8f] != 0x282d8 {
					t.Fatalf("incomplete RF tables (%x %x)", f.rf[0][0xb9], f.rf[1][0x8f])
				}
				if f.reg[0xca3]>>4 != 2 || (f.reg[0xca8]>>4)&15 != 2 {
					t.Fatal("missing RX imbalance extension")
				}
				for path := range 2 {
					if got := binary.LittleEndian.Uint16(f.reg[0xc14+8*path:]); got != uint16((0x102+path)|(2+path)<<10) {
						t.Fatalf("chain %d I/Q %#x", path, got)
					}
				}
				if len(d.Channels()) != 14 || d.SetChannel(36, true) == nil {
					t.Fatal("invalid channel list")
				}
				f.fail = 0x844
				if err := d.SetChannel(6, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0x80 != 0 {
					t.Fatalf("partial tune %v", err)
				}
				for ch := 1; ch <= 14; ch++ {
					if err := d.SetChannel(ch, true); err != nil {
						t.Fatal(err)
					}
					for path := range 2 {
						want := uint32(1 + path)
						if ch > 3 {
							want = uint32(3 + path)
						}
						if f.rf[path][0x18]&0xcff != uint32(ch)|0xc00 || f.rf[path][0x33]&63 != want {
							t.Fatalf("ch%d rf%d mode=%x trim=%x", ch, path, f.rf[path][0x18], f.rf[path][0x33])
						}
					}
				}
				f.packets <- []byte{}
				waitFor(t, f.reads)
				mpdu := rxRecord(7, 1<<15, false, 4)
				mpdu[24], mpdu[25], mpdu[26] = 2, 32, 61
				f.packets <- slices.Concat(rxRecord(3, 0, true, 4), rxRecord(4, 1<<14, false, 4), mpdu)
				frame := waitFor(t, d.Frames())
				if frame.Freq != 2484 || frame.RSSI != -49 || !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{7}, 10)) {
					t.Fatalf("RX %+v", frame)
				}
				waitFor(t, f.reads)
				if run == 1 {
					f.packets <- nil
					<-d.Disconnected()
				}
				if err := d.Close(); err != nil {
					t.Fatal(err)
				}
				if f.reg[0x80] != 0 || f.reg[0x100] != 0 || f.reg[0x20]&1 != 0 || f.reg[5]&8 == 0 {
					t.Fatal("incomplete power down")
				}
			}
		})
	}
}

func Test92FFailures(t *testing.T) {
	for _, which := range []string{"no bulk IN", "checksum", "MCU ready", "cancel", "I/Q"} {
		t.Run(which, func(t *testing.T) {
			f := fixture92F(5)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			d := driver{chip: rtl8192fu, openRX: bulkReceiver}
			if err := d.Prepare(ctx, &f.usb, nil); err != nil {
				t.Fatal(err)
			}
			switch which {
			case "no bulk IN":
				delete(f.usb.Intf.Setting.Endpoints, 0x81)
			case "checksum":
				f.checksum = false
			case "MCU ready":
				f.initialized = false
			case "cancel":
				f.cancel = cancel
			case "I/Q":
				write := f.usb.ControlOut
				f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
					if reg == 0xe48 && len(p) == 4 && binary.LittleEndian.Uint32(p) == 0xfa005800 {
						f.fail = reg
					}
					return write(req, reg, idx, p)
				}
			}
			err := d.Open(ctx)
			if err == nil || d.cancel != nil || f.reg[0x80] != 0 || f.reg[0x100] != 0 || f.reg[5]&8 == 0 {
				t.Fatalf("failed startup left receiver enabled: %v", err)
			}
			if which == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if which == "I/Q" && (!errors.Is(err, io.ErrShortWrite) || f.reg[0xe2b] != 0) {
				t.Fatalf("calibration unwind %v", err)
			}
		})
	}
}

func Test92FSignal(t *testing.T) {
	b := Board{chip: rtl8192fu}
	phy := make([]byte, 16)
	for _, tc := range []struct {
		lna  byte
		want int8
	}{{0, 10}, {3, -14}, {5, -32}, {7, -48}, {8, 0}} {
		phy[13], phy[14] = (tc.lna&7)<<5|2, (tc.lna>>3)<<7
		if got := b.signal92F(phy); got != tc.want {
			t.Fatalf("CCK LNA %d got %d", tc.lna, got)
		}
	}
	if b.signal92F(phy[:8]) != 0 {
		t.Fatal("short legacy PHY")
	}
	b.fu.newAGC = true
	phy[1] = 127
	if got := b.signal92F(phy); got != 17 {
		t.Fatalf("new CCK %d", got)
	}
	for _, page := range []byte{1, 2, 3} {
		phy[0], phy[1], phy[2] = page, 57, 43
		want := int8(-53)
		if page == 3 {
			want = 0
		}
		if got := b.signal92F(phy); got != want {
			t.Fatalf("PHY page %d got %d", page, got)
		}
	}
}

func Test92FQueueMaps(t *testing.T) {
	for _, tc := range []struct {
		count           int
		priority, pages uint32
	}{{1, 0x1b6db0, 0x80ee0008}, {2, 0x1b49b0, 0x80e60008}, {3, 0x1b2530, 0x80de0808}, {4, 0x1b2530, 0x80de0808}} {
		f := fixture92F(5)
		eps := f.usb.Intf.Setting.Endpoints
		if tc.count > 3 {
			eps[7] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
		}
		if tc.count < 3 {
			delete(eps, 6)
		}
		if tc.count < 2 {
			delete(eps, 4)
		}
		r := registerIO{chip: rtl8192fu, usb: &f.usb, ctx: context.Background()}
		r.setupQueues92F()
		if r.err != nil || binary.LittleEndian.Uint32(f.reg[0x10c:]) != tc.priority || binary.LittleEndian.Uint32(f.reg[0x200:]) != tc.pages {
			t.Fatalf("queue profile %+v: %v", tc, r.err)
		}
	}
}

func Test92FPrograms(t *testing.T) {
	agc := make([]tableRow, 0, len(agc92F)+2)
	for _, v := range agc92F {
		agc = append(agc, tableRow{0xc78, v})
	}
	agc = append(agc, tableRow{0xc50, 0xe48024}, tableRow{0xc50, 0xe48020})
	for _, program := range []struct {
		name   string
		rows   []tableRow
		digest string
	}{
		{"MAC", mac92F[:], "27034286965f37ef36deec72592ab87c38b533eaf6a6409ba35581f7bcf590c8"},
		{"baseband", bb92F[:], "65aa8ca333332fb72bf9af8eac67f21153d5c29551827cbdc0c46dd2ecfc7dc1"},
		{"AGC", agc, "5fab628b2cc821fa7bfdfb31b7f4458a745f46fb0b72e2ca9f2c678cab1e8db5"},
		{"radio A", rfA92F[:], "54a9ec0d5d1bd3ccb9166d04d15059fa9f6f940ed3d65e71fd1ff65e62299fba"},
		{"radio B", rfB92F[:], "254093b20c00980ce49f9cce0c894cc299b54e31ea8f90417a8b523f5b2e0737"},
	} {
		h := sha256.New()
		for _, r := range program.rows {
			buf := binary.LittleEndian.AppendUint32(nil, r.reg)
			h.Write(binary.LittleEndian.AppendUint32(buf, r.value))
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != program.digest {
			t.Errorf("%s digest %s", program.name, got)
		}
	}
}
