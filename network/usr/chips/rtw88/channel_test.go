package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

// Captured from the independent Python profile running set_channel_bw with a
// USB register file. Include every 20 MHz channel and the return to 2.4 GHz.
func TestTuneMatchesUSBProfile(t *testing.T) {
	regs := [...]uint16{0x2860, 0x2c60, 0x2af8, 0x2b7c, 0x958, 0x860, 0xa24, 0xa28, 0x808, 0x814, 0x8ac, 0x8c4, 0x82c, 0x830, 0x838, 0x83c, 0x8cc, 0x8d8, 0xcb0, 0xcb4, 0xcb8, 0xcbc, 0xca0, 0xeb0, 0xeb4, 0xeb8, 0xebc, 0xea0, 0x454, 0x668, 0x2acc, 0x2ecc}
	hash := sha256.New()
	for _, pair := range [...][2]byte{{1, 1}, {1, 5}, {3, 2}, {3, 3}, {3, 4}, {3, 16}, {3, 12}, {3, 18}, {3, 19}} {
		chip := testRadio(t)
		b := Board{Cut: pair[0], RFE: pair[1]}
		r := registers{ctx: context.Background(), usb: chip.bus()}
		for _, reg := range []uint16{0x2860, 0x2c60} {
			binary.LittleEndian.PutUint32(chip.regs[reg:], 0x10d24)
		}
		binary.LittleEndian.PutUint32(chip.regs[0x19a8:], 0xd90a0000)
		prev := 0
		for _, ch := range append(slices.Clone(channels8822B[:]), 1) {
			r.tune8822B(b, ch, prev)
			if r.err != nil {
				t.Fatal(r.err)
			}
			for _, reg := range regs {
				hash.Write(chip.regs[reg : reg+4])
			}
			prev = ch
		}
	}
	if sum := fmt.Sprintf("%x", hash.Sum(nil)); sum != "968ce8a587a52bcd06ce169d22b00d482c452a69f8af70f6e0f825d1add47a1d" {
		t.Fatalf("channel/antenna register digest %s", sum)
	}
}
