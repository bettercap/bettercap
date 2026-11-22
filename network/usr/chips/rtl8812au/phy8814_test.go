package rtl8812au

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func Test8814PHYPrograms(t *testing.T) {
	// Reference digest from wifit3 phy_cond.walk_table, all legal seven-bit
	// RFE values, including boards which take the default branch.
	hash := sha256.New()
	for rfe := range 128 {
		b := Board8814AU{RFE: byte(rfe)}
		for _, table := range [...][]tableRow{macTable8814, bbTable8814, agcTable8814, rfTableA8814, rfTableB8814, rfTableC8814, rfTableD8814} {
			var data []byte
			b.program(table, func(reg uint16, value uint32) {
				data = binary.LittleEndian.AppendUint32(data, uint32(reg))
				data = binary.LittleEndian.AppendUint32(data, value)
			})
			hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(data)/8)))
			hash.Write(data)
		}
	}
	if sum := fmt.Sprintf("%x", hash.Sum(nil)); sum != "3135a5f819ef41b28b9ab9412fe28fd3662be88d9a06c138cda51e1ff3be739d" {
		t.Fatalf("8814AU PHY digest %s", sum)
	}
}

func Test8814RadioPaths(t *testing.T) {
	for _, missing := range []int{-1, 3} {
		f := new8812()
		ports := [...]uint16{0xc90, 0xe90, 0x1890, 0x1a90}
		bases := [...]uint16{0x2800, 0x2c00, 0x3800, 0x3c00}
		var writes [4]int
		f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
			copy(f.reg[reg:], p)
			if reg == 0x100 && p[0]&0xc0 != 0 {
				t.Fatal("MAC enabled during RF calibration")
			}
			for path, port := range ports {
				if reg != port || len(p) != 4 {
					continue
				}
				value := binary.LittleEndian.Uint32(p)
				offset := uint16(value>>20) * 4
				writes[path]++
				if path != missing {
					binary.LittleEndian.PutUint32(f.reg[bases[path]+offset:], value&0xfffff)
				}
			}
			return nil
		}
		r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8814}
		r.phy8814(Board8814AU{RFE: 1, CrystalCap: 0x2a})
		if (r.err != nil) != (missing >= 0) {
			t.Fatalf("path %d, result %v", missing, r.err)
		}
		for path, n := range writes {
			if n < 200 {
				t.Fatalf("path %d: only %d register writes", path, n)
			}
		}
		if r.err == nil {
			if caps := binary.LittleEndian.Uint32(f.reg[0x2c:]) >> 15 & 0xfff; caps != 0xaaa {
				t.Fatalf("bad crystal trim %#x", caps)
			}
			for path := 1; path < 4; path++ {
				if r.rfRead8814(path, 0x1c) != r.rfRead8814(0, 0x1c) {
					t.Fatal("RCK1 was not copied")
				}
			}
		}
	}
}
