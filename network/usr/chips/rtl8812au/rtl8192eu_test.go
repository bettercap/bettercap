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

func fixture92E(bonded bool) *receiverFixture { return fixture92EF(rtl8192eu, bonded) }

func fixture92EF(model chip, bonded bool) *receiverFixture {
	f := monitorFixture()
	f.expected, f.blockSize, f.resetMask = nicImage92E[32:], 128, 1
	f.reg[0xfe66] = 0x21 // high and normal queues
	binary.LittleEndian.PutUint32(f.reg[0xf0:], 1<<24|1<<12)
	if bonded {
		clear(f.reg[0xf0:0xf4]) // cut A, switching regulator
		f.reg[0xee] = 0x40
	}
	copy(f.fuse[:], []byte{0x0e, 0x29, 0x81, 0x2f, 0xff, 0xef, 0x2e, 0x21, 0x37, 0x4f, 0x37, 0xff, 2, 0x6f, 0x38, 1, 2, 3, 4, 5, 0xff, 0xff})
	write := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		gate, cpu, latch := f.reg[0x80], f.reg[3], f.reg[int(reg)+3]
		if reg == 0x33 && f.reg[1]&0x80 == 0 {
			return errors.New("eFuse read without supply")
		}
		if err := write(req, reg, idx, p); err != nil {
			return err
		}
		switch {
		case reg >= f.fwBase && reg < f.fwBase+4096:
			f.reg[0x80] &^= 4 // checksum becomes visible after the word-sized gate closes
		case reg == 0x80 && len(p) == 2 && gate&1 != 0 && p[0]&1 == 0:
			if f.checksum && bytes.Equal(f.expected, f.ram[:f.offset]) {
				f.reg[0x80] |= 4
			}
		case reg == 2 && len(p) == 2 && cpu&4 == 0 && p[1]&4 != 0:
			if gate&3 == 2 && f.reg[0x1d]&1 != 0 && f.initialized {
				f.reg[0x80] |= 0xc0
			}
		case reg == 4 && len(p) == 4:
			f.reg[5] &^= 1
		case reg == 5:
			f.reg[5] &^= 2
		case reg == 0x224 && len(p) == 4:
			if f.reg[0x80]&0x40 == 0 || f.reg[0x114] != chips[model].pageBoundary {
				return errors.New("LLT before firmware or page boundary")
			}
			f.reg[0x226] &^= 1
		case (reg == 0x840 || reg == 0x844) && len(p) == 4:
			v := binary.LittleEndian.Uint32(p)
			if v>>20 != 0 && model == rtl8192eu && !bonded && f.reg[0x81a]&2 != 0 {
				return errors.New("RF serial write with clocks gated")
			}
			f.rf[(reg-0x840)/4][byte(v>>20)] = v & 0xfffff
		case (reg == 0x824 || reg == 0x82c) && len(p) == 4:
			if p[3]&0x80 != 0 && (reg == 0x82c || latch&0x80 == 0) {
				path := (reg - 0x824) / 8
				v := f.rf[path][byte(binary.LittleEndian.Uint32(p)>>23)]
				binary.LittleEndian.PutUint32(f.reg[0x8a0+4*path:], v)
				binary.LittleEndian.PutUint32(f.reg[0x8b8+4*path:], v)
			}
		case model == rtl8192eu && reg == 0xe48 && len(p) == 4 && (p[3] == 0xf9 || p[3] == 0xfa):
			path := int(p[3] - 0xf9)
			// A separate internal reference and receiver measurement per chain.
			if binary.LittleEndian.Uint32(f.reg[0xe4c:]) == 0x0046a911 {
				binary.LittleEndian.PutUint32(f.reg[0xe94+32*path:], 0x100<<16)
				binary.LittleEndian.PutUint32(f.reg[0xe9c+32*path:], 1<<16)
			} else if binary.LittleEndian.Uint32(f.reg[0xe40:]) == 0x81007c01 && binary.LittleEndian.Uint32(f.reg[0xe38:]) == 0x821608ff {
				binary.LittleEndian.PutUint32(f.reg[0xea4+32*path:], uint32(0xfc+path)<<16)
				binary.LittleEndian.PutUint32(f.reg[0xeac+32*path:], uint32(0x85+path)<<16)
			}
		}
		return nil
	}
	return f
}

