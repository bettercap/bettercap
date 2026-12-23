package rtl8187

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// The EEPROM drives its output on each rising clock edge, starting after the
// read opcode and address. Exercise Prepare through those actual USB requests.
type serialROM struct {
	words                  [256]uint16
	width, clocks, command int
	old, output            byte
}

func (s *serialROM) clock(v byte) {
	if v&8 == 0 {
		s.clocks, s.command, s.output = 0, 0, 0
	} else if v&4 != 0 && s.old&4 == 0 {
		bit := int(v >> 1 & 1)
		switch {
		case s.clocks == 0 && bit == 0: // idle clock
		case s.clocks < 3+s.width:
			s.command = s.command<<1 | bit
			s.clocks++
		case s.clocks < 3+s.width+16:
			if s.command>>s.width == 6 {
				addr := s.command & ((1 << s.width) - 1)
				s.output = byte(s.words[addr] >> (15 - (s.clocks - 3 - s.width)) & 1)
			}
			s.clocks++
		}
	}
	s.old = v
}

type fakeChip struct {
	usb               usr.USB
	reg               [4][256]byte
	extended          [256]byte
	rom               serialROM
	asic              byte
	rfSamples         []uint16
	sampleBits        int
	rf                [16]uint16
	gainRows, agcRows int
	pins              []uint16
	phy               [2][128]byte
	resetCount        int
	failSynth         bool
	txData, txMgmt    [][]byte
}

type txSink8187 struct {
	f      *fakeChip
	isMgmt bool
}

func (w txSink8187) Write(p []byte) (int, error) {
	if w.isMgmt {
		w.f.txMgmt = append(w.f.txMgmt, bytes.Clone(p))
	} else {
		w.f.txData = append(w.f.txData, bytes.Clone(p))
	}
	return len(p), nil
}

func newFake(width int, asic byte) *fakeChip {
	f := &fakeChip{asic: asic}
	f.rom.width = width
	f.rom.words[7], f.rom.words[8], f.rom.words[9] = 0xaa02, 0xccbb, 0xeedd
	f.rom.words[0x3b] = 0x0100
	if width == 8 {
		f.reg[0][0x44] = 0x40
	}
	f.reg[0][0x92] = 6
	f.usb.ControlIn = f.read
	f.usb.ControlOut = f.write
	return f
}

func (f *fakeChip) window(req byte, addr, page uint16, n int) ([]byte, error) {
	off := int(byte(addr))
	if req != 5 || page > 3 || off+n > 256 {
		return nil, fmt.Errorf("bad USB control request %x:%x:%x/%d", req, addr, page, n)
	}
	switch {
	case addr>>8 == 0xff:
		return f.reg[page][off : off+n], nil
	case addr>>8 == 0xfe && page == 0:
		return f.extended[off : off+n], nil
	default:
		return nil, fmt.Errorf("bad register address %#04x page %d", addr, page)
	}
}

func (f *fakeChip) read(req byte, addr, page uint16, p []byte) error {
	window, err := f.window(req, addr, page, len(p))
	if err != nil {
		return err
	}
	copy(p, window)
	switch {
	case page == 0 && addr == 0xfffe && f.reg[0][0x5e]&1 != 0:
		p[0] = f.asic
	case page == 0 && addr == 0xff50:
		p[0] = p[0]&^1 | f.rom.output
	case page == 0 && addr == 0xff86:
		if f.sampleBits/12 >= len(f.rfSamples) {
			return errors.New("unexpected RF pin read")
		}
		v := f.rfSamples[f.sampleBits/12] >> (11 - f.sampleBits%12) & 1
		binary.LittleEndian.PutUint16(p, v<<1)
		f.sampleBits++
	}
	return nil
}

