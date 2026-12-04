package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Matches8822BU reports whether the USB ID is listed in the RTL8822BU profile.
func Matches8822BU(vid, pid uint16) bool { return slices.Contains(ids8822B[:], [2]uint16{vid, pid}) }

type Board struct {
	MAC                                             net.HardwareAddr
	Cut, ROM, RFE, CrystalCap, Thermal, ChannelPlan byte
}

func decodeEEPROM(physical []byte, size int) ([]byte, error) {
	logical := bytes.Repeat([]byte{0xff}, size)
	for len(physical) > 0 {
		h := physical[0]
		physical = physical[1:]
		if h == 0xff {
			break
		}
		block, mask := int(h>>4), h&15
		if h&31 == 15 {
			if len(physical) == 0 {
				return nil, errors.New("truncated extended eFuse header")
			}
			ext := physical[0]
			physical = physical[1:]
			if ext == 0xff {
				break
			}
			block, mask = int(ext&0xf0)>>1|int(h>>5), ext&15
		}
		for i := range 4 {
			if mask&(1<<i) != 0 {
				continue
			}
			offset := block*8 + i*2
			if len(physical) < 2 || offset+2 > len(logical) {
				return nil, fmt.Errorf("invalid eFuse word in block %d at word %d", block, i)
			}
			copy(logical[offset:offset+2], physical[:2])
			physical = physical[2:]
		}
	}
	return logical, nil
}

func (r *registers) efuse(layout factoryLayout) ([]byte, error) {
	bank := r.read(reg_ldo_efuse_ctrl+1, 1)
	if bank&3 != 0 {
		r.write(reg_ldo_efuse_ctrl+1, 1, bank&^3)
		if got := r.read(reg_ldo_efuse_ctrl+1, 1); r.err == nil && got&3 != 0 {
			return nil, errors.New("Wi-Fi eFuse bank unavailable")
		}
	}
	r.update(layout.voltageReg, 1, layout.voltageMask, 0) // the programming voltage must be off during reads
	ctrl := r.read(reg_efuse_ctrl, 4) &^ (1<<31 | 0x3ffff)
	raw := make([]byte, layout.physical)
	for addr := range raw {
		r.write(reg_efuse_ctrl, 4, ctrl|uint32(addr)<<8)
		raw[addr] = byte(r.poll(reg_efuse_ctrl, 4, 1<<31, 1<<31, 100*time.Millisecond))
		if r.err != nil {
			return nil, fmt.Errorf("reading eFuse byte %d: %w", addr, r.err)
		}
	}
	return raw, nil
}

type factoryMap struct {
	Board
	physical, logical  []byte
	btPower, sysConfig uint32
	boot               byte
}

type factoryLayout struct {
	name                 string
	chipID               uint32
	maxCut               byte
	testModeMask         uint32
	physical, logical    int
	protected, macOffset int
	voltageReg           uint16
	voltageMask          uint32
}

func readFactory(ctx context.Context, u *usr.USB, layout factoryLayout) (factoryMap, error) {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return factoryMap{}, fmt.Errorf("%s requires USB register access", layout.name)
	}
	r := registers{ctx: ctx, usb: u}
	id := r.read(reg_sys_cfg2, 1)
	cut := byte(r.read(reg_sys_cfg1+1, 1) >> 4)
	cfg := r.read(reg_sys_cfg1, 4)
	rom := byte(r.read(reg_sys_status1, 4) >> 28)
	if r.err != nil {
		return factoryMap{}, r.err
	}
	if id != layout.chipID || cfg&((1<<23)|layout.testModeMask) != 0 || cut > layout.maxCut || cut != byte(cfg>>12&15) {
		return factoryMap{}, fmt.Errorf("unsupported %s silicon (chip ID %#02x, SYS_CFG1 %#08x, cut %d)", layout.name, id, cfg, cut)
	}
	bt := r.read(reg_wl_bt_pwr_ctrl, 4)
	boot := r.read(reg_sys_eeprom_ctrl, 1)
	if r.err != nil {
		return factoryMap{}, r.err
	}
	if boot&0x10 != 0 {
		return factoryMap{}, fmt.Errorf("%s external EEPROM is unsupported", layout.name)
	}
	raw, err := r.efuse(layout)
	if err != nil {
		return factoryMap{}, err
	}
	logical, err := decodeEEPROM(raw[:len(raw)-layout.protected], layout.logical)
	if err != nil {
		return factoryMap{}, err
	}
	if binary.LittleEndian.Uint16(logical) != 0x8129 {
		return factoryMap{}, fmt.Errorf("%s eFuse has no valid factory signature", layout.name)
	}
	mac := logical[layout.macOffset : layout.macOffset+6]
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return factoryMap{}, fmt.Errorf("%s invalid factory address %s", layout.name, net.HardwareAddr(mac))
	}
	field := func(offset int, fallback byte) byte {
		if logical[offset] == 0xff {
			return fallback
		}
		return logical[offset]
	}
	board := Board{MAC: bytes.Clone(mac), Cut: cut, ROM: rom, RFE: field(0xca, 0), CrystalCap: field(0xb9, 0), Thermal: field(0xba, 0x12), ChannelPlan: logical[0xb8]}
	return factoryMap{Board: board, physical: raw, logical: logical, btPower: bt, sysConfig: cfg, boot: byte(boot)}, nil
}

// Inspect8822BU reads the silicon identity and the factory board settings before MAC power-up.
func Inspect8822BU(ctx context.Context, u *usr.USB) (Board, error) {
	f, err := readFactory(ctx, u, factoryLayout{name: "RTL8822BU", chipID: 0xa, maxCut: 5, physical: 1024, logical: 768, protected: 96, macOffset: 0x107, voltageReg: 0x37, voltageMask: 0x80})
	return f.Board, err
}
