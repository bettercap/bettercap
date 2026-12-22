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
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestBoardPrograms(t *testing.T) {
	// SHA-256 of little-endian (address, value) pairs in MAC, BB, AGC,
	// radio A, radio B order from the pinned wifit3 apply_table.
	both := Amplifiers{ExternalPA: true, ExternalLNA: true}
	subtypes := Amplifiers{true, true, 1, 5}
	for _, tc := range []struct {
		b    Board
		want string
	}{
		{Board{}, "d85046b05d4b7a19c1303740be8d0201ffb04a48591f1f0e83962dc61023b6bd"},
		{Board{SysConfig: 1 << 12, Amplifier2G: both, Amplifier5G: both}, "6197c1f334f48034131c0a8e203b694e68fba9a69ef1096933af60ebe821e076"},
		{Board{SysConfig: 3 << 12, Amplifier2G: subtypes, Amplifier5G: subtypes}, "1b2a8d4b5fb43428ccf93b436957a9fa71d7f5c7322c49d517d312078e9f9bd8"},
		{Board{SysConfig: 1 << 12, Amplifier2G: Amplifiers{ExternalLNA: true}, Amplifier5G: Amplifiers{ExternalLNA: true, LNAType: 5}}, "2f5bb39d6bf3ab4681ca29fe605de0af762704b04338258301f965ab1b5d2c3c"},
	} {
		h := sha256.New()
		for _, table := range [][]tableRow{macTable, bbTable, agcTable, rfTableA, rfTableB} {
			tc.b.selector().apply(table, func(a uint16, v uint32) {
				pair := binary.LittleEndian.AppendUint32(nil, uint32(a))
				h.Write(binary.LittleEndian.AppendUint32(pair, v))
			})
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != tc.want {
			t.Errorf("board %+v: got %s, want %s", tc.b, got, tc.want)
		}
	}
}

type receiverFixture struct {
	*fake8812
	rf      [2][256]uint32
	reads   chan struct{}
	packets chan []byte
	fail    uint16
	writes  int
}

func monitorFixture() *receiverFixture {
	f := &receiverFixture{fake8812: new8812(), reads: make(chan struct{}, 1), packets: make(chan []byte)}
	f.checksum, f.initialized = true, true
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		f.writes++
		if reg == f.fail && f.fail != 0 {
			f.fail = 0
			return io.ErrShortWrite
		}
		switch reg {
		case 0x100:
			if p[0]&0x40 != 0 {
				return errors.New("MAC transmitter enabled")
			}
			if p[0]&0x80 != 0 {
				if f.reg[0x80]&0x40 == 0 || binary.LittleEndian.Uint32(f.reg[0x608:]) != 0x9000382f {
					return errors.New("RX enabled before firmware and filters")
				}
				copy(f.reg[0x100:], p)
				return nil
			}
		case 0xc90, 0xe90:
			v := binary.LittleEndian.Uint32(p)
			f.rf[(reg-0xc90)/0x200][byte(v>>20)] = v & 0xfffff
		}
		return f.write(req, reg, idx, p)
	}
	f.usb.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		switch reg {
		case 0xd04, 0xd08, 0xd44, 0xd48:
			binary.LittleEndian.PutUint32(p, f.rf[(reg-0xd04)/0x40][f.reg[0x8b0]])
			return nil
		}
		return f.read(req, reg, idx, p)
	}
	return f
}

