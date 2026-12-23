package rtw89

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type rtw89TxSink struct {
	writes [][]byte
	err    error
	short  bool
}

func (s *rtw89TxSink) WriteContext(_ context.Context, b []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(b))
	if s.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}

func TestRTL8922TXTXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame   []byte
		ch      int
		mcast   bool
		rate    uint32
		rtsMask uint32
	}{{mgmt, 1, true, rtw89HWRateCCK1, 1 << 31}, {unicast, 6, false, rtw89HWRateCCK1, 1<<31 | 1<<27}, {mgmt, 36, true, rtw89HWRateOFDM6, 1 << 31}, {unicast, 149, false, rtw89HWRateOFDM6, 1<<31 | 1<<27}} {
		buf, err := buildTXFrame(tc.frame, tc.ch)
		if err != nil {
			t.Fatal(err)
		}
		if len(buf) != rtw89TXBodySize+rtw89TXInfoSize+len(tc.frame) || !bytes.Equal(buf[64:], tc.frame) {
			t.Fatalf("layout %d", len(buf))
		}
		body, info := buf[:32], buf[32:64]
		if w0 := binary.LittleEndian.Uint32(body); w0 != 1<<22|rtw89DMAB0Mgmt<<16 {
			t.Fatalf("body0 %#08x", w0)
		}
		if w2 := binary.LittleEndian.Uint32(body[8:]); w2 != uint32(len(tc.frame))|rtw89QSELMgmt<<17 {
			t.Fatalf("body2 %#08x", w2)
		}
		if w7 := binary.LittleEndian.Uint32(body[28:]); w7&(1<<31) == 0 || (w7>>16)&0xfff != tc.rate {
			t.Fatalf("body7 %#08x", w7)
		}
		if binary.LittleEndian.Uint32(info)&(1<<10) == 0 {
			t.Fatal("missing data fallback disable")
		}
		if got := binary.LittleEndian.Uint32(info[16:]); got != tc.rtsMask {
			t.Fatalf("info4 %#08x want %#08x", got, tc.rtsMask)
		}
	}
	if _, err := buildTXFrame(nil, 1); err == nil {
		t.Fatal("accepted empty TX")
	}
	if _, err := buildTXFrame(make([]byte, rtw89MaxTXFrame+1), 1); err == nil {
		t.Fatal("accepted oversized TX")
	}
	d := &driver{
		sender: func(*usr.USB) (writeFirmware, error) { return nil, nil },
	}
	_ = d
}

func TestRTL8922TXInjection(t *testing.T) {
	// Minimal operational monitor driver state: TX only needs the stream
	// channel, context, and bulk OUT sink.
	sink := &rtw89TxSink{}
	write := func(ctx context.Context, p []byte) (int, error) { return sink.WriteContext(ctx, p) }
	ctx := context.Background()
	ch, _ := channelFor(1)
	d := &driver{ctx: ctx, tx: write}
	rx := startStream(ctx, func(ctx context.Context, p []byte) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	})
	rx.channel.Store(&ch)
	d.rx = rx
	defer func() { rx.stop(); d.Close() }()
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != 64+len(mgmt) {
		t.Fatalf("writes %d", len(sink.writes))
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	sink.err = errors.New("failed")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sink.short = false
	ch.number = 36
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(sink.writes[len(sink.writes)-1][28:])&(0xfff<<16) != rtw89HWRateOFDM6<<16 {
		t.Fatal("channel rate not updated")
	}
}