func (f *fakeChip) write(req byte, addr, page uint16, p []byte) error {
	if page == 0x8225 {
		if req != 5 || addr > 15 || len(p) != 2 {
			return errors.New("invalid 8051 RF transfer")
		}
		if f.failSynth && addr == 7 {
			return io.ErrShortWrite
		}
		f.rf[addr] = binary.LittleEndian.Uint16(p)
		if addr == 1 && f.rf[addr] >= 1 && f.rf[addr] <= 95 {
			f.gainRows++
		}
		return nil
	}
	window, err := f.window(req, addr, page, len(p))
	if err != nil {
		return err
	}
	copy(window, p)
	if page != 0 {
		return nil
	}
	switch addr {
	case 0xff50:
		f.rom.clock(p[0])
		if p[0] == 0x40 {
			window[0] = 0 // EEPROM autoload complete
		}
	case 0xff37:
		if p[0]&0x10 != 0 {
			f.resetCount++
			window[0] &^= 0x10
		}
	case 0xff80:
		if len(p) == 2 {
			f.pins = append(f.pins, binary.LittleEndian.Uint16(p))
		}
	case 0xff7c:
		bank, data, reg := f.reg[0][0x7f], f.reg[0][0x7d], p[0]&127
		if bank > 1 || p[0]&0x80 == 0 || f.reg[0][0x7e] != 0 {
			return errors.New("invalid PHY command")
		}
		f.phy[bank][reg] = data
		if bank == 0 && (reg == 0xa || reg == 0xe) && data >= 128 {
			f.agcRows++
		}
	}
	return nil
}

func captureRecord(b bool, marker byte) []byte {
	trailer := 16
	if b {
		trailer = 20
	}
	// 24-byte management header, FCS, three bytes of USB padding.
	p := make([]byte, 31+trailer)
	p[0], p[1], p[23] = 0x80, 0, marker
	d := p[31:]
	binary.LittleEndian.PutUint32(d, 28|11<<20|1<<25)
	d[6], d[14] = 64, 120
	return p
}

func next[T any](t *testing.T, c <-chan T) T {
	t.Helper()
	select {
	case v, ok := <-c:
		if !ok {
			t.Fatal("channel closed early")
		}
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("timed out")
		var zero T
		return zero
	}
}

