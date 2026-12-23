package run

import (
	"encoding/binary"
	"testing"
)

func TestB4IncClampsNibbles(t *testing.T) {
	if got := b4inc(0x76543210, 3); got != 0xa9876543 {
		t.Fatalf("b4inc(+3)=%#x", got)
	}
	if got := b4inc(0x01234560, -2); got != 0x00012340 {
		t.Fatalf("b4inc(-2)=%#x", got)
	}
	if got := b4inc(0x0000000f, 2); got != 0x2222222f {
		t.Fatalf("b4inc clamp high=%#x", got)
	}
	if got := b4inc(0, -20); got != 0 {
		t.Fatalf("b4inc clamp low=%#x", got)
	}
	if got := b4inc(0, 20); got != 0xffffffff {
		t.Fatalf("b4inc clamp max=%#x", got)
	}
}

func TestEEPROMDeltaPowerCompensation(t *testing.T) {
	e := emulate5370(t)
	e.regs[rt2860ASICVerID] = 0x30700502
	put := func(addr, v uint16) { binary.LittleEndian.PutUint16(e.rom[2*addr:], v) }
	// 2GHz +3 (valid + positive), 5GHz -2 (valid + negative).
	put(RT2860_EEPROM_DELTAPWR, 0x82c3)
	table := [5]uint32{0x76543210, 0x01234560, 0x00000000, 0xffffffff, 0x11111111}
	for i, word := range table {
		put(uint16(RT2860_EEPROM_RPWR)+uint16(i*2), uint16(word))
		put(uint16(RT2860_EEPROM_RPWR)+uint16(i*2+1), uint16(word>>16))
	}
	d := &Driver{}
	if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
		t.Fatal(err)
	}
	if d.delta2ghz != 3 || d.delta5ghz != -2 {
		t.Fatalf("deltas %d/%d", d.delta2ghz, d.delta5ghz)
	}
	want2g := [5]uint32{0xa9876543, 0x34567893, 0x33333333, 0xffffffff, 0x44444444}
	want5g := [5]uint32{0x54321000, 0x00012340, 0x00000000, 0xdddddddd, 0x00000000}
	for i := range table {
		if d.txpow20[i] != table[i] || d.txpow40mhz2g[i] != want2g[i] || d.txpow40mhz5g[i] != want5g[i] {
			t.Fatalf("ridx %d 20=%#x 2g=%#x want %#x 5g=%#x want %#x",
				i, d.txpow20[i], d.txpow40mhz2g[i], want2g[i], d.txpow40mhz5g[i], want5g[i])
		}
	}
}

func TestEEPROMDeltaPowerInvalidAndZero(t *testing.T) {
	for _, tc := range []struct {
		word         uint16
		want2, want5 int8
	}{
		{0xffff, 0, 0}, // erased
		{0x0000, 0, 0}, // invalid (bit 7 clear)
		{0x81c1, 1, -1},
		{0x80c7, 7, 0},
	} {
		e := emulate5370(t)
		e.regs[rt2860ASICVerID] = 0x30700502
		binary.LittleEndian.PutUint16(e.rom[2*RT2860_EEPROM_DELTAPWR:], tc.word)
		d := &Driver{}
		if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
			t.Fatal(err)
		}
		if d.delta2ghz != tc.want2 || d.delta5ghz != tc.want5 {
			t.Fatalf("word %#x deltas %d/%d want %d/%d", tc.word, d.delta2ghz, d.delta5ghz, tc.want2, tc.want5)
		}
	}
}
