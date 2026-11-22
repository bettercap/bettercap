package rtw89

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type romUSB struct {
	u      usr.USB
	mem    map[uint32]byte
	rf     [2][256]uint32
	fuse   []byte
	blocks []int
	hashes []string
	digest hash.Hash
	quota  int
	busy   []uint32
}

func (b *romUSB) get(addr uint32) uint32 {
	var v [4]byte
	for i := range v {
		v[i] = b.mem[addr+uint32(i)]
	}
	return binary.LittleEndian.Uint32(v[:])
}
func (b *romUSB) put(addr, value uint32) {
	for i := range 4 {
		b.mem[addr+uint32(i)] = byte(value >> (8 * i))
	}
}
func newROM(state uint32) *romUSB {
	b := &romUSB{mem: map[uint32]byte{}, fuse: bytes.Repeat([]byte{0xff}, 0x1800)}
	b.fuse[EF_FV_OFSET_BE_V1] = 0x2f
	b.put(R_BE_IC_PWR_STATE, field(B_BE_WLMAC_PWR_STE_MASK, state)|field(B_BE_WHOLE_SYS_PWR_STE_MASK, MAC_AX_SYS_ACT))
	b.put(R_BE_SYS_PW_CTRL, B_BE_RDY_SYSPWR)
	b.put(R_BE_FEN_RST_ENABLE, B_BE_CMAC0_FEN|B_BE_CMAC1_FEN)
	b.put(R_BE_SYS_WL_EFUSE_CTRL, B_BE_AUTOLOAD_SUS)
	b.put(R_BE_EFUSE_USB_MACADDR, 0x33221102)
	b.put(R_BE_EFUSE_USB_MACADDR+4, 0x5544)
	b.put(R_AX_WDE_INI_STATUS, WDE_MGN_INI_RDY)
	b.put(R_AX_PLE_INI_STATUS, PLE_MGN_INI_RDY)
	b.u.ControlIn = func(req byte, lo, hi uint16, p []byte) error {
		a := uint32(hi)<<16 | uint32(lo)
		for i := range p {
			p[i] = b.mem[a+uint32(i)]
		}
		return nil
	}
	b.u.ControlOut = func(req byte, lo, hi uint16, p []byte) error {
		a := uint32(hi)<<16 | uint32(lo)
		for i, v := range p {
			b.mem[a+uint32(i)] = v
		}
		v := b.get(a)
		for path := range 2 {
			if a == CR_BASE_BE+hwsiWrite[path] {
				b.rf[path][v&255] = unpack(B_HWSI_DATA_VAL, v)
			}
			if a == CR_BASE_BE+hwsiRead[path] && v&B_HWSI_ADD_RD != 0 {
				b.put(CR_BASE_BE+hwsiStatus[path], B_HWSI_VAL_RDONE|b.rf[path][unpack(B_HWSI_ADD_MASK, v)])
			}
		}
		switch a {
		case R_BE_H2CREG_CTRL:
			if v&B_BE_H2CREG_TRIGGER != 0 {
				part := unpack(RTW89_H2CREG_GET_FEATURE_PART_NUM, b.get(R_BE_H2CREG_DATA0))
				id := uint32(RTW89_FWCMD_C2HREG_FUNC_PHY_CAP)
				if part == 1 {
					id = RTW89_FWCMD_C2HREG_FUNC_PHY_CAP_PART1
				}
				b.put(R_BE_C2HREG_DATA0, 2<<16|id|4<<8)
				b.put(R_BE_C2HREG_CTRL, 1)
				b.put(a, 0)
			}
		case R_BE_WLLPS_CTRL:
			if v&B_BE_FORCE_LEAVE_LPS != 0 {
				b.put(R_BE_IC_PWR_STATE, b.get(R_BE_IC_PWR_STATE)&^B_BE_WLMAC_PWR_STE_MASK|field(B_BE_WLMAC_PWR_STE_MASK, MAC_AX_MAC_ON))
			}
		case R_BE_SYS_PW_CTRL:
			if flip := v & (B_BE_APFM_OFFMAC | B_BE_APFN_ONMAC); flip != 0 {
				b.busy = append(b.busy, flip)
				newState := uint32(MAC_AX_MAC_OFF)
				if flip == B_BE_APFN_ONMAC {
					newState = MAC_AX_MAC_ON
				}
				b.put(R_BE_IC_PWR_STATE, b.get(R_BE_IC_PWR_STATE)&^B_BE_WLMAC_PWR_STE_MASK|field(B_BE_WLMAC_PWR_STE_MASK, newState))
			}
			b.put(a, v&^(B_BE_APFM_OFFMAC|B_BE_APFN_ONMAC))
		case R_BE_HCI_OPT_CTRL:
			if v&B_BE_HCI_WLAN_IO_EN != 0 {
				v |= B_BE_HCI_WLAN_IO_ST
			} else {
				v &^= B_BE_HCI_WLAN_IO_ST
			}
			b.put(a, v)
		case R_AX_WLAN_XTAL_SI_CTRL:
			b.put(a, v&^B_AX_WL_XTAL_SI_CMD_POLL)
		case R_BE_EFUSE_CTRL:
			off := int(unpack(B_BE_EF_ADDR_MASK, v))
			if off+4 > len(b.fuse) || b.get(R_BE_EFUSE_CTRL_2_V1)&B_BE_EF_BURST == 0 {
				return errors.New("eFuse clock disabled or address out of range")
			}
			b.put(a, v|B_BE_EF_RDY)
			b.put(R_BE_EFUSE_CTRL_1_V1, binary.LittleEndian.Uint32(b.fuse[off:]))
		case R_BE_PLATFORM_ENABLE:
			if v&B_BE_WCPU_EN != 0 && v&B_BE_HOLD_AFTER_RESET == 0 && b.get(R_BE_WCPU_FW_CTRL)&B_BE_WLANCPU_FWDL_EN != 0 {
				b.put(R_BE_WCPU_FW_CTRL, b.get(R_BE_WCPU_FW_CTRL)|B_BE_H2C_PATH_RDY)
			}
		}
		return nil
	}
	return b
}

