package rtw89

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestPHYProgramming(t *testing.T) {
	fw, err := parseBundle(embeddedFW, 2)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := fw.phyTables(1, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables.bb) != 198 || len(tables.gain) != 804 || tables.radio[0].path != 1 || len(tables.radio[0].regs) != 1094 || tables.radio[1].path != 0 || len(tables.radio[1].regs) != 1096 || len(tables.nctl) != 1202 {
		t.Fatal("board table selection")
	}
	b := newROM(0)
	clear(b.mem)
	ops, cmds := 0, 0
	opHash, cmdHash := sha256.New(), sha256.New()
	b.u.ControlOut = func(req byte, lo, hi uint16, p []byte) error {
		addr := uint32(hi)<<16 | uint32(lo)
		opHash.Write(binary.LittleEndian.AppendUint32(nil, addr))
		opHash.Write(p)
		ops++
		for i, v := range p {
			b.mem[addr+uint32(i)] = v
		}
		return nil
	}
	r := registers{ctx: context.Background(), u: &b.u}
	h := firmwareCommands{r: &r, write: func(ctx context.Context, p []byte) (int, error) { cmdHash.Write(p); cmds++; return len(p), nil }}
	r.baseband(tables.bb, 0)
	r.baseband(tables.bb, 1)
	r.basebandPostInit()
	h.radioTables(&tables)
	r.nctl(tables.nctl)
	if r.err != nil {
		t.Fatal(r.err)
	}
	// Digest of the same register writes and H2C packets from the pinned Python driver.
	if sum := fmt.Sprintf("%x", opHash.Sum(nil)); ops != 3886 || sum != "b3ebd753507076f87cd1747ea5890cf2c94c66afa234729980557a179acdcf19" {
		t.Fatal(ops, sum)
	}
	if sum := fmt.Sprintf("%x", cmdHash.Sum(nil)); cmds != 2 || sum != "02db3a72f2a8ed23f3c65ee7719a905ab17130af26f41482091223ec73c1fefa" {
		t.Fatal(cmds, sum)
	}
	if _, err := fw.phyTables(255, 2, 0); err == nil {
		t.Fatal("missing front-end program")
	}
	for rfe, want := range map[byte]string{3: "f1f66e49241f1762c12a785fcdb72b620a7043c7a600da8ce979ca23cee492b2", 1: "e719952c24a51842fd0a808523bacbe010942451eed8636faf36a8827f514ce9", 2: "c194955c82fd90c20b918f9c38c0884d04479010c2685ad151fbb27d8b4c95cc", 4: "359c2fa3c138646d905aacbe01d9dc3d24d3708eb4903424dd9d100a8ec61e4b"} {
		v, err := fw.phyTables(rfe, 2, 0)
		if err != nil {
			t.Fatal(rfe, err)
		}
		var raw []byte
		for _, pair := range v.bb {
			raw = binary.LittleEndian.AppendUint32(raw, pair.addr)
			raw = binary.LittleEndian.AppendUint32(raw, pair.value)
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
			t.Fatal(rfe)
		}
	}
}