func Test92EMonitor(t *testing.T) {
	ids := []usbID{{0x0bda, 0x818b}, {0x2357, 0x0108}, {0x2001, 0x3319}, {0x2357, 0x0109}, {0x2357, 0x0107}, {0x2019, 0xab33}, {0x0bda, 0x818c}}
	if len(usbIDs92E) != len(ids) {
		t.Fatalf("registered %d IDs", len(usbIDs92E))
	}
	for _, id := range ids {
		d, ok := usr.Lookup(id.vid, id.pid)
		if !ok || d.New().(*driver).chip != rtl8192eu || d.Info.ReceiveOnly || !slices.Equal(d.Info.Bands, []int{2}) {
			t.Fatalf("%04x:%04x profile %+v", id.vid, id.pid, d)
		}
	}
	fw, err := rtl8192eu.parseFirmware(nicImage92E)
	if err != nil || fw.version != 35 || fw.subversion != 7 || fmt.Sprintf("%x", sha256.Sum256(nicImage92E)) != "b15bc955fba2fc3abc093affe62c9f7284a0b84d4f13f8ce55366488dc9aad8b" {
		t.Fatalf("firmware v%d.%d: %v", fw.version, fw.subversion, err)
	}
	for _, tc := range []struct {
		name   string
		bonded bool
	}{{"8192EU", false}, {"8191EU", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture92E(tc.bonded)
			dev, _ := usr.Lookup(0x2357, 0x0109)
			d := dev.New().(*driver)
			d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
			d.openTX = nil
			t.Cleanup(func() { _ = d.Close() })
			ctx := context.Background()
			for run := range 2 {
				if err := d.Prepare(ctx, &f.usb, nil); err != nil {
					t.Fatal(err)
				}
				if d.board.eu.bonded1T != tc.bonded || d.MAC().String() != "02:01:02:03:04:05" || d.board.CrystalCap != 0x37 || f.reg[0xcf] != 0 {
					t.Fatalf("factory data %+v", d.board)
				}
				f.interruptAt = 4096 + 128
				if err := d.Open(ctx); err != nil {
					t.Fatal(err)
				}
				waitFor(t, f.reads)
				if f.attempts != 2*(run+1) || !bytes.Equal(f.expected, f.ram[:f.offset]) || f.reg[0x100]&0xc0 != 0x80 {
					t.Fatalf("firmware download attempts %d, CR %#x", f.attempts, f.reg[0x100])
				}
				if binary.LittleEndian.Uint16(f.reg[0x116:]) != 0x3cff || binary.LittleEndian.Uint32(f.reg[0x200:]) != 0x80ea0008 {
					t.Fatal("queue geometry")
				}
				if f.rf[0][0xb9] != 0x80001 || f.rf[1][0x81] != 0x3f000 {
					t.Fatalf("RF program A:b9=%x B:81=%x", f.rf[0][0xb9], f.rf[1][0x81])
				}
				if !tc.bonded && (f.reg[0x825]&2 != f.reg[0x82d]&2 || (f.reg[0x825]&2 != 0) != (f.reg[0xa80]&0x80 != 0)) {
					t.Fatal("CCK gain report types differ")
				}
				for path := range 2 {
					got := binary.LittleEndian.Uint16(f.reg[0xc14+8*path:])
					want := uint16((0xfc + path) | ((0x85+path)&63)<<10)
					if got != want {
						t.Fatalf("chain %d I/Q %#x, want %#x", path, got, want)
					}
				}
				if f.reg[0xca3]>>4 != 2 || f.reg[0xc79]>>4 != 2 {
					t.Fatal("missing upper I/Q bits")
				}
				if len(d.Channels()) != 14 || d.SetChannel(36, false) == nil {
					t.Fatal("unexpected channel list")
				}
				f.fail = 0x844
				if err := d.SetChannel(6, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0x80 != 0 {
					t.Fatalf("partial tune: %v", err)
				}
				for ch := 1; ch <= 14; ch++ {
					if err := d.SetChannel(ch, true); err != nil {
						t.Fatal(err)
					}
					for path := range 2 {
						if got := f.rf[path][0x18] & 0xfff; got != 0xc00|uint32(ch) {
							t.Fatalf("chain %d ch %d: %#x", path, ch, got)
						}
					}
				}
				f.packets <- rxRecord(1, 0, false, 4) // outstanding read from before the hop
				waitFor(t, f.reads)
				f.packets <- slices.Concat(rxRecord(2, 0, true, 4), rxRecord(3, 1<<14, false, 4), rxRecord(4, 1<<15, false, 4), rxRecord(5, 0, false, 0))
				cck := int8(-102)
				if d.board.eu.cckHigh {
					cck = -94
				}
				for i, signal := range []int8{-50, cck} {
					frame := waitFor(t, d.Frames())
					if frame.Freq != 2484 || frame.RSSI != signal || !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{byte(4 + i)}, 10)) {
						t.Fatalf("captured %+v", frame)
					}
				}
				waitFor(t, f.reads)
				if run == 1 {
					f.packets <- nil
					<-d.Disconnected()
				}
				if err := d.Close(); err != nil {
					t.Fatal(err)
				}
				if f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[0x1f] != 0 || f.reg[5]&8 == 0 {
					t.Fatal("receiver still powered")
				}
			}
		})
	}
}

