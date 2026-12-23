package mt792x

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

type mt792xTxSink struct {
	writes [][]byte
	err    error
	short  bool
}

func (s *mt792xTxSink) WriteContext(_ context.Context, b []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(b))
	if s.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}

func TestMT792xTXFrame(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, f := range []Family{MT7921AU, MT7925AU} {
		for _, tc := range []struct {
			frame   []byte
			ch      int
			mcast   bool
			rateOff uint32
		}{{mgmt, 1, true, 0}, {unicast, 6, false, 0}, {mgmt, 36, true, 1}, {unicast, 147, false, 1}} {
			buf, err := buildTXFrame(f, tc.frame, tc.ch)
			if err != nil {
				t.Fatal(err)
			}
			// 4-byte USB header, 64-byte TXWI, payload, and 4-byte alignment padding.
			wantBase := 4 + 64 + len(tc.frame)
			if len(buf) < wantBase+4 || len(buf)%4 != 0 || !bytes.Equal(buf[68:68+len(tc.frame)], tc.frame) {
				t.Fatalf("%s layout %d", f, len(buf))
			}
			if binary.LittleEndian.Uint32(buf[:4])&0xffff != uint32(64+len(tc.frame)) {
				t.Fatalf("%s header %x", f, buf[:4])
			}
			tx := buf[4 : 4+64]
			if w0 := binary.LittleEndian.Uint32(tx); w0&0xffff != uint32(64+len(tc.frame)) || (w0>>23)&3 != mt792xTxTypeSF || (w0>>25)&0x7f != mt792xQIDXBE {
				t.Fatalf("%s txd0 %#08x", f, w0)
			}
			if f == MT7921AU {
				w1 := binary.LittleEndian.Uint32(tx[4:])
				if w1&(1<<31) == 0 || (w1>>16)&3 != mt792xHdrFormat802 || (w1>>11)&0x1f != 12 {
					t.Fatalf("7921 txd1 %#08x", w1)
				}
				w2 := binary.LittleEndian.Uint32(tx[8:])
				if w2&(1<<31) == 0 || w2&(1<<13) == 0 || ((w2&(1<<10) != 0) != tc.mcast) {
					t.Fatalf("7921 txd2 %#08x", w2)
				}
				if w3 := binary.LittleEndian.Uint32(tx[12:]); w3&(1<<31) == 0 || w3&(1<<28) == 0 || (w3>>11)&0x1f != 15 {
					t.Fatalf("7921 txd3 %#08x", w3)
				}
				w6 := binary.LittleEndian.Uint32(tx[24:])
				rate := (w6 >> 16) & 0x3fff
				want := uint32(0)
				if tc.ch > 14 {
					want = 1<<6 | 11
				}
				if rate != want || w6&(1<<2) == 0 {
					t.Fatalf("7921 txd6 %#08x", w6)
				}
				t.Logf("frame0=%x tx32=%x buf36=%x txlen=%d", tc.frame[0], tx[32:36], buf[36:40], len(tx))
				fcv := binary.LittleEndian.Uint16(tc.frame)
				want8 := ((fcv >> 2) & 3) << 4
				want8 |= (fcv >> 4) & 0xf
				if w8 := binary.LittleEndian.Uint32(tx[32:]); w8 != uint32(want8) {
					t.Fatalf("7921 txd8 %#08x want %#x", w8, want8)
				}
			} else {
				w1 := binary.LittleEndian.Uint32(tx[4:])
				if w1&(1<<31) == 0 || (w1>>14)&3 != mt792xHdrFormat802 || (w1>>16)&0x1f != 12 {
					t.Fatalf("7925 txd1 %#08x", w1)
				}
				if w2 := binary.LittleEndian.Uint32(tx[8:]); w2&(1<<13) == 0 {
					t.Fatalf("7925 txd2 %#08x", w2)
				}
				if w3 := binary.LittleEndian.Uint32(tx[12:]); w3&(1<<31) == 0 || w3&(1<<28) == 0 || ((w3&(1<<4) != 0) != tc.mcast) {
					t.Fatalf("7925 txd3 %#08x", w3)
				}
				if w6 := binary.LittleEndian.Uint32(tx[24:]); w6&(1<<2) == 0 || (w6>>16)&0x3f != mt792xBasicRateTbl {
					t.Fatalf("7925 txd6 %#08x", w6)
				}
			}
		}
		if _, err := buildTXFrame(f, nil, 1); err == nil {
			t.Fatal("accepted empty TX")
		}
		if _, err := buildTXFrame(f, make([]byte, mt792xMaxTXFrame+1), 1); err == nil {
			t.Fatal("accepted oversized TX")
		}
		if _, err := buildTXFrame(f, []byte{0x80, 0}, 1); err == nil {
			t.Fatal("accepted truncated header")
		}
	}
	if _, err := buildTXFrame(0, mgmt, 1); err == nil {
		t.Fatal("accepted invalid family")
	}
}

func TestMT792xInjection(t *testing.T) {
	sink := &mt792xTxSink{}
	d := &driver{f: MT7921AU, bus: &chipBus{firmware: sink.WriteContext}, ctx: context.Background()}
	frame := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	if err := d.InjectFrame(frame); err == nil {
		t.Fatal("transmit before tune")
	}
	d.ch.Store(1)
	if err := d.InjectFrame(frame); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 {
		t.Fatal("missing TX write")
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	sink.err = errors.New("failed")
	if err := d.InjectFrame(frame); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(frame); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sink.short = false
	d.f = MT7925AU
	if err := d.InjectFrame(frame); err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(sink.writes[len(sink.writes)-1][4+24:]) != uint32(1)<<2|uint32(1)<<3|uint32(1)<<4|mt792xBasicRateTbl<<16 {
		t.Fatal("MT7925 descriptor not selected")
	}
}
