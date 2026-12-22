package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

// The pinned wifit3 chan.set_channel produced these receiver register values
// across every supported channel, including the return from 5 GHz to 2.4 GHz.
func Test8821CUTuning(t *testing.T) {
	regs := [...]uint16{0x2860, 0x2ae0, 0x2b7c, 0x2990, 0x2954, 0x2994, 0x2b78, 0x808, 0x814, 0x454, 0xa80, 0xa84, 0xcb8, 0xc1c, 0x860, 0xa24, 0xa28, 0xaac, 0x874, 0x89c, 0x8ac, 0x8c4, 0x948, 0x94c, 0xc20, 0x8f0, 0x840, 0x668, 0x520, 0x838, 0xa04}
	h := sha256.New()
	for _, tc := range []struct{ cut, rfe, trim byte }{{0, 0x22, 0x37}, {4, 4, 0x17}, {1, 3, 0x44}, {15, 0x20, 0xff}} {
		d := testRadio(t)
		r := registers{ctx: context.Background(), usb: d.bus()}
		binary.LittleEndian.PutUint32(d.regs[0x2860:], 0x10d24)
		b := Board8821CU{Board: Board{Cut: tc.cut, RFE: tc.rfe}, swing: [2]byte{2, 3}, gainTrim: [6]byte{tc.trim, 3, 4, 5, 6, 7}}
		previous := 0
		for _, ch := range append(slices.Clone(channels8822B[:]), 1) {
			r.tune8821C(b, cckFilter8821C{0x12345678, 0x76543210, 0x11223344}, ch, previous)
			if r.err != nil {
				t.Fatal(r.err)
			}
			for _, a := range regs {
				h.Write(d.regs[a : a+4])
			}
			previous = ch
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "78958c953124e0caaf335841ae8e4c7a340891715d1ab9b6b624b407a20d9775" {
		t.Fatal(got)
	}
}
