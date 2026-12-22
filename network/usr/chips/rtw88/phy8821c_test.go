package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

// Digest from the pinned profile's init_hw_info_by_rfe and phy_cond.walk,
// ordered by silicon cut, then raw factory RFE. Include each DPDT setting.
func Test8821CUBoardPrograms(t *testing.T) {
	sum := sha256.New()
	var word [8]byte
	for cut := range 16 {
		for raw := range 256 {
			b := Board8821CU{Board: Board{Cut: byte(cut), RFE: byte(raw)}}
			f := b.frontEnd()
			binary.LittleEndian.PutUint32(word[:], 0xcb4)
			binary.LittleEndian.PutUint32(word[4:], f.switchWord)
			sum.Write(word[:])
			h := sha256.New()
			tables := [][]phyWord{mac8821C[:], bb8821C[:], agc8821C[:]}
			if f.btg {
				tables = append(tables, agcBTG8821C[:])
			}
			tables = append(tables, rfA8821C[:])
			for _, table := range tables {
				for row := range f.board.programForPackage(table, f.pkg) {
					binary.LittleEndian.PutUint32(word[:], row.addr)
					binary.LittleEndian.PutUint32(word[4:], row.value)
					h.Write(word[:])
				}
			}
			sum.Write(h.Sum(nil))
		}
	}
	if got := fmt.Sprintf("%x", sum.Sum(nil)); got != "669de0d4953d0573228481957654d33d8b80bd6912928bc36cb82b797c6c6f8c" {
		t.Fatalf("RTL8821CU programs differ from wifit3: %s", got)
	}
}

func Test8821CUVerifyPHY(t *testing.T) {
	for _, stuck := range []bool{false, true} {
		f := newFirmwareFixture8821C(t)
		in := f.usb.ControlIn
		f.usb.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
			if reg == 0x2860 && stuck {
				clear(p)
				return nil
			}
			return in(req, reg, idx, p)
		}
		_, err := boot8821C(context.Background(), f.usb, f.fw, f.sendRecord, true)
		if (err != nil) != stuck || f.powerDown != 1 || f.regs[0x100] != 0xea {
			t.Fatalf("stuck %t, power-downs %d: %v", stuck, f.powerDown, err)
		}
		if (!stuck && binary.LittleEndian.Uint32(f.regs[0x808:])>>28&3 != 3) || binary.LittleEndian.Uint32(f.regs[0x2860:]) != 0x10d24 || binary.LittleEndian.Uint32(f.regs[0xcb4:]) != 0x10000077 {
			t.Fatal("single-chain PHY configuration")
		}
		if binary.LittleEndian.Uint32(f.regs[0x24:])>>25&0x3f != 0x2a || binary.LittleEndian.Uint32(f.regs[0x28:])>>1&0x3f != 0x2a {
			t.Fatal("factory crystal trim")
		}
	}
}