func TestMonitor(t *testing.T) {
	for _, tc := range []struct {
		name            string
		pid             uint16
		width, endpoint int
		hwver           uint32
		samples         []uint16
		model           string
	}{
		{"original RF", 0x8187, 6, 1, 0, []uint16{0, 0, 0x80}, "RTL8187L"},
		{"z2 RF", 0x8187, 8, 1, 5 << 25, []uint16{0x588, 0x700, 0x80}, "RTL8187L"},
		{"B behind L USB ID", 0x8187, 6, 3, 6 << 25, nil, "RTL8187B rev B"},
		{"native B", 0x8198, 8, 3, 0, nil, "RTL8187B rev E"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFake(tc.width, 1)
			f.rfSamples = tc.samples
			binary.LittleEndian.PutUint32(f.reg[0][0x40:], tc.hwver)
			f.reg[0][0xe1] = 2
			f.reg[0][0x5e] = 0x20
			profile, ok := usr.Lookup(0x0bda, tc.pid)
			if !ok || profile.Info.ReceiveOnly || profile.Info.NeedsFirmware {
				t.Fatalf("bad registry profile %+v", profile)
			}
			d := profile.New().(*driver)
			ready := make(chan struct{})
			urbs := make(chan []byte, 1)
			d.openRX = func(_ *usr.USB, number int) (readBulk, error) {
				if tc.endpoint != number {
					t.Fatalf("bulk in %d, want %d", number, tc.endpoint)
				}
				return func(ctx context.Context, p []byte) (int, error) {
					select {
					case <-ctx.Done():
						return 0, ctx.Err()
					case ready <- struct{}{}:
					}
					select {
					case <-ctx.Done():
						return 0, ctx.Err()
					case record := <-urbs:
						if record == nil {
							return 0, io.EOF
						}
						return copy(p, record), nil
					}
				}, nil
			}
			d.openTX = func(_ *usr.USB, b bool) (bulkWrite, bulkWrite, error) {
				data := txSink8187{f, false}
				if b {
					return txSink8187{f, true}, data, nil
				}
				return data, data, nil
			}
			t.Cleanup(func() { d.Close() })
			ctx := context.Background()
			if err := d.Prepare(ctx, &f.usb, nil); err != nil {
				t.Fatal(err)
			}
			if d.MAC().String() != "02:aa:bb:cc:dd:ee" || d.ProductName() != tc.model || f.reg[0][0x5e] != 0x20 || f.reg[0][0x50] != 0 {
				t.Fatalf("probe: %s %s PSR=%x mode=%x", d.MAC(), d.ProductName(), f.reg[0][0x5e], f.reg[0][0x50])
			}
			if tc.pid == 0x8198 {
				f.reg[0][0x92] = 2
				if err := d.Open(ctx); err == nil || f.resetCount != 0 {
					t.Fatal("opened with hardware switch off")
				}
				f.reg[0][0x92] = 4
			}
			if err := d.Open(ctx); err != nil {
				t.Fatal(err)
			}
			b := tc.endpoint == 3
			if f.rf[7] != 0x085c || f.gainRows != 95 || f.agcRows < 128 || f.reg[0][0x37] != URTW_CMD_RX_ENABLE|URTW_CMD_TX_ENABLE || f.reg[0][0x9f] != 3 {
				t.Fatalf("RF7=%x gain=%d AGC=%d CMD=%x antenna=%x", f.rf[7], f.gainRows, f.agcRows, f.reg[0][0x37], f.reg[0][0x9f])
			}
			tconf := binary.LittleEndian.Uint32(f.reg[0][URTW_TX_CONF:])
			if !b {
				if tconf&txConfCWMIN == 0 || tconf&txConfDISCW == 0 || tconf&txConfNoICV == 0 || tconf&txConfMXDMA != txConfMXDMA2048 {
					t.Fatalf("RTL8187L TX_CONF %#08x", tconf)
				}
			} else if tconf&txConfHWSeqNum == 0 || tconf&txConfDisReqQSize == 0 || binary.LittleEndian.Uint16(f.reg[0][URTW_MSR:])&txConfLinkEnEDCA == 0 {
				t.Fatalf("RTL8187B TX_CONF %#08x", tconf)
			}
			if b {
				if f.rf[3] != 0x80 || f.phy[0][0x22] != 0x2c || f.extended[0x42] != 1 || binary.LittleEndian.Uint16(f.reg[3][0x72:]) != 0x59fa || f.phy[1][0x41] != 0x88 {
					t.Fatal("RTL8187B receiver initialization missing")
				}
			} else if f.phy[0][0x26] != 0x90 || f.phy[1][0x10] != 0x9b || f.sampleBits != 36 {
				t.Fatal("RTL8187L RF probe, lock or antenna initialization missing")
			}
			if tc.name == "z2 RF" && (f.rf[3] != 0x80 || f.phy[0][0x21] != 0x37 || f.phy[0][0x0b] != 0x43) {
				t.Fatal("RTL8225z2 gain configuration missing")
			}
			var txMgmt, txData []byte
			if b {
				txMgmt = []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0, 0}
				txData = []byte{0x08, 0x01, 0, 0, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
			} else {
				txMgmt = []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0, 0}
			}
			if err := d.InjectFrame(txMgmt); err != nil {
				t.Fatal(err)
			}
			if b {
				if err := d.InjectFrame(txData); err != nil {
					t.Fatal(err)
				}
				if len(f.txMgmt) != 1 || len(f.txData) != 1 || len(f.txMgmt[0]) != 32+len(txMgmt) || f.txMgmt[0][21] != urtwTXMaxRetry {
					t.Fatalf("RTL8187B TX routing/data: mgmt=%d data=%d", len(f.txMgmt), len(f.txData))
				}
				if got := binary.LittleEndian.Uint32(f.txMgmt[0]); got&0xfff != uint32(len(txMgmt)) || got&txFlagNoEnc == 0 || (got>>24)&0xf != urtwTXRateCCK11 {
					t.Fatalf("RTL8187B TX flag %#08x", got)
				}
				if binary.LittleEndian.Uint16(f.txMgmt[0][14:16]) == 0 {
					t.Fatal("RTL8187B TX duration not set")
				}
			} else if len(f.txData) != 1 || len(f.txData[0]) != 12+len(txMgmt) || binary.LittleEndian.Uint32(f.txData[0][8:12]) != 3|7<<4|urtwTXMaxRetry<<8 {
				t.Fatalf("RTL8187L TX descriptor %x", f.txData)
			}
			if err := d.InjectFrame(nil); err == nil {
				t.Fatal("accepted empty TX frame")
			}
			next(t, ready)
			urbs <- captureRecord(b, 1)
			frame := next(t, d.Frames())
			wantRSSI := int8(-31)
			if b {
				wantRSSI = -46
			}
			if len(frame.MPDU) != 24 || frame.MPDU[23] != 1 || frame.Freq != 2412 || frame.Rate != 108 || frame.RSSI != wantRSSI || !frame.ShortPreamble {
				t.Fatalf("invalid capture: %+v", frame)
			}
			next(t, ready) // A USB read is in flight on channel one.
			if err := d.SetChannel(15, true); err == nil || f.rf[7] != 0x085c {
				t.Fatal("invalid hop changed hardware")
			}
			f.failSynth = true
			if err := d.SetChannel(14, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0][0x37] != 0 {
				t.Fatalf("failed tune: %v", err)
			}
			f.failSynth = false
			if err := d.SetChannel(14, true); err != nil {
				t.Fatal(err)
			}
			if f.rf[7] != 0xf72 || binary.LittleEndian.Uint16(f.reg[0][0x3c:]) != 0xffff || f.reg[0][0x37] != URTW_CMD_RX_ENABLE|URTW_CMD_TX_ENABLE {
				t.Fatal("retry failed to restore capture")
			}
			urbs <- captureRecord(b, 2)
			next(t, ready)
			urbs <- captureRecord(b, 3)
			frame = next(t, d.Frames())
			if frame.Freq != 2484 || frame.MPDU[23] != 3 {
				t.Fatalf("stale frame after retune: %+v", frame)
			}
			next(t, ready)
			urbs <- nil
			select {
			case <-d.Disconnected():
			case <-time.After(time.Second):
				t.Fatal("missed disconnect")
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			if f.rf[4] != 0x1f || f.reg[0][0x37] != 0 || f.reg[0][0x50] != 0 || f.reg[0][0x5a]&128 == 0 || f.reg[0][0x59]&0x40 != 0 {
				t.Fatal("shutdown left receiver powered or configuration unlocked")
			}
			if tc.pid == 0x8198 {
				if err := d.Prepare(ctx, &f.usb, nil); err != nil {
					t.Fatal(err)
				}
				if err := d.Open(ctx); err != nil {
					t.Fatal(err)
				}
				next(t, ready)
				urbs <- captureRecord(true, 4)
				if frame := next(t, d.Frames()); frame.Freq != 2412 || frame.MPDU[23] != 4 || f.resetCount != 2 {
					t.Fatalf("warm reopen: %+v", frame)
				}
			}
		})
	}
}

