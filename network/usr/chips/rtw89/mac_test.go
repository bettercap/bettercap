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

func macStatus(addr, v uint32) uint32 {
	switch addr {
	case R_AX_WDE_INI_STATUS, R_AX_PLE_INI_STATUS:
		return v | 3
	case R_BE_SS_CTRL:
		return v | B_BE_SS_INIT_DONE
	case R_BE_MLO_INIT_CTL:
		return v | B_BE_MLO_TABLE_INIT_DONE
	case R_BE_ADDR_CAM_CTRL, R_BE_ADDR_CAM_CTRL + RTW89_MAC_BE_BAND_REG_OFFSET:
		return v &^ B_BE_ADDR_CAM_CLR
	case R_BE_RESPBA_CAM_CTRL:
		return v &^ B_BE_BACAM_RST_MASK
	case R_BE_PTCL_TX_CTN_SEL:
		return v &^ B_BE_PTCL_BUSY
	case R_BE_PLE_BUFMGN_CTL:
		return v &^ B_BE_PLE_AVAL_UPD_REQ
	}
	return v
}

func TestOperationalMAC(t *testing.T) {
	for seed, want := range map[uint32]string{0: "1f638960d78bd6ab9cb62084b79f96235cdfb95d24872fe9b3a638426c4081e8", 57: "004761d587b8e1c54596362451c7e8b1dc82f43ed3c44f413037e84ab8723382"} {
		mem := map[uint32]byte{}
		cmd := sha256.New()
		u := usr.USB{
			ControlIn: func(req byte, lo, hi uint16, b []byte) error {
				addr := uint32(hi)<<16 | uint32(lo)
				var v uint32
				for i := range b {
					a := addr + uint32(i)
					n, ok := mem[a]
					if !ok {
						n = byte(seed * ((a ^ (a >> 8)) + 13))
					}
					v |= uint32(n) << (8 * i)
				}
				v = macStatus(addr, v)
				for i := range b {
					b[i] = byte(v >> (8 * i))
				}
				return nil
			},
			ControlOut: func(req byte, lo, hi uint16, b []byte) error {
				addr := uint32(hi)<<16 | uint32(lo)
				for i, n := range b {
					mem[addr+uint32(i)] = n
				}
				return nil
			},
		}
		r := registers{ctx: context.Background(), u: &u}
		h := firmwareCommands{r: &r, write: func(ctx context.Context, p []byte) (int, error) { cmd.Write(p); return len(p), nil }}
		h.initMAC(2)
		if r.err != nil {
			t.Fatal(r.err)
		}
		var dump []byte
		for _, a := range slices.Sorted(maps.Keys(mem)) {
			dump = binary.LittleEndian.AppendUint32(dump, a)
			dump = append(dump, mem[a])
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(dump)); len(mem) != 710 || got != want {
			t.Fatal(seed, len(mem), got)
		}
		if sum := fmt.Sprintf("%x", cmd.Sum(nil)); h.seq != 4 || sum != "0f88243220a78b11895f3dd6aa26d9a608b320aa5b17217fbcad73431cdf8b6b" {
			t.Fatal(h.seq, sum)
		}
	}
}

func TestFactoryPHYBoot(t *testing.T) {
	b := newROM(MAC_AX_MAC_ON)
	copy(b.fuse[4:], []byte{2, 1, 0x9d, 1, 0xff, 0xff})
	read := b.u.ControlIn
	b.u.ControlIn = func(req byte, lo, hi uint16, p []byte) error {
		if err := read(req, lo, hi, p); err != nil {
			return err
		}
		var v [4]byte
		copy(v[:], p)
		binary.LittleEndian.PutUint32(v[:], macStatus(uint32(hi)<<16|uint32(lo), binary.LittleEndian.Uint32(v[:])))
		copy(p, v[:])
		return nil
	}
	commands := 0
	out := func(ctx context.Context, p []byte) (int, error) {
		if len(b.hashes) < 3 {
			return b.bulk(ctx, p)
		}
		if seq := p[H2C_DESC_SIZE+3]; seq != byte(commands) {
			t.Fatalf("firmware command sequence %d, want %d", seq, commands)
		}
		commands++
		return len(p), nil
	}
	r := registers{ctx: context.Background(), u: &b.u}
	f, err := r.bootCheck(Board{Cut: 2}, out, true)
	if err != nil || f.RFE != 1 || commands != 14 || b.mem[R_BE_SCOREBOARD+3] != MAC_AX_NOTIFY_PWR_MAJOR {
		t.Fatal(f, commands, err)
	}
}