func (b *romUSB) bulk(ctx context.Context, p []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	ctrl := b.get(R_BE_WCPU_FW_CTRL)
	if b.get(R_BE_HCI_FC_CTRL)&B_BE_HCI_FC_CH12_EN == 0 || b.get(R_BE_HAXI_INIT_CFG1)&B_BE_DMA_MODE_MASK != field(B_BE_DMA_MODE_MASK, S_BE_DMA_MOD_USB) {
		return 0, errors.New("firmware queue not configured")
	}
	if b.quota == 0 {
		kind := binary.LittleEndian.Uint32(p) >> 24
		if kind != RTW89_CORE_RX_TYPE_H2C || ctrl&B_BE_H2C_PATH_RDY == 0 {
			return 0, errors.New("image header before ROM ready")
		}
		b.quota = 213
		if ctrl&B_BE_WLANCPU_FWDL_EN == 0 {
			b.quota = 19
		}
		b.digest = sha256.New()
		b.blocks = append(b.blocks, 0)
		b.put(R_BE_WCPU_FW_CTRL, ctrl|B_BE_DLFW_PATH_RDY)
	} else if ctrl&B_BE_DLFW_PATH_RDY == 0 || binary.LittleEndian.Uint32(p)>>24 != RTW89_CORE_RX_TYPE_FWDL {
		return 0, errors.New("misordered firmware section")
	}
	b.digest.Write(p)
	b.blocks[len(b.blocks)-1]++
	b.quota--
	if b.quota == 0 {
		b.hashes = append(b.hashes, fmt.Sprintf("%x", b.digest.Sum(nil)))
		if ctrl&B_BE_WLANCPU_FWDL_EN != 0 {
			ctrl &^= B_BE_WLANCPU_FWDL_EN
		} else {
			ctrl &^= B_BE_BBMCU0_FWDL_EN
		}
		if ctrl&(B_BE_WLANCPU_FWDL_EN|B_BE_BBMCU0_FWDL_EN) == 0 {
			ctrl |= field(B_BE_WCPU_FWDL_STATUS_MASK, 3)
		}
		b.put(R_BE_WCPU_FW_CTRL, ctrl&^B_BE_DLFW_PATH_RDY)
	}
	return len(p), nil
}

