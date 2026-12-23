package rtl8852

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func rtl8852Frame() []byte {
	return []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
}

func rtl8852RXD(mpdu []byte, long bool, rate uint32, shift, drvInfo byte, pktType byte, badFCS bool) []byte {
	descLen := rxDescShortSize
	if long {
		descLen = rxDescLongSize
	}
	off := descLen + int(shift)*2 + int(drvInfo)*8
	buf := make([]byte, off+len(mpdu)+rxFcsSize)
	w0 := uint32(len(mpdu)+rxFcsSize) | uint32(shift&3)<<14 | uint32(drvInfo&7)<<28 | uint32(pktType&0xf)<<24
	if long {
		w0 |= 1 << 31
	}
	binary.LittleEndian.PutUint32(buf, w0)
	binary.LittleEndian.PutUint32(buf[4:], rate<<16)
	if badFCS {
		binary.LittleEndian.PutUint32(buf[12:], 1<<9)
	}
	copy(buf[off:], mpdu)
	return buf
}

func TestRTL8852RXDecoder(t *testing.T) {
	mpdu := rtl8852Frame()
	for _, tc := range []struct {
		idx   uint32
		rate  byte
		short bool
	}{{0, 2, false}, {3, 22, false}, {4, 12, false}, {11, 108, false}, {2, 11, false}} {
		buf := rtl8852RXD(mpdu, false, tc.idx, 0, 0, rxPktTypeWiFi, false)
		f, ok := decodeRX(buf, 2412)
		if !ok || !bytes.Equal(f.MPDU, mpdu) || f.Freq != 2412 || f.Rate != tc.rate || f.RSSI != -128 || f.BadFCS {
			t.Fatalf("short desc idx %d: %+v ok=%v", tc.idx, f, ok)
		}
	}
	// Short preamble flag in legacy rate word.
	buf := rtl8852RXD(mpdu, false, 0x10, 0, 0, rxPktTypeWiFi, false)
	if f, ok := decodeRX(buf, 2412); !ok || !f.ShortPreamble {
		t.Fatalf("short preamble %+v ok=%v", f, ok)
	}
	// Long descriptor, alignment shift, driver info padding and CRC error.
	buf = rtl8852RXD(mpdu, true, 1, 2, 3, rxPktTypeWiFi, true)
	f, ok := decodeRX(buf, 5180)
	if !ok || !bytes.Equal(f.MPDU, mpdu) || f.Freq != 5180 || !f.BadFCS || f.Rate != 4 {
		t.Fatalf("long desc %+v ok=%v", f, ok)
	}
	// Non-legacy HT/VHT/HE modes still deliver frames but no 500k rate value.
	for _, mode := range []uint32{1, 2, 3} {
		buf = rtl8852RXD(mpdu, false, mode<<7|5, 0, 0, rxPktTypeWiFi, false)
		if f, ok := decodeRX(buf, 2412); !ok || f.Rate != 0 || len(f.MPDU) != len(mpdu) {
			t.Fatalf("mode %d: %+v ok=%v", mode, f, ok)
		}
	}
	// Unknown legacy rate index yields no rate, frame still delivered.
	buf = rtl8852RXD(mpdu, false, 15, 0, 0, rxPktTypeWiFi, false)
	if f, ok := decodeRX(buf, 2412); !ok || f.Rate != 0 {
		t.Fatalf("invalid legacy rate %+v ok=%v", f, ok)
	}
}

func TestRTL8852RXRejectsMalformed(t *testing.T) {
	mpdu := rtl8852Frame()
	valid := rtl8852RXD(mpdu, false, 0, 0, 0, rxPktTypeWiFi, false)
	if _, ok := decodeRX(nil, 2412); ok {
		t.Fatal("accepted empty")
	}
	if _, ok := decodeRX(valid[:15], 2412); ok {
		t.Fatal("accepted short header")
	}
	// Long descriptor without its full 32 bytes.
	bad := bytes.Clone(valid)
	binary.LittleEndian.PutUint32(bad, binary.LittleEndian.Uint32(bad)|1<<31)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted truncated long descriptor")
	}
	// Packet length beyond buffer.
	bad = bytes.Clone(valid)
	binary.LittleEndian.PutUint32(bad, binary.LittleEndian.Uint32(bad)+1)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted oversized packet")
	}
	// Only FCS / no payload.
	bad = rtl8852RXD(nil, false, 0, 0, 0, rxPktTypeWiFi, false)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted empty MPDU")
	}
	// Non-WiFi report types are not captured as frames.
	for _, typ := range []byte{1, 2, 10, 15} {
		bad = rtl8852RXD(mpdu, false, 0, 0, 0, typ, false)
		if _, ok := decodeRX(bad, 2412); ok {
			t.Fatalf("accepted packet type %d", typ)
		}
	}
	// Offset arithmetic overflow / out-of-bounds.
	bad = rtl8852RXD(mpdu, false, 0, 0, 0, rxPktTypeWiFi, false)
	binary.LittleEndian.PutUint32(bad, binary.LittleEndian.Uint32(bad)|3<<14|7<<28)
	if _, ok := decodeRX(bad, 2412); ok {
		t.Fatal("accepted out-of-bounds offset")
	}
	// Strip exactly 4 FCS bytes from a minimum-length frame (e.g. 10-byte ACK
	// still needs a non-empty MPDU).
	ack := []byte{0xd4, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	buf := rtl8852RXD(ack, false, 0, 0, 0, rxPktTypeWiFi, false)
	if f, ok := decodeRX(buf, 2412); !ok || !bytes.Equal(f.MPDU, ack) {
		t.Fatalf("ACK MPDU %+v ok=%v", f, ok)
	}
}

func TestRTL8852ReceiveLoop(t *testing.T) {
	ch := make(chan []byte, 1)
	done := make(chan struct{})
	ch <- rtl8852RXD(rtl8852Frame(), false, 4, 0, 0, rxPktTypeWiFi, false)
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
	d.ch.Store(36)
	go d.receive()
	select {
	case f := <-d.frames:
		if f.Freq != usr.ChannelFreq(36) || !bytes.Equal(f.MPDU, rtl8852Frame()) || f.Rate != 12 {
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