func TestBitBangSynth(t *testing.T) {
	f := newFake(6, 0)
	r := registers{ctx: context.Background(), usb: &f.usb}
	r.rfWrite(0, 7, 0xf72)
	if r.err != nil || len(f.pins) != 52 {
		t.Fatalf("RF serial pins %v: %v", f.pins, r.err)
	}
	var word uint16
	for i := range 16 {
		// Every bit spans three USB writes. The middle write clocks the data.
		v := f.pins[2+3*i+1]
		if v&2 == 0 {
			t.Fatalf("bit %d clock low", i)
		}
		word = word<<1 | v&1
	}
	if word != 0xf727 || !slices.Equal(f.pins[:2], []uint16{4, 0}) || !slices.Equal(f.pins[50:], []uint16{4, 4}) {
		t.Fatalf("RF serial word %04x", word)
	}
}

func TestInvalidROM(t *testing.T) {
	f := newFake(6, 1)
	f.rom.words[7] = 0xffff
	d := driver{}
	if err := d.Prepare(context.Background(), &f.usb, nil); err == nil || d.usb != nil || f.reg[0][0x50] != 0 {
		t.Fatalf("invalid board: %v", err)
	}
}

func TestReceiveTrailer(t *testing.T) {
	for _, b := range []bool{false, true} {
		for _, flag := range []uint32{0, 13, 32, 28 | 1<<13, 28 | 1<<15, 28 | 1<<27} {
			p := captureRecord(b, 1)
			binary.LittleEndian.PutUint32(p[31:], flag)
			if _, ok := decode(p, b, 1); ok {
				t.Errorf("accepted B=%v flags=%#x", b, flag)
			}
		}
		if _, ok := decode([]byte{0, 0}, b, 1); ok {
			t.Fatal("accepted short trailer")
		}
		p := captureRecord(b, 3)
		frame, ok := decode(p, b, 1)
		if !ok {
			t.Fatal("valid record rejected")
		}
		want := bytes.Clone(p[:24])
		clear(p)
		if !bytes.Equal(frame.MPDU, want) {
			t.Fatal("frame retained USB buffer")
		}
	}
}
