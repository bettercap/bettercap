package mt7663u

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func mt7663Frame() []byte {
	return []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
}

func mt7663RXD(mpdu []byte, groups uint32) []byte {
	total := 16 + len(mpdu)
	if groups&(1<<28) != 0 {
		total += 16
	}
	if groups&(1<<25) != 0 {
		total += 16
	}
	if groups&(1<<26) != 0 {
		total += 8
	}
	if groups&(1<<27) != 0 {
		total += 24
	}
	buf := make([]byte, total)
	binary.LittleEndian.PutUint32(buf, uint32(total)|uint32(2)<<29|groups)
	copy(buf[total-len(mpdu):], mpdu)
	return buf
}

func TestMT7663RXDecoder(t *testing.T) {
	mpdu := mt7663Frame()
	// Minimal base descriptor, no RXV: MPDU still delivered, signal unknown.
	buf := mt7663RXD(mpdu, 0)
	f, ok := decodeRX(buf, 2412)
	if !ok || !bytes.Equal(f.MPDU, mpdu) || f.Freq != 2412 || f.RSSI != -128 || f.Rate != 0 || f.BadFCS {
		t.Fatalf("base frame %+v ok=%v", f, ok)
	}
	// All groups present in order 4,1,2,3 plus 2-byte hdr offset padding.
	groups := uint32(1<<28 | 1<<25 | 1<<26 | 1<<27)
	buf = mt7663RXD(mpdu, groups)
	binary.LittleEndian.PutUint32(buf[4:], binary.LittleEndian.Uint32(buf[4:])|1<<22)
	rxv := 16 + 16 + 16 + 8
	binary.LittleEndian.PutUint32(buf[rxv:], 1<<12|3<<22|1) // OFDM, 2 chains, invalid idx
	binary.LittleEndian.PutUint32(buf[rxv+4:], 1<<27)
	binary.LittleEndian.PutUint32(buf[rxv+12:], 180|176<<8)
	// Insert the two-byte remove_pad gap before the MPDU.
	padded := make([]byte, len(buf)+2)
	copy(padded, buf[:rxv+rxGroup3Size])
	padded[rxv+rxGroup3Size] = 0xaa
	padded[rxv+rxGroup3Size+1] = 0xbb
	copy(padded[rxv+rxGroup3Size+2:], buf[rxv+rxGroup3Size:])
	buf = padded
	// Fix total length after inserting pad.
	binary.LittleEndian.PutUint32(buf, uint32(len(buf))|uint32(2)<<29|groups)
	f, ok = decodeRX(buf, 5180)
	if !ok || !bytes.Equal(f.MPDU, mpdu) || f.Freq != 5180 || f.RSSI != -18 || f.Rate != 0 {
		t.Fatalf("grouped frame %+v ok=%v", f, ok)
	}
	// CCK short preamble + OFDM rates + invalid rates.
	for _, tc := range []struct {
		phyType, idx byte
		rate         byte
		short        bool
	}{
		{0, 0, 2, false},
		{0, 3, 22, false},
		{0, 5, 4, true},
		{1, 0x0b, 12, false},
		{1, 0x0f, 18, false},
		{1, 0x0a, 24, false},
		{1, 0x0e, 36, false},
		{1, 0x09, 48, false},
		{1, 0x0d, 72, false},
		{1, 0x08, 96, false},
		{1, 0x0c, 108, false},
		{2, 0, 0, false},
		{0, 9, 0, false},
		{1, 2, 0, false},
	} {
		if rate, short := mt7663Rates(tc.phyType, tc.idx); rate != tc.rate || short != tc.short {
			t.Errorf("rate %d/%#x = %d/%v, want %d/%v", tc.phyType, tc.idx, rate, short, tc.rate, tc.short)
		}
	}
	// FCS error bit.
	buf = mt7663RXD(mpdu, 0)
	binary.LittleEndian.PutUint32(buf[8:], binary.LittleEndian.Uint32(buf[8:])|1<<17)
	if f, ok := decodeRX(buf, 2437); !ok || !f.BadFCS {
		t.Fatalf("FCS flag %+v ok=%v", f, ok)
	}
	// RX_EVENT with flag 1 is NORMAL_MCU and accepted.
	buf = mt7663RXD(mpdu, 0)
	binary.LittleEndian.PutUint32(buf, uint32(len(buf))|7<<29|1<<16)
	if f, ok := decodeRX(buf, 2412); !ok || !bytes.Equal(f.MPDU, mpdu) {
		t.Fatalf("normal MCU event %+v ok=%v", f, ok)
	}
}