func (f *receiverFixture) readBulk(ctx context.Context, p []byte) (int, error) {
	select {
	case f.reads <- struct{}{}:
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	select {
	case pkt := <-f.packets:
		if pkt == nil {
			return 0, io.EOF
		}
		return copy(p, pkt), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func waitFor[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("unexpected closed channel")
		}
		return v
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for receiver")
		var zero T
		return zero
	}
}

func rxRecord(tag byte, flags uint32, report bool, rate byte) []byte {
	const length = 14 // 10-byte MPDU, four-byte FCS
	p := make([]byte, 24+8+2+length)
	binary.LittleEndian.PutUint32(p, flags|2<<24|1<<26|1<<16|length)
	if report {
		p[11] = 0x10
	}
	p[12], p[16] = rate, 1
	p[28], p[29] = 120, 0xe0|29 // OFDM -50 dBm or CCK -94 dBm
	copy(p[34:], bytes.Repeat([]byte{tag}, 10))
	return p
}

func TestReceiveAndHop(t *testing.T) {
	f := monitorFixture()
	for _, id := range usbIDs {
		profile, ok := usr.Lookup(id.vid, id.pid)
		if !ok || !profile.Info.ReceiveOnly || !profile.Info.NeedsFirmware || profile.Info.Name != "Realtek RTL8812AU" {
			t.Fatalf("profile %04x:%04x: %+v", id.vid, id.pid, profile)
		}
	}
	profile, _ := usr.Lookup(0x0bda, 0x8812)
	d := profile.New().(*driver)
	ctx := context.Background()
	d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
	for run := range 2 {
		if err := d.Prepare(ctx, &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = d.Close() })
		waitFor(t, f.reads)
		if d.MAC().String() != "02:aa:bb:cc:dd:ee" || !bytes.Equal(f.reg[0x610:0x616], d.MAC()) || len(d.Channels()) != 39 {
			t.Fatal("incorrect board or channels")
		}
		if f.rf[0][0x32] != 0xc26bf || f.rf[1][0x32] != 0xc26bf || f.reg[0x8a4] != 0x7f {
			t.Fatal("gain calibration incomplete")
		}
		n := f.writes
		if err := d.SetChannel(37, true); err == nil || n != f.writes {
			t.Fatalf("invalid channel: %v", err)
		}
		f.fail = 0xeb0 // halfway through changing both front ends
		if err := d.SetChannel(36, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0xc0 != 0 {
			t.Fatalf("failed tune: %v CR=%x", err, f.reg[0x100])
		}
		for _, ch := range append(d.Channels()[14:], d.Channels()[:14]...) {
			if err := d.SetChannel(ch, true); err != nil {
				t.Fatal(err)
			}
			band := uint32(0)
			switch {
			case ch > 140:
				band = 0x50100
			case ch >= 100:
				band = 0x30100
			case ch > 14:
				band = 0x10100
			}
			for path := range 2 {
				if v := f.rf[path][0x18] & 0x70fff; v != band|0xc00|uint32(ch) {
					t.Fatalf("channel %d path %d: RF18=%x", ch, path, v)
				}
			}
			if (f.reg[0x8c7]&0x40 != 0) != (ch == 13 || ch == 14) {
				t.Fatalf("channel %d spur fix", ch)
			}
		}
		if err := d.SetChannel(149, true); err != nil {
			t.Fatal(err)
		}
		f.packets <- rxRecord(7, 0, false, 4) // outstanding read was issued on channel 1
		waitFor(t, f.reads)
		burst := slices.Concat(rxRecord(1, 1<<14, false, 0), rxRecord(2, 0, true, 4), rxRecord(3, 0, false, 4), rxRecord(4, 0, false, 0))
		f.packets <- burst
		for i, expected := range []int8{-50, -94} {
			frame := waitFor(t, d.Frames())
			if !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{byte(i + 3)}, 10)) || frame.Freq != 5745 || frame.RSSI != expected || frame.ShortPreamble != (i == 1) || frame.Rate != []byte{12, 2}[i] {
				t.Fatalf("unexpected frame %+v", frame)
			}
		}
		waitFor(t, f.reads)
		if run == 0 {
			f.packets <- nil
			select {
			case <-d.Disconnected():
			case <-time.After(time.Second):
				t.Fatal("unplug not reported")
			}
			if err := d.SetChannel(1, true); err == nil {
				t.Fatal("retuned disconnected USB")
			}
		}
		if err := d.Close(); err != nil || f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[0x76] != 0 {
			t.Fatalf("close: %v", err)
		}
	}
}

func TestCalibrateAndRecover(t *testing.T) {
	f := monitorFixture()
	ctx := context.Background()
	// CCA must be restored even if reading the SI port fails on B-cut.
	r := registerIO{ctx: ctx, usb: &f.usb}
	read := f.usb.ControlIn
	f.usb.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0xd08 {
			return io.ErrUnexpectedEOF
		}
		return read(req, reg, idx, p)
	}
	Board{Cut: 1}.updateRF(&r, 0, 0x18, 255, 11)
	if !errors.Is(r.err, io.ErrUnexpectedEOF) || f.reg[0x838]&8 != 0 || f.rf[0][0x18] != 0 {
		t.Fatalf("CCA recovery: %v", r.err)
	}
	f.usb.ControlIn = read
	r.err = nil
	for _, tc := range []struct {
		alarms uint16
		want   byte
	}{{5500, 0x26}, {4999, 0x25}, {3000, 0x24}, {0, 0x22}} {
		f.reg[0xc50], f.reg[0xe50] = 0xa4, 0xa4
		binary.LittleEndian.PutUint16(f.reg[0xf48:], tc.alarms)
		r.adjustGain()
		if r.err != nil || f.reg[0xc50] != 0x80|tc.want || f.reg[0xe50] != f.reg[0xc50] {
			t.Fatalf("gain for %d alarms = %x/%x: %v", tc.alarms, f.reg[0xc50], f.reg[0xe50], r.err)
		}
	}
	d := &driver{openRX: func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }}
	if err := d.Prepare(ctx, &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	f.fail = 0xe90
	if err := d.Open(ctx); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100] != 0 || f.reg[0x1f] != 0 {
		t.Fatalf("failed open: %v", err)
	}
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReceiveBounds(t *testing.T) {
	valid := rxRecord(1, 0, false, 12)
	for i := 0; i < len(valid); i++ {
		if got := slices.Collect((Board{chip: rtl8812}).decode(valid[:i], 1)); len(got) != 0 {
			t.Fatalf("accepted %d-byte truncated record", i)
		}
	}
	last := append(bytes.Clone(valid), 0xaa)
	binary.LittleEndian.PutUint32(last, binary.LittleEndian.Uint32(last)+1)
	stream := slices.Concat(rxRecord(0, 1<<15, false, 0), last)
	got := slices.Collect((Board{chip: rtl8812}).decode(stream, 1))
	if len(got) != 1 || len(got[0].MPDU) != 11 || got[0].Rate != 0 {
		t.Fatalf("unpadded final record %+v", got)
	}
	clear(stream)
	if got[0].MPDU[0] != 1 {
		t.Fatal("MPDU aliases reused USB buffer")
	}
}
