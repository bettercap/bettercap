package mt76

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestMT7612BoardProbe(t *testing.T) {
	for _, test := range []struct {
		name    string
		asic    uint32
		primary uint16
		conf    uint16
		twoGHz  bool
		fiveGHz bool
	}{
		{"MT7632 combo", 0x76320044, 0x7632, 0x0022, true, true},
		{"dual band", 0x76120044, 0x7612, 0x0022, true, true},
		{"alternate chip ID", 0x76623022, 0, 0x1012, true, false},
		{"5 GHz board", 0x76120044, 0x7662, 0x2021, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var rom [512]byte
			binary.LittleEndian.PutUint16(rom[:], test.primary)
			binary.LittleEndian.PutUint16(rom[10:], 0x7662)
			binary.LittleEndian.PutUint16(rom[0x34:], test.conf)
			copy(rom[4:10], []byte{2, 1, 2, 3, 4, 5})
			words := 0
			u := &usr.USB{ControlIn: func(req uint8, val, off uint16, p []byte) error {
				if val != 0 || len(p) != 4 || off%4 != 0 {
					t.Fatalf("unexpected control request at %#x", off)
				}
				switch req {
				case MTW_READ_REGION_1:
					if off != MTW_ASIC_VER {
						t.Fatalf("unexpected register %#x", off)
					}
					binary.LittleEndian.PutUint32(p, test.asic)
				case MTW_EEPROM_READ:
					copy(p, rom[off:off+4])
					words++
				default:
					t.Fatalf("unexpected USB request %#x", req)
				}
				return nil
			}}
			b, err := ReadMT7612Board(u)
			wantID := test.primary
			if wantID == 0 {
				wantID = 0x7662
			}
			if err != nil || words != 4 || b.ASIC != uint16(test.asic>>16) || b.Revision != uint8(test.asic) ||
				b.EEPROMChip != wantID || b.MAC.String() != "02:01:02:03:04:05" ||
				b.Band2GHz != test.twoGHz || b.Band5GHz != test.fiveGHz ||
				b.RXPaths != int(test.conf&15) || b.TXPaths != int(test.conf>>4&15) {
				t.Fatalf("board %+v (read %d EEPROM words): %v", b, words, err)
			}
		})
	}
}

func TestMT7612ProbeErrors(t *testing.T) {
	wrongChip := &usr.USB{ControlIn: func(req uint8, _, _ uint16, p []byte) error {
		if req != MTW_READ_REGION_1 {
			t.Fatal("read EEPROM on unrelated silicon")
		}
		binary.LittleEndian.PutUint32(p, 0x76502000)
		return nil
	}}
	if _, err := ReadMT7612Board(wrongChip); err == nil {
		t.Fatal("accepted unrelated silicon")
	}
	disconnected := errors.New("device disconnected")
	removed := &usr.USB{ControlIn: func(req uint8, _, off uint16, p []byte) error {
		if req == MTW_READ_REGION_1 {
			binary.LittleEndian.PutUint32(p, 0x76120044)
			return nil
		}
		return disconnected
	}}
	if _, err := ReadMT7612Board(removed); !errors.Is(err, disconnected) {
		t.Fatalf("lost USB read error: %v", err)
	}
}