func TestMT7663RXRejectsMalformed(t *testing.T) {
	mpdu := mt7663Frame()
	valid := mt7663RXD(mpdu, 0)
	if _, ok := decodeRX(nil, 2412); ok {
		t.Fatal("accepted empty")
	}
	if _, ok := decodeRX(valid[:15], 2412); ok {
		t.Fatal("accepted short descriptor")
	}
	bad := bytes.Clone(valid)
	binary.LittleEndian.PutUint32(bad, uint32(len(bad)+1)|uint32(2)<<29)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted truncated payload")
	}
	bad = bytes.Clone(valid)
	binary.LittleEndian.PutUint32(bad, 0|uint32(2)<<29)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted zero length")
	}
	for _, typ := range []uint32{0, 1, 6, 7} {
		bad = bytes.Clone(valid)
		binary.LittleEndian.PutUint32(bad, uint32(len(bad))|typ<<29)
		if _, ok := decodeRX(bad, 2412); ok {
			t.Fatalf("accepted packet type %d", typ)
		}
	}
	for _, bit := range []uint32{23, 24} {
		bad = bytes.Clone(valid)
		binary.LittleEndian.PutUint32(bad[8:], binary.LittleEndian.Uint32(bad[8:])|1<<bit)
		if _, ok := decodeRX(bad, 2412); ok {
			t.Fatalf("accepted error bit %d", bit)
		}
	}
	bad = bytes.Clone(valid)
	binary.LittleEndian.PutUint32(bad[4:], binary.LittleEndian.Uint32(bad[4:])|1<<23)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted header-translated frame")
	}
	bad = make([]byte, 16)
	binary.LittleEndian.PutUint32(bad, 16|uint32(2)<<29|1<<28)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted truncated group 4")
	}
	for _, bit := range []uint32{1 << 25, 1 << 26, 1 << 27} {
		bad = make([]byte, 16)
		binary.LittleEndian.PutUint32(bad, 16|uint32(2)<<29|bit)
		if _, ok := decodeRX(bad, 2412); ok {
			t.Fatalf("accepted truncated group bit %#x", bit)
		}
	}
	bad = mt7663RXD(mpdu, 0)
	binary.LittleEndian.PutUint32(bad[4:], binary.LittleEndian.Uint32(bad[4:])|1<<22)
	// Removing 2 bytes leaves the management header but decoder must still
	// reject a frame whose start is past the end when no payload remains.
	empty := make([]byte, 16)
	binary.LittleEndian.PutUint32(empty, 16|uint32(2)<<29)
	binary.LittleEndian.PutUint32(empty[4:], 1<<22)
	if _, ok := decodeRX(empty, 2412); ok {
		t.Fatal("accepted offset beyond frame")
	}
}

func TestMT7663RSSIAggregation(t *testing.T) {
	if got := mt76RSSI(0, 1); got != -110 {
		t.Fatalf("zero RCPI = %d", got)
	}
	if got := mt76RSSI(0xffffffff, 1); got != -128 {
		t.Fatalf("positive RCPI = %d", got)
	}
	// Chain A = -20 dBm (RCPI 180), chain B = -22 dBm (RCPI 176): combined -18.
	rxv := uint32(180) | uint32(176)<<8
	if got := mt76RSSI(rxv, 2); got != -18 {
		t.Fatalf("combined RSSI = %d", got)
	}
	// Chain A = -30 (160), chain B = -36 (148), diff 6 -> +1.
	rxv = uint32(160) | uint32(148)<<8
	if got := mt76RSSI(rxv, 2); got != -29 {
		t.Fatalf("diff-6 RSSI = %d", got)
	}
}

func TestMT7663ReceiveLoop(t *testing.T) {
	ch := make(chan []byte, 1)
	done := make(chan struct{})
	msg := mt7663RXD(mt7663Frame(), 0)
	ch <- msg
	close(ch)
	d := &driver{
		ctx: context.Background(),
		read: func(_ context.Context, p []byte) (int, error) {
			b, ok := <-ch
			if !ok {
				return 0, context.Canceled
			}
			return copy(p, b), nil
		},
		frames: make(chan usr.Frame, 1),
		done:   done,
	}
	d.tuned.Store(6)
	go d.receive()
	select {
	case f := <-d.frames:
		if f.Freq != usr.ChannelFreq(6) || !bytes.Equal(f.MPDU, mt7663Frame()) {
			t.Fatalf("frame %+v", f)
		}
	case <-time.After(time.Second):
		t.Fatal("no frame emitted")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("receive loop did not stop")
	}
}
