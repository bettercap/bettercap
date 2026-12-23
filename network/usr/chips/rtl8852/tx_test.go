package rtl8852

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestRTL8852TXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame   []byte
		ch      int
		mcast   bool
		rate    uint32
		rtsMask uint32
	}{{mgmt, 1, true, hwRateCCK1, 1 << 31}, {unicast, 6, false, hwRateCCK1, 1<<31 | 1<<27}, {mgmt, 36, true, hwRateOFDM6, 1 << 31}, {unicast, 149, false, hwRateOFDM6, 1<<31 | 1<<27}} {
		buf, err := buildTXFrame(tc.frame, tc.ch)
		if err != nil {
			t.Fatal(err)
		}
		if len(buf) != txDescSize+len(tc.frame) || !bytes.Equal(buf[txDescSize:], tc.frame) {
			t.Fatalf("layout %d", len(buf))
		}
		body, info := buf[:txBodySize], buf[txBodySize:txDescSize]
		if w0 := binary.LittleEndian.Uint32(body); w0 != 1<<22|rtwDMAB0Mg<<16|1<<7|1<<2|1 {
			t.Fatalf("body0 %#08x", w0)
		}
		if w2 := binary.LittleEndian.Uint32(body[8:]); w2 != uint32(len(tc.frame))|rtwQSELMgmt<<17 {
			t.Fatalf("body2 %#08x", w2)
		}
		if w3 := binary.LittleEndian.Uint32(body[12:]); w3 != 0 {
			t.Fatalf("body3 %#08x", w3)
		}
		if w0 := binary.LittleEndian.Uint32(info); w0 != 1<<30|tc.rate<<16|1<<10 {
			t.Fatalf("info0 %#08x", w0)
		}
		if w4 := binary.LittleEndian.Uint32(info[16:]); w4 != tc.rtsMask {
			t.Fatalf("info4 %#08x", w4)
		}
	}
	if _, err := buildTXFrame(nil, 1); err == nil {
		t.Fatal("accepted empty TX")
	}
	if _, err := buildTXFrame(make([]byte, txMaxFrame+1), 1); err == nil {
		t.Fatal("accepted oversized TX")
	}
	if _, err := buildTXFrame([]byte{0x80, 0}, 1); err == nil {
		t.Fatal("accepted truncated header")
	}
}

type txSink struct {
	writes [][]byte
	err    error
	short  bool
	ctxErr error
}

func (s *txSink) write(ctx context.Context, p []byte) (int, error) {
	if s.ctxErr != nil {
		return 0, s.ctxErr
	}
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(p))
	if s.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}

func TestRTL8852InjectAndErrors(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	sink := &txSink{}
	d := &driver{ctx: context.Background(), tx: sink.write, channel: 6}
	d.ch.Store(6)
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != txDescSize+len(mgmt) {
		t.Fatalf("writes %d", len(sink.writes))
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty")
	}
	sink.err = errors.New("failed")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	// not open / not tuned errors
	closed := &driver{}
	if err := closed.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit on closed driver")
	}
	open := &driver{ctx: context.Background(), tx: sink.write, channel: 0}
	if err := open.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit without channel")
	}
	_ = usr.Frame{}
}
