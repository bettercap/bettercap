package rtl8812au

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type txSink struct {
	writes [][]byte
	err    error
	short  bool
}

func (s *txSink) WriteContext(_ context.Context, b []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(b))
	if s.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}

func TestTXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, c := range []chip{rtl8812, rtl8821, rtl8188, rtl8192cu, rtl8188ftv, rtl8192eu, rtl8192fu, rtl8814} {
		descSize := c.txDescSize()
		for _, tc := range []struct {
			frame              []byte
			ch, rate           int
			multicast, channel bool
		}{{mgmt, 1, rtlRATE1M, true, false}, {unicast, 6, rtlRATE1M, false, false}, {mgmt, 36, rtlRATE6M, true, true}, {unicast, 149, rtlRATE6M, false, true}} {
			buf, err := buildTXFrame(c, tc.frame, tc.ch, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(buf) != descSize+len(tc.frame) || !bytes.Equal(buf[descSize:], tc.frame) {
				t.Fatalf("%s: layout %d/%d", c, len(buf), descSize+len(tc.frame))
			}
			d := buf[:descSize]
			w0 := binary.LittleEndian.Uint32(d)
			if w0&0xffff != uint32(len(tc.frame)) || (w0>>16)&0xff != uint32(descSize) ||
				w0&(1<<26) == 0 || w0&(1<<27) == 0 || w0&(1<<31) == 0 || (w0&(1<<24) != 0) != tc.multicast {
				t.Fatalf("%s ch%d w0=%#08x", c, tc.ch, w0)
			}
			w1 := binary.LittleEndian.Uint32(d[4:])
			if (w1>>8)&0x1f != rtlQSLTMgnt || (w1>>16)&0xf == 0 {
				t.Fatalf("%s w1=%#08x", c, w1)
			}
			var gotRate uint32
			if descSize == rtlDescSizeNew {
				if w := binary.LittleEndian.Uint32(d[12:]); w&(1<<8) == 0 {
					t.Fatalf("%s missing USE_RATE: %#x", c, w)
				}
				w := binary.LittleEndian.Uint32(d[16:])
				gotRate = w & 0x7f
				if w&(1<<17) == 0 || (w>>18)&0x3f != 12 {
					t.Fatalf("%s retry bits %#x", c, w)
				}
				if binary.LittleEndian.Uint32(d[32:])&(1<<15) == 0 {
					t.Fatalf("%s missing HWSEQ", c)
				}
			} else {
				if binary.LittleEndian.Uint32(d[12:])&(1<<31) == 0 {
					t.Fatalf("%s missing EN_HWSEQ", c)
				}
				if w := binary.LittleEndian.Uint32(d[16:]); w&0x180 != 0x180 {
					t.Fatalf("%s missing HW_SSN/USERATE %#x", c, w)
				}
				w := binary.LittleEndian.Uint32(d[20:])
				gotRate = w & 0x7f
				if w&(1<<17) == 0 || (w>>18)&0x3f != 12 {
					t.Fatalf("%s retry bits %#x", c, w)
				}
			}
			if int(gotRate) != tc.rate {
				t.Fatalf("%s ch%d rate %d want %d", c, tc.ch, gotRate, tc.rate)
			}
			gotSum := binary.LittleEndian.Uint16(d[28:])
			binary.LittleEndian.PutUint16(d[28:], 0)
			if gotSum != txChecksum(d) {
				t.Fatalf("%s checksum %#x want %#x", c, gotSum, txChecksum(d))
			}
		}
		// Exact packet-size multiples get two trailing pad bytes.
		buf, err := buildTXFrame(c, unicast, 1, descSize+len(unicast))
		if err != nil || len(buf) != descSize+len(unicast)+2 {
			t.Fatalf("%s boundary padding: len=%d err=%v", c, len(buf), err)
		}
		if _, err := buildTXFrame(c, nil, 1, 0); err == nil {
			t.Fatalf("%s accepted empty frame", c)
		}
		if _, err := buildTXFrame(c, make([]byte, rtlMaxTXFrameSize+1), 1, 0); err == nil {
			t.Fatalf("%s accepted oversized frame", c)
		}
	}
}

func TestTXInjection(t *testing.T) {
	f := monitorFixture()
	profile, _ := usr.Lookup(0x0bda, 0x8812)
	d := profile.New().(*driver)
	ctx := context.Background()
	d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
	sink := &txSink{}
	d.openTX = func(*usr.USB) (bulkWrite, error) { return sink, nil }
	if err := d.Prepare(ctx, &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.InjectFrame([]byte{0x80}); err == nil {
		t.Fatal("transmit before open")
	}
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	waitFor(t, f.reads)
	if f.reg[0x100]&0xc0 != 0xc0 {
		t.Fatalf("MAC gates %#x", f.reg[0x100])
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal(err)
	}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if err := d.InjectFrame(unicast); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 2 {
		t.Fatalf("writes %d", len(sink.writes))
	}
	if binary.LittleEndian.Uint32(sink.writes[0][16:])&0x7f != rtlRATE1M || binary.LittleEndian.Uint32(sink.writes[1][16:])&0x7f != rtlRATE6M {
		t.Fatalf("channel rates not reflected: %x %x", sink.writes[0][16:20], sink.writes[1][16:20])
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	if err := d.InjectFrame(make([]byte, rtlMaxTXFrameSize+1)); err == nil {
		t.Fatal("accepted oversized TX")
	}
	sink.err = errors.New("bulk failed")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sink.short = false
	if err := d.Close(); err != nil || f.reg[0x100]&0xc0 != 0 {
		t.Fatalf("close: %v CR=%x", err, f.reg[0x100])
	}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
}
