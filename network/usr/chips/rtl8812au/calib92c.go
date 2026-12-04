package rtl8812au

import "time"

// The 92C receiver measures the I/Q imbalance using an internal loopback.
// Calibration temporarily reroutes the ADC, both antenna switches and the
// three-wire RF interface. Restore the board program before applying results.
var adda92C = [...]uint16{
	0x85c, 0xe6c, 0xe70, 0xe74, 0xe78, 0xe7c, 0xe80, 0xe84,
	0xe88, 0xe8c, 0xed0, 0xed4, 0xed8, 0xedc, 0xee0, 0xeec,
}

type iq92C struct {
	x, y  int
	valid bool
}

func (r *registerIO) sampleIQ92C(path int) iq92C {
	if path == 0 {
		r.write32(0xe48, 0xf9000000)
		r.write32(0xe48, 0xf8000000)
	} else {
		r.write32(0xe60, 2)
		r.write32(0xe60, 0)
	}
	r.delay(10 * time.Millisecond)
	status := r.read32(0xeac)
	offset := uint16(32 * path)
	measure := func(reg uint16) int { return int(r.read32(reg+offset) >> 16 & 0x3ff) }
	txX, txY := measure(0xe94), measure(0xe9c)
	x, y := measure(0xea4), measure(0xeac)
	valid := r.err == nil && status&(3<<(27+3*path)) == 0 && txX != 0 && txX != 0x142 && txY != 0x42 && x != 0 && x != 0x132 && y != 0x36
	return iq92C{x, y, valid}
}

func (r *registerIO) measureIQ92C(chains int) (samples [2]iq92C) {
	regs := append([]uint16{}, adda92C[:]...)
	regs = append(regs, 0x820, 0x828, 0xa04, 0xc04, 0xc08, 0x870, 0x874, 0x860, 0x864, 0xb68, 0xb6c, 0xe30, 0xe34, 0xe38, 0xe3c, 0xe40, 0xe44, 0xe4c)
	if chains == 2 {
		regs = append(regs, 0xe50, 0xe54, 0xe58, 0xe5c)
	}
	saved := make([]uint32, len(regs))
	for i, reg := range regs {
		saved[i] = r.read32(reg)
	}
	if r.err != nil {
		return
	}
	defer func() {
		r.cleanup(func(c *registerIO) { c.write32(0xe28, 0) })
		for i, reg := range regs {
			r.cleanup(func(c *registerIO) { c.write32(reg, saved[i]) })
		}
		for path := range chains {
			r.cleanup(func(c *registerIO) { c.rf92C(path, 0, 0x32ed3) })
		}
	}()
	for i, reg := range adda92C {
		val := uint32(0x04db25a4)
		if chains == 1 {
			val = 0x0bdb25a0
			if i == 0 {
				val = 0x0b1b25a0
			}
		}
		r.write32(reg, val)
	}
	r.update32(0x820, 1<<8, 1<<8)
	r.update32(0x828, 1<<8, 1<<8)
	r.update32(0xa04, 0x0f000000, 0x0f000000)
	r.write32(0xc04, 0x03a05600)
	r.write32(0xc08, 0x000800e4)
	r.write32(0x874, 0x22204000)
	r.update32(0x870, 0x04000400, 0x04000400)
	r.update32(0x860, 0x400, 0)
	r.update32(0x864, 0x400, 0)
	if chains == 2 {
		r.rf92C(0, 0, 0x10000)
		r.rf92C(1, 0, 0x10000)
	}
	r.write32(0xb68, 0x80000)
	if chains == 2 {
		r.write32(0xb6c, 0x80000)
	}
	r.write32(0xe28, 0x80800000)
	r.write32(0xe40, 0x01007c00)
	r.write32(0xe44, 0x01004800)
	r.write32(0xe30, 0x10008c1f)
	r.write32(0xe34, 0x10008c1f)
	r.write32(0xe38, 0x82140102)
	if chains == 1 {
		r.write32(0xe3c, 0x28160502)
	} else {
		r.write32(0xe3c, 0x28160202)
		r.write32(0xe50, 0x10008c22)
		r.write32(0xe54, 0x10008c22)
		r.write32(0xe58, 0x82140102)
		r.write32(0xe5c, 0x28160202)
	}
	r.write32(0xe4c, 0x001028d1)
	for path := range chains {
		if path != 0 {
			r.write32(0xe28, 0)
			r.rf92C(0, 0, 0x10000)
			r.write32(0xe28, 0x80800000)
			for _, reg := range adda92C {
				r.write32(reg, 0x0b1b25a4)
			}
		}
		for range 2 {
			samples[path] = r.sampleIQ92C(path)
			if samples[path].valid || r.err != nil {
				break
			}
		}
	}
	return
}

func stableIQ92C(a, b iq92C) bool {
	const tolerance = 5
	// Y is a signed ten-bit correction; 0x3ff and zero are adjacent.
	signed := func(y int) int { return (y ^ 0x200) - 0x200 }
	dx, dy := a.x-b.x, signed(a.y)-signed(b.y)
	return a.valid && b.valid && dx >= -tolerance && dx <= tolerance && dy >= -tolerance && dy <= tolerance
}

func (r *registerIO) applyRXIQ(path int, q iq92C) {
	r.update32(uint16(0xc14+8*path), 0xffff, uint32(q.x|(q.y&63)<<10))
	if path == 0 {
		r.update32(0xca0, 0xf0000000, uint32(q.y>>6)<<28)
	} else if r.chip == rtl8192fu {
		r.update32(0xca8, 0xf0, uint32(q.y>>6)<<4)
	} else {
		r.update32(0xc78, 0xf000, uint32(q.y>>6)<<12)
	}
}

func (b Board) calibrate92C(r *registerIO) {
	if r.err != nil {
		return
	}
	pause := r.read8(R92C_TXPAUSE)
	if r.err != nil {
		return
	}
	r.write8(R92C_TXPAUSE, 0xff)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_TXPAUSE, pause) })
	chains := b.chains92C()
	if b.cu.bonded1T {
		chains = 1
	} // only path A has a loopback tone source
	var previous [2]iq92C
	var applied [2]bool
	for run := 0; run < 3 && r.err == nil; run++ {
		current := r.measureIQ92C(chains)
		for path := range chains {
			q := current[path]
			if applied[path] || !stableIQ92C(previous[path], q) {
				continue
			}
			r.applyRXIQ(path, q)
			applied[path] = true
		}
		if applied[0] && (chains == 1 || applied[1]) {
			break
		}
		previous = current
	}
	// Unstable measurements leave the baseline I/Q settings in place.
	r.rf92C(0, 0x18, b.cu.channelRF[0]|R92C_RF_CHNLBW_LCSTART)
	r.delay(100 * time.Millisecond)
}
