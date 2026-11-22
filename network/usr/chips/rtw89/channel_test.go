package rtw89

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func TestAllChannelGainAndMAC(t *testing.T) {
	fw, err := parseBundle(embeddedFW, 2)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := fw.phyTables(1, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	mem := map[uint32]uint32{}
	u := usr.USB{
		ControlIn: func(req byte, lo, hi uint16, b []byte) error {
			addr := uint32(hi)<<16 | uint32(lo)
			for i := range b {
				b[i] = byte(mem[addr] >> (8 * i))
			}
			return nil
		},
		ControlOut: func(req byte, lo, hi uint16, b []byte) error {
			addr := uint32(hi)<<16 | uint32(lo)
			var raw [4]byte
			copy(raw[:], b)
			mem[addr] = binary.LittleEndian.Uint32(raw[:])
			return nil
		},
	}
	r := registers{ctx: context.Background(), u: &u}
	s := radioState{gain: decodeGain(tables.gain), commands: firmwareCommands{r: &r}, factory: Factory{GainValid: true,
		Gain: [2][5]int8{{-123, -128, -1, 0, 127}, {1, 2, 64, 3, -4}}}}
	if len(channels) != 39 {
		t.Fatal(len(channels))
	}
	for split, want := range map[bool]string{false: "a086d322644882eb1f8188e34c332678fd852f6ddf5d3b9f48939245eb33edd1", true: "37deb87ec90387006c75794d6129d2bb8c6671a5067f7ace7992608536c61685"} {
		sum := sha256.New()
		for _, n := range channels {
			ch, err := channelFor(n)
			if err != nil {
				t.Fatal(err)
			}
			for phy := range 2 {
				clear(mem)
				r.macChannel(phy, ch)
				s.bbChannel(phy, ch, split)
				if r.err != nil {
					t.Fatal(r.err)
				}
				for _, addr := range slices.Sorted(maps.Keys(mem)) {
					var b [8]byte
					binary.LittleEndian.PutUint32(b[:], addr)
					binary.LittleEndian.PutUint32(b[4:], mem[addr])
					sum.Write(b[:])
				}
			}
		}
		if got := fmt.Sprintf("%x", sum.Sum(nil)); got != want {
			t.Fatal(split, got)
		}
	}
}
