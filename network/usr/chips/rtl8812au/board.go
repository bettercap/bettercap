package rtl8812au

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"time"
)

// Board holds factory settings used to select receive calibration and RF tables.
type Board struct {
	chip                     chip
	btCoexist                bool
	MAC                      net.HardwareAddr
	SysConfig                uint32
	Cut, CrystalCap, RFE     byte
	Amplifier2G, Amplifier5G Amplifiers
}

// Amplifiers describes external RF components across the board's two paths.
type Amplifiers struct {
	ExternalPA, ExternalLNA bool
	PAType, LNAType         byte
}

func (r *registerIO) efuseByte(addr int) byte {
	if r.err != nil {
		return 0
	}
	if addr >= R12A_EFUSE_MAX_LEN {
		r.err = fmt.Errorf("%s: truncated physical eFuse", r.chip)
		return 0
	}
	r.write8(R92C_EFUSE_CTRL+1, byte(addr))
	r.update8(R92C_EFUSE_CTRL+2, 3, byte(addr>>8))
	r.update8(R92C_EFUSE_CTRL+3, 0x80, 0)
	r.poll(R92C_EFUSE_CTRL, 4, R92C_EFUSE_CTRL_VALID, R92C_EFUSE_CTRL_VALID, 100*time.Millisecond)
	return byte(r.read32(R92C_EFUSE_CTRL))
}

func (r *registerIO) logicalMap(limit int, read func(int) byte) []byte {
	image := bytes.Repeat([]byte{0xff}, R12A_EFUSE_MAP_LEN)
	pos := 0
	next := func() byte {
		if r.err != nil {
			return 0
		}
		if pos >= limit {
			r.err = fmt.Errorf("%s: truncated physical eFuse at byte %d", r.chip, pos)
			return 0
		}
		v := read(pos)
		pos++
		return v
	}
	for pos < limit && r.err == nil {
		h := next()
		if h == 0xff {
			break
		}
		section, mask := int(h>>4), h&15
		if h&31 == 15 {
			ext := next()
			if ext == 0xff {
				break
			}
			section = int(ext&0xf0)>>1 | int(h>>5)
			mask = ext & 15
		}
		for i := range 4 {
			if mask&(1<<i) != 0 {
				continue
			}
			lo, hi := next(), next()
			off := section*8 + 2*i
			// A reserved section still consumes its physical words.
			if off+1 < len(image) {
				image[off], image[off+1] = lo, hi
			}
			if r.err != nil {
				return nil
			}
		}
	}
	return image
}

func (r *registerIO) board() (b Board) {
	b.chip = r.chip
	b.SysConfig = r.read32(R92C_SYS_CFG)
	if r.err != nil {
		return
	}
	if b.SysConfig == 0 || b.SysConfig == 0xffffffff {
		r.err = fmt.Errorf("%s: invalid SYS_CFG %#08x", r.chip, b.SysConfig)
		return
	}
	b.Cut = byte(b.SysConfig >> 12 & 15)
	if r.chip == rtl8812 {
		b.Cut++
	}
	autoload := r.read8(0x0a)&0x20 != 0
	if r.err != nil {
		return
	}
	if r.chip == rtl8188 && !autoload {
		r.err = errors.New("RTL8188EUS: factory eFuse autoload failed")
		return
	}
	r.write8(R92C_EFUSE_ACCESS, R92C_EFUSE_ACCESS_ON)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_EFUSE_ACCESS, 0) })
	en := r.read16(R92C_SYS_FUNC_EN)
	if en&R92C_SYS_FUNC_EN_ELDR == 0 {
		r.write16(R92C_SYS_FUNC_EN, en|R92C_SYS_FUNC_EN_ELDR)
	}
	const clocks = R92C_SYS_CLKR_ANA8M | R92C_SYS_CLKR_LOADER_EN
	if v := r.read16(R92C_SYS_CLKR); v&clocks != clocks {
		r.write16(R92C_SYS_CLKR, v|clocks)
	}
	var m []byte
	if r.chip == rtl8188 {
		r.powerOn()
		if r.err == nil {
			m = r.efuse8188()
		}
	} else {
		m = r.logicalMap(R12A_EFUSE_MAX_LEN, r.efuseByte)
	}
	if r.err != nil {
		return
	}
	macOffset := 0xd7
	if r.chip != rtl8812 && (m[0] != 0x29 || m[1] != 0x81) {
		r.err = fmt.Errorf("%s: invalid factory eFuse ID", r.chip)
		return
	}
	if r.chip == rtl8821 {
		macOffset = 0x107
	}
	b.MAC = net.HardwareAddr(bytes.Clone(m[macOffset : macOffset+6]))
	if b.MAC[0]&1 != 0 || bytes.Equal(b.MAC, make([]byte, 6)) {
		r.err = fmt.Errorf("%s: invalid factory MAC %s", r.chip, b.MAC)
		return
	}
	b.CrystalCap = m[0xb9]
	if b.CrystalCap == 0xff {
		b.CrystalCap = R12A_ROM_CRYSTALCAP_DEF
	}
	if r.chip == rtl8188 {
		b.CrystalCap &= 0x3f
		return
	}
	if r.chip == rtl8821 {
		b.btCoexist = r.read32(R92C_MULTI_FUNC_CTRL)&(1<<18) != 0
		b.Amplifier2G = singlePathAmps(m[0xbc], m[0xbd], 0x10)
		b.Amplifier5G = singlePathAmps(m[0xbc], m[0xbf], 1)
		return
	}
	b.Amplifier2G = amplifiers(m[0xbc], m[0xbd], 0x30)
	b.Amplifier5G = amplifiers(m[0xbc], m[0xbf], 0x03)
	b.RFE = b.frontEnd(m[0xca], autoload)
	return
}

func amplifiers(pa, lna, mask byte) (a Amplifiers) {
	a.ExternalPA = pa != 0xff && pa&mask == mask
	a.ExternalLNA = lna != 0xff && lna&0x88 == 0x88
	if a.ExternalPA {
		a.PAType = (lna>>6&1)<<2 | (lna >> 2 & 1)
	}
	if a.ExternalLNA {
		a.LNAType = (lna>>4&3)<<2 | (lna & 3)
	}
	return
}

func (b Board) frontEnd(option byte, autoload bool) byte {
	if !autoload || option == 0xff {
		return 0
	}
	a, g := b.Amplifier5G, b.Amplifier2G
	if option&0x80 == 0 {
		rfe := option & 0x3f
		if rfe == 4 && (a.ExternalLNA || a.ExternalPA || g.ExternalLNA || g.ExternalPA) {
			return 0
		}
		return rfe
	}
	switch {
	case !a.ExternalLNA:
		return 4
	case !a.ExternalPA:
		return 2
	case g.ExternalPA && g.ExternalLNA:
		return 3
	default:
		return 0
	}
}