func Test92EFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*receiverFixture)
	}{
		{"prototype", func(f *receiverFixture) { f.reg[0xf2] |= 0x80 }},
		{"signature", func(f *receiverFixture) { f.fuse[1] = 0 }},
		{"reserved section", func(f *receiverFixture) { copy(f.fuse[:], []byte{0x0f, 0x8e, 0, 0}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture92E(false)
			tc.change(f)
			d := driver{chip: rtl8192eu}
			if d.Prepare(context.Background(), &f.usb, nil) == nil || d.usb != nil || f.reg[0xcf] != 0 {
				t.Fatal("admitted invalid board")
			}
		})
	}
	for _, mode := range []string{"no queues", "checksum", "cancel", "I/Q", "bulk IN"} {
		t.Run(mode, func(t *testing.T) {
			f := fixture92E(false)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			d := driver{chip: rtl8192eu, openRX: bulkReceiver}
			if err := d.Prepare(ctx, &f.usb, nil); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "no queues":
				f.reg[0xfe66] = 0
			case "checksum":
				f.checksum = false
			case "cancel":
				f.cancel = cancel
			case "I/Q":
				write := f.usb.ControlOut
				f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
					if reg == 0xe48 && len(p) == 4 && p[3] == 0xf9 {
						f.fail = reg
					}
					return write(req, reg, idx, p)
				}
			}
			err := d.Open(ctx)
			if err == nil || d.cancel != nil || f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[5]&8 == 0 {
				t.Fatalf("failed Open did not suspend: %v", err)
			}
			if mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if mode == "I/Q" && (!errors.Is(err, io.ErrShortWrite) || binary.LittleEndian.Uint32(f.reg[0x870:]) != 0x07000760 || f.reg[0xe2b] != 0) {
				t.Fatalf("calibration cleanup: %v", err)
			}
		})
	}
}

func Test92EEndpointFallback(t *testing.T) {
	f := fixture92E(false)
	f.reg[0xfe66] = 0
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{
		0x81: {TransferType: gousb.TransferTypeBulk}, 0x83: {TransferType: gousb.TransferTypeInterrupt}, 2: {TransferType: gousb.TransferTypeBulk}, 3: {TransferType: gousb.TransferTypeBulk}, 5: {TransferType: gousb.TransferTypeBulk},
	}}}
	r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8192eu}
	r.setupQueues92E()
	if r.err != nil || binary.LittleEndian.Uint32(f.reg[0x200:]) != 0x80de0c08 || binary.LittleEndian.Uint16(f.reg[0x10c:]) != 0xf5b0 {
		t.Fatalf("endpoint fallback %x %x, %v", f.reg[0x200:0x204], f.reg[0x10c:0x10e], r.err)
	}
}

func Test92EPrograms(t *testing.T) {
	var agc []tableRow
	for _, v := range agc92E {
		agc = append(agc, tableRow{0xc78, v})
	}
	agc = append(agc, tableRow{0xc50, 0x40022}, tableRow{0xc50, 0x40020})
	// Independent digests of wifit3's default board tables, including RF delays.
	for _, tc := range []struct {
		name   string
		rows   []tableRow
		digest string
	}{
		{"MAC", mac92E[:], "fda0adbe2140ac262a751eb3efffc3bb2169eda18739b616cdd7980106b20769"},
		{"baseband", bb92E[:], "ccb6f9deb5923b55c59a104bd9dbd7a7d7ace443e33984b7f394316e990e2a1e"},
		{"AGC", agc, "6abe23ed60b2d8edc3c285c34a8a6baf66e604211fd9fa96d1553c210fdd248b"},
		{"RF A", rfA92E[:], "5fcbf815d21d30f05deb9f3698d02988232843e752f2f0eb659cafe6027f6013"},
		{"RF B", rfB92E[:], "1179cb808264436fb2f8b67d33bd89ae02c47e8f07a1f177bd32c0676e78fbc9"},
	} {
		h := sha256.New()
		for _, row := range tc.rows {
			b := binary.LittleEndian.AppendUint32(nil, row.reg)
			h.Write(binary.LittleEndian.AppendUint32(b, row.value))
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != tc.digest {
			t.Errorf("%s digest %s", tc.name, got)
		}
	}
}
