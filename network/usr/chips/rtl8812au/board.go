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
	cu                       board92C
	eu                       board92E
	fu                       board92F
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
	if r.chip.is92EF() {
		r.read32(R92C_EFUSE_CTRL) // prime the read latch before polling VALID
	}
	r.poll(R92C_EFUSE_CTRL, 4, R92C_EFUSE_CTRL_VALID, R92C_EFUSE_CTRL_VALID, 100*time.Millisecond)
	if (r.chip == rtl8192cu || r.chip.is92EF()) && r.err == nil {
		time.Sleep(50 * time.Microsecond)
	}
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
				if r.chip == rtl8188ftv || r.chip.is92EF() {
					continue // empty extended record, next byte is a new header
				}
				break
			}
			if r.chip == rtl8814 && ext&15 == 15 {
				break // this profile ends the map on an empty extended record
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
			} else if r.chip.is92EF() && r.err == nil {
				r.err = fmt.Errorf("%s: eFuse section %d exceeds the logical map", r.chip, section)
			}
			if r.err != nil {
				return nil
			}
		}
	}
	return image
}

func (r *registerIO) board() (b Board) {
	if r.chip == rtl8814 {
		var data Board8814AU
		data, r.err = Inspect8814AU(r.ctx, r.usb)
		return data.radioBoard()
	}
	b.chip = r.chip
	b.SysConfig = r.read32(R92C_SYS_CFG)
	if r.err != nil {
		return
	}
	if (b.SysConfig == 0 && r.chip != rtl8188ftv && !r.chip.is92EF()) || b.SysConfig == 0xffffffff {
		r.err = fmt.Errorf("%s: invalid SYS_CFG %#08x", r.chip, b.SysConfig)
		return
	}
	b.Cut = byte(b.SysConfig >> 12 & 15)
	if r.chip == rtl8812 {
		b.Cut++
	}
	boot := r.read8(0x0a)
	autoload := boot&0x20 != 0
	if r.err != nil {
		return
	}
	if (r.chip == rtl8188 || r.chip == rtl8188ftv || r.chip == rtl8192cu) && !autoload {
		r.err = fmt.Errorf("%s: factory eFuse autoload failed", r.chip)
		return
	}
	if r.chip.is92EF() {
		if b.SysConfig&R92C_SYS_CFG_TRP_VAUX_EN != 0 {
			r.err = fmt.Errorf("%s: unsupported prototype silicon", r.chip)
			return
		}
		if r.chip == rtl8192fu {
			r.update32(0x34, 0x300, 0) // select Wi-Fi eFuse on multifunction silicon
		} else {
			b.eu.bonded1T = r.read32(R92C_HPON_FSM)>>22&3 == 1
		}
	}
	if r.chip == rtl8192cu {
		if boot&0x10 != 0 || b.SysConfig&R92C_SYS_CFG_TRP_VAUX_EN != 0 {
			r.err = errors.New("RTL8192CU: this receiver requires production silicon with factory eFuse")
			return
		}
		if b.SysConfig&R92C_SYS_CFG_TYPE_92C != 0 {
			b.cu.bonded1T = (r.read32(R92C_HPON_FSM)>>22)&3 == 1
		}
	}
	if r.chip == rtl8188ftv {
		if boot&0x10 != 0 || b.SysConfig&(1<<23) != 0 {
			r.err = errors.New("RTL8188FTV: unsupported external EEPROM or prototype silicon")
			return
		}
		r.update32(0x34, 0x300, 0)  // select Wi-Fi eFuse bank
		if b.SysConfig>>18&3 == 1 { // SMIC foundry
			r.update32(0x34, 1<<11, 0)
		}
	}
	r.write8(R92C_EFUSE_ACCESS, R92C_EFUSE_ACCESS_ON)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_EFUSE_ACCESS, 0) })
	if r.chip.is92EF() {
		r.write16(R92C_SYS_ISO_CTRL, r.read16(R92C_SYS_ISO_CTRL)|1<<15)
	}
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
	} else if r.chip == rtl8188ftv {
		m = r.logicalMap(256, r.efuseByte)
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
	if r.chip == rtl8821 || r.chip == rtl8192fu {
		macOffset = 0x107
	} else if r.chip == rtl8192cu {
		macOffset = 0x16
	}
	b.MAC = net.HardwareAddr(bytes.Clone(m[macOffset : macOffset+6]))
	if b.MAC[0]&1 != 0 || bytes.Equal(b.MAC, make([]byte, 6)) {
		r.err = fmt.Errorf("%s: invalid factory MAC %s", r.chip, b.MAC)
		return
	}
	if r.chip == rtl8192cu {
		b.cu.boardType = m[0x79] >> 5
		b.cu.paBias = r.efuseByte(0x1fa)
		return
	}
	b.CrystalCap = m[0xb9]
	if r.chip.is92EF() {
		if r.chip == rtl8192fu {
			b.RFE = m[0xca] & 31
			for i, addr := range []int{0x1ec, 0x1ee, 0x1ea} {
				b.fu.trim[i] = r.efuseByte(addr)
			}
		}
		b.CrystalCap &= 63
		return
	}
	if b.CrystalCap == 0xff {
		b.CrystalCap = R12A_ROM_CRYSTALCAP_DEF
	}
	if r.chip == rtl8188 || r.chip == rtl8188ftv {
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
