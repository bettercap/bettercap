package rtl8812au

import "time"

type tableRow struct{ reg, value uint32 }

// The factory amplifier codes select different PHY, gain and RF programs even
// on boards with the same USB descriptor.
type tableSelector struct{ features, types uint32 }

func (b Board) selector() tableSelector {
	cut := (b.SysConfig >> 12) & 15
	if cut == 0 {
		cut = 15
	}
	s := tableSelector{features: cut<<24 | 4<<16 | 2<<8} // CE, USB
	g, a := b.Amplifier2G, b.Amplifier5G
	for i, present := range []bool{g.ExternalLNA, g.ExternalPA, a.ExternalLNA, a.ExternalPA} {
		if present {
			s.features |= 1 << i
		}
	}
	if b.btCoexist {
		s.features |= 1 << 4
	}
	s.types = uint32(g.LNAType) | uint32(g.PAType)<<8 | uint32(a.LNAType)<<16 | uint32(a.PAType)<<24
	return s
}

func (s tableSelector) matches(cond tableRow, high uint32) bool {
	cut := cond.reg & 0x0f000000
	required := cond.reg & 0x00ff0fff
	if cond.reg&0xf000 != 0 || (cut != 0 && s.features&0x0f000000 != cut) || s.features&required != required {
		return false
	}
	var mask uint32
	for i := range 4 {
		if required&(1<<i) != 0 {
			mask |= 0xff << (8 * i)
		}
	}
	return (s.types^cond.value)&mask == 0 && high&mask == 0
}

func (s tableSelector) apply(rows []tableRow, write func(uint16, uint32)) {
	walkTable(rows, s.matches, write)
}

func walkTable(rows []tableRow, matches func(tableRow, uint32) bool, write func(uint16, uint32)) {
	active, taken := true, false
	var cond tableRow
	for _, row := range rows {
		switch row.reg >> 28 {
		case 8, 9:
			cond = row // IF or ELSE IF, paired with the following condition
		case 4:
			active = !taken && matches(cond, row.value)
			taken = taken || active
		case 10:
			active = !taken
		case 11:
			active, taken = true, false
		default:
			if active {
				write(uint16(row.reg), row.value)
			}
		}
	}
}

func (r *registerIO) update32(reg uint16, mask, value uint32) {
	r.write32(reg, r.read32(reg)&^mask|value&mask)
}

func (r *registerIO) writeRF(path int, addr uint16, data uint32) {
	r.write32(0xc90+uint16(path)*0x200, uint32(addr&255)<<20|data&0xfffff)
}

// Both RF paths share the address latch. PI/SI readback and the 3-wire
// command port are per path. A non-C-cut chip needs CCA disabled for a read.
func (b Board) readRF(r *registerIO, path int, addr uint16) uint32 {
	if r.err != nil {
		return 0
	}
	if b.chip == rtl8812 && b.Cut != 2 && addr != 0 {
		old := r.read32(R12A_CCA_ON_SEC)
		if r.err != nil {
			return 0
		}
		r.write32(R12A_CCA_ON_SEC, old|8)
		defer r.cleanup(func(c *registerIO) { c.update32(R12A_CCA_ON_SEC, 8, old) })
	}
	readback := uint16(0xd08 + path*0x40)
	if r.read32(0xc00+uint16(path)*0x200)&4 != 0 {
		readback -= 4
	}
	r.update32(R12A_HSSI_PARAM2, 255, uint32(addr))
	if b.chip == rtl8821 || b.Cut == 2 {
		time.Sleep(20 * time.Microsecond)
	}
	return r.read32(readback) & 0xfffff
}

func (b Board) updateRF(r *registerIO, path int, addr uint16, mask, value uint32) {
	old := b.readRF(r, path, addr)
	r.writeRF(path, addr, old&^mask|value&mask)
}

func (b Board) configurePHY(r *registerIO) {
	r.update8(R92C_SYS_FUNC_EN, 0, 4)
	r.update8(R92C_SYS_FUNC_EN, 0, 3)
	r.write8(R92C_RF_CTRL, 7)
	r.write8(R12A_RF_B_CTRL, 7)
	s := b.selector()
	cfg := &chips[b.chip]
	s.apply(cfg.bb, r.write32)
	s.apply(cfg.agc, r.write32)
	cap := uint32(b.CrystalCap & 63)
	r.update32(R92C_APE_PLL_CTRL_EXT, 0xfff<<cfg.crystalShift, (cap|cap<<6)<<cfg.crystalShift)
	for path, table := range cfg.radios {
		s.apply(table, func(addr uint16, v uint32) {
			if r.err != nil {
				return
			}
			if addr == 0xffe {
				// A radio-settling delay in the Realtek program, outside the RF address space.
				select {
				case <-time.After(50 * time.Millisecond):
				case <-r.ctx.Done():
					r.err = r.ctx.Err()
				}
				return
			}
			r.writeRF(path, addr, v)
		})
	}
}
