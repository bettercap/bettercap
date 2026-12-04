package rtw89

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestProbe(t *testing.T) {
	if len(wlanIDs) != 19 || !Matches8922AU(0x0b05, 0x1d84) || Matches8922AU(0x0bda, 0x1a2b) {
		t.Fatal("WLAN ID set")
	}
	var crystal byte
	u := &usr.USB{
		ControlOut: func(req byte, reg, hi uint16, p []byte) error {
			if req != 5 || reg != 0x270 || hi != 0 || len(p) != 4 || binary.LittleEndian.Uint32(p)&^255 != 0x81000000 {
				t.Fatalf("unexpected probe write %#x %x", reg, p)
			}
			crystal = p[0]
			return nil
		},
		ControlIn: func(req byte, reg, hi uint16, p []byte) error {
			if req != 5 || hi != 0 || len(p) != 4 {
				t.Fatal(req, reg, hi)
			}
			var v uint32
			switch reg {
			case 0xf0:
				v = 0x2500
			case 0xfc:
				v = 0x129
			case 0x1e0:
				v = 3 << 26
			case 0x270:
				v = uint32(map[byte]byte{0x41: 0xa3, 0xfd: 0x22, 0xfe: 0x89}[crystal]) << 8
			default:
				t.Fatal(reg)
			}
			binary.LittleEndian.PutUint32(p, v)
			return nil
		},
	}
	b, err := Inspect(context.Background(), u)
	if err != nil || b != (Board{2, 3, 0x29, 0x8922, 3}) {
		t.Fatal(b, err)
	}
	u.ControlIn = func(byte, uint16, uint16, []byte) error { return errors.New("unplugged") }
	if _, err = Inspect(context.Background(), u); err == nil {
		t.Fatal("failed control read")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = Inspect(ctx, u); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestFirmware(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256(embeddedFW)); got != "d11927f593c82879bd0437435475d7915a60932374747984b3dc906a23009dea" {
		t.Fatal(got)
	}
	if _, err := parseBundle(embeddedFW, 0); err == nil {
		t.Fatal("no cut-0 WLAN suit")
	}
	for _, cut := range []byte{1, 2, 15} {
		fw, err := parseBundle(embeddedFW, cut)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []struct {
			image   suit
			n, size int
			sum     string
		}{
			{fw.normal, 213, 429888, "47e5d832c6f0f1b6ec334b6da45e122552c5bd7c1d88abb39b75bc1de083810c"},
			{fw.baseband, 19, 34024, "bdf1e0fdb3bbf1e4f577ac3bf9394990540ce9d590b6b594fc1697c6dfa9fef0"},
		} {
			h := sha256.New()
			n, total := 0, 0
			for p := range s.image.packets() {
				h.Write(p)
				n++
				total += len(p)
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); n != s.n || total != s.size || got != s.sum {
				t.Fatal(cut, n, total, got)
			}
		}
		for id, n := range map[uint32]int{2: 880, 3: 804, 4: 3836, 5: 3868, 8: 1202} {
			e, err := fw.registerTable(id, 0)
			if err != nil || len(e.data) != 8*n {
				t.Fatal(id, len(e.data), err)
			}
		}
	}
	for _, off := range []int{0, 1, 20, 24, 64 + 15, 64 + 28, 64 + 29, len(embeddedFW) - 1} {
		d := bytes.Clone(embeddedFW)
		switch off {
		case len(d) - 1:
			d = d[:off]
		case 64 + 28, 64 + 29:
			d[64+28] = 0
			d[64+29] = 0
		case 1:
			d[1] = 0
		case 20, 24:
			binary.LittleEndian.PutUint32(d[off:], 0xffffffff)
		default:
			d[off] = 0
		}
		if _, err := parseBundle(d, 2); err == nil {
			t.Fatal("invalid firmware accepted at", off)
		}
	}
}

func TestBEReceive(t *testing.T) {
	for long := range 2 {
		for a := range 256 {
			shift, driver, conv, phy := a&3, (a>>2)&3, (a>>4)&3, (a>>6)&3
			desc := 24 + 16*long
			off := desc + 2*shift + 8*driver + 16*conv + 8*phy
			mk := func(kind uint32, secondary bool) []byte {
				b := make([]byte, (off+28+15)&^15)
				w := uint32(28|shift<<14|driver<<18|conv<<20|phy<<22) | kind<<24 | uint32(long)<<31
				if secondary {
					w |= 1 << 30
				}
				binary.LittleEndian.PutUint32(b, w)
				binary.LittleEndian.PutUint32(b[12:], 1<<6)
				if phy != 0 {
					binary.LittleEndian.PutUint32(b[desc:], 200)
				}
				copy(b[off:], bytes.Repeat([]byte{0x80}, 24))
				return b
			}
			one := mk(0, false)
			raw := append(mk(0, true), mk(10, false)...)
			raw = append(raw, mk(3, false)...)
			raw = append(raw, one...)
			var seen int
			for v := range records(raw) {
				if seen == 0 && (v.kind != 10 || len(v.payload) != 28) {
					t.Fatal(v)
				}
				if seen == 1 {
					signal := int8(-128)
					if phy == 1 {
						signal = -60
					}
					if v.kind != 0 || len(v.payload) != 24 || v.rssi != signal || !v.badFCS {
						t.Fatal(a, v)
					}
				}
				seen++
			}
			if seen != 2 {
				t.Fatal(seen)
			}
			for range records(one[:off+27]) {
				t.Fatal("truncated frame")
			}
		}
	}
}