func TestColdAndWarmBoot(t *testing.T) {
	for _, state := range []uint32{MAC_AX_MAC_OFF, MAC_AX_MAC_ON, MAC_AX_MAC_LPS} {
		b := newROM(state)
		// Program four sparse words on RF page 1. The following page-2 record
		// uses the same offset, but belongs to a different calibration block.
		copy(b.fuse[4:], []byte{2, 1, 0x7e, 0x09, 0x29, 2, 1, 0x9d, 0x12, 0x66, 2, 1, 0xac, 0x81, 0x23, 0x83, 0x21, 4, 1, 0x9d, 0, 0, 0xff})
		b.fuse[PHYCAP_ADDR], b.fuse[paBiasOffsets[0]], b.fuse[padBiasOffsets[1]] = 0, 23, 42
		r := registers{ctx: context.Background(), u: &b.u}
		f, err := r.bootCheck(Board{Cut: 1}, b.bulk, false)
		if err != nil {
			t.Fatal(state, err)
		}
		if f.RFE != 0x12 || f.CrystalCap != 0x29 || f.Address.String() != "02:11:22:33:44:55" || !f.TrimValid || f.PATrim[0] != 23 || f.PADTrim[1] != 42 {
			t.Fatal(f)
		}
		if !slices.Equal(b.blocks, []int{213, 213, 19}) || !slices.Equal(b.hashes, []string{"47e5d832c6f0f1b6ec334b6da45e122552c5bd7c1d88abb39b75bc1de083810c", "47e5d832c6f0f1b6ec334b6da45e122552c5bd7c1d88abb39b75bc1de083810c", "bdf1e0fdb3bbf1e4f577ac3bf9394990540ce9d590b6b594fc1697c6dfa9fef0"}) {
			t.Fatal(b.blocks, b.hashes)
		}
		if b.mem[R_BE_SCOREBOARD+3] != MAC_AX_NOTIFY_PWR_MAJOR || b.get(R_BE_IC_PWR_STATE)&B_BE_WLMAC_PWR_STE_MASK != 0 {
			t.Fatal("radio stayed on", b.busy)
		}
	}
}

func TestBootFailures(t *testing.T) {
	b := newROM(MAC_AX_MAC_ON)
	r := registers{ctx: context.Background(), u: &b.u}
	_, err := r.bootCheck(Board{Cut: 2}, func(ctx context.Context, p []byte) (int, error) { return len(p) - 1, nil }, false)
	if !errors.Is(err, io.ErrShortWrite) || b.mem[R_BE_SCOREBOARD+3] != MAC_AX_NOTIFY_PWR_MAJOR {
		t.Fatal(err)
	}
	b.fuse[EFUSE_SB_CRYP_SEL_ADDR] = 0x80
	r.err = nil
	_, err = r.bootCheck(Board{Cut: 2}, func(context.Context, []byte) (int, error) {
		t.Fatal("download on unsupported signing selector")
		return 0, nil
	}, false)
	if err == nil || b.mem[R_BE_SCOREBOARD+3] != MAC_AX_NOTIFY_PWR_MAJOR {
		t.Fatal(err)
	}
	for _, status := range []uint32{4, 5, 6, 7} {
		r.err = nil
		b.put(R_BE_WCPU_FW_CTRL, field(B_BE_WCPU_FWDL_STATUS_MASK, status))
		r.firmwareReady(B_BE_WLANCPU_FWDL_EN)
		if r.err == nil {
			t.Fatal(status)
		}
	}
	if _, err = rfPage([]byte{0, 0, 0, 0, 2, 0, 0x0e, 42}); err == nil {
		t.Fatal("truncated factory data")
	}
}

func TestBulkPipesInDescriptorOrder(t *testing.T) {
	iface := func(n, alt byte) []byte { return []byte{9, 4, n, alt, 4, 0xff, 0, 0, 0} }
	ep := func(addr, kind byte) []byte { return []byte{7, 5, addr, kind, 0, 2, 0} }
	desc := bytes.Join([][]byte{iface(1, 0), ep(1, 2), iface(0, 0), ep(8, 2), ep(5, 2), ep(0x89, 3), ep(7, 2), ep(0x86, 2), ep(0x82, 2), iface(0, 1), ep(1, 2)}, nil)
	in, out, err := bulkPipes(desc, 0, 0)
	if err != nil || !slices.Equal(in, []int{6, 2}) || !slices.Equal(out, []int{8, 5, 7}) {
		t.Fatal(in, out, err)
	}
	if _, _, err = bulkPipes(desc[:len(desc)-1], 0, 0); err == nil {
		t.Fatal("truncated descriptor")
	}
}
