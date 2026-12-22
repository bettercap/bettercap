package rtl8812au

import "time"

// RF paths C and D use a second register window on the four-chain silicon.
var rfWritePort8814 = [...]uint16{0xc90, 0xe90, 0x1890, 0x1a90}
var rfReadBase8814 = [...]uint16{0x2800, 0x2c00, 0x3800, 0x3c00}

func (b Board) program8814(rows []tableRow, write func(uint16, uint32)) {
	// The USB PHY profile uses cut/package selector 15. Zero in a table
	// selector is a wildcard, except for the exact-match RFE byte.
	const usbBoard = uint32(0x0f08f200)
	walkTable(rows, func(row tableRow, _ uint32) bool {
		for _, mask := range [...]uint32{0xf000000, 0xf000, 0xf00} {
			if row.reg&mask != 0 && (row.reg^usbBoard)&mask != 0 {
				return false
			}
		}
		return byte(row.reg) == b.RFE
	}, write)
}

func (r *registerIO) rfWrite8814(path int, reg uint16, v uint32) {
	r.write32(rfWritePort8814[path], uint32(reg&255)<<20|v&0xfffff)
}

func (r *registerIO) rfRead8814(path int, reg uint16) uint32 {
	return r.read32(rfReadBase8814[path]+reg*4) & 0xfffff
}

func (r *registerIO) phy8814(b Board) {
	if r.err != nil {
		return
	}
	r.update8(0x100, 0xc0, 0)
	b.program8814(macTable8814, func(reg uint16, v uint32) { r.write8(reg, byte(v)) })
	r.update8(0x02, 4, 4)
	r.update8(0x1002, 3, 3)
	r.write8(0x1f, 7)
	r.write16(0x20, 0x707)
	r.write8(0x76, 7)
	b.program8814(bbTable8814, r.write32)
	b.program8814(agcTable8814, r.write32)
	cap := uint32(b.CrystalCap & 63)
	r.update32(0x2c, 0xfff<<15, (cap|cap<<6)<<15)
	r.update32(0xa2c, 1<<18|1<<22, 0)
	r.update32(0xa04, 0xff000000, 0x45000000)
	for path, table := range [...][]tableRow{rfTableA8814, rfTableB8814, rfTableC8814, rfTableD8814} {
		var synth uint32
		b.program8814(table, func(reg uint16, v uint32) {
			if reg == 0xfe || reg == 0xffe {
				r.delay(50 * time.Millisecond)
				return
			}
			r.rfWrite8814(path, reg, v)
			if reg == 0x18 {
				synth = v
			}
		})
		// Check the saved synthesizer settings on every direct read window
		// before copying the reference oscillator trim from path A.
		r.poll(rfReadBase8814[path]+0x18*4, 4, 0xcff, synth&0xcff, 100*time.Millisecond)
		if r.err != nil {
			return
		}
	}
	rck := r.rfRead8814(0, 0x1c)
	for path := 1; path < 4; path++ {
		r.rfWrite8814(path, 0x1c, rck)
		r.poll(rfReadBase8814[path]+0x1c*4, 4, 0xfffff, rck, 100*time.Millisecond)
	}
}
