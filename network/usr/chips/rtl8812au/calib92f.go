package rtl8812au

import "time"

func (b Board) externalPA92F() bool {
	switch b.RFE {
	case 7, 8, 9, 12:
		return true
	default:
		return false
	}
}

func (b Board) routeFrontEnd92F(r *registerIO) {
	if !b.externalPA92F() {
		return
	}
	r.update32(0x103c, 0x70000, 0x70000)
	r.update32(R92C_LEDCFG0, 0x6c00000, 0)
	r.update32(0x64, 3<<28, 3<<28)
	r.update32(0x1038, 0x600010, 0)
	r.update32(0x944, 0x81f, 0x1f)
	src, sel := uint32(0x22200), uint32(2<<12)
	if b.RFE == 7 {
		src, sel = 0x23200, 3<<12
	}
	for _, reg := range []uint16{0x930, 0x938} {
		r.update32(reg, 0xfffff, src)
	}
	for _, reg := range []uint16{0x934, 0x93c} {
		r.update32(reg, 0xf000, sel)
	}
	r.update32(0x968, 4, 0)
	if b.RFE == 7 {
		r.write32(0x920, 0x03000003)
	}
}

// An internal reference precedes each receive measurement. The four report
// registers belong to separate stages, even though the trigger is shared.
func (b Board) tone92F(r *registerIO, path int, rx bool) bool {
	if r.err != nil {
		return false
	}
	offset := uint16(32 * path)
	gain := uint32(0x27 + 0x40*path)
	piI, piQ, sweep := uint32(0x82160027), uint32(0x28160000), uint32(0x0086a911)
	tone := 0xe30 + int(offset)
	report := uint16(0xe98) + offset
	if rx {
		gain, piI, piQ, sweep = 0x1e0, 0x82170000, 0x28170000, 0x0046a8d1
		if path == 1 {
			sweep = 0x0046a911
		}
		tone += 4
		report += 16
	}
	r.update32(0xe28, 0xffffff00, 0)
	b.updateRF92F(r, path, 0xdf, 1<<1|1<<11, 1<<1|1<<11)
	b.writeRFSerial(r, path, 0x35, 0)
	b.updateRF92F(r, path, 0x56, 0x3ff, gain)
	r.update32(0xe28, 0xffffff00, 0x80800000)
	for _, reg := range []int{0xe30, 0xe34, 0xe50, 0xe54} {
		v := uint32(0x38008c1c)
		if reg == tone {
			v = 0x18008c1c
		}
		r.write32(uint16(reg), v)
	}
	r.write32(0xe38+offset, piI)
	r.write32(0xe3c+offset, piQ)
	if !rx {
		r.write32(0xe40, 0x01007c00)
	}
	r.write32(0xe44, 0x01004800)
	r.write32(0xe4c, sweep)
	r.write32(0xe48, 0xfa005800)
	r.write32(0xe48, 0xf8005800)
	r.delay(15 * time.Millisecond)
	for i := 0; i < 6 && r.err == nil; i++ {
		if r.read32(report) != 0 {
			return true
		}
		r.delay(5 * time.Millisecond)
	}
	return false
}

func (b Board) sample92F(r *registerIO, path int) iq92C {
	offset := uint16(32 * path)
	if !b.tone92F(r, path, false) {
		return iq92C{}
	}
	flags := r.read32(0xeac)
	i, q := r.read32(0xe94+offset)>>16&1023, r.read32(0xe9c+offset)>>16&1023
	if i == 0 || i == 0x142 || q == 0x42 || flags&(1<<(28+3*path)) != 0 {
		return iq92C{}
	}
	r.write32(0xe40, 0x80007c00|i<<16|q)
	if !b.tone92F(r, path, true) {
		return iq92C{}
	}
	flags = r.read32(0xeac)
	x, y := int(r.read32(0xea4+offset)>>16&1023), int(r.read32(0xeac+offset)>>16&1023)
	return iq92C{x, y, r.err == nil && x != 0 && x != 0x132 && y != 0x36 && flags&(1<<(27+3*path)) == 0}
}

func (b Board) measure92F(r *registerIO) (picked [2]iq92C) {
	regs := [...]uint16{
		0x87c, 0x88c, 0xd94, 0xe70, 0xc04, 0xc08, 0x874, 0x820, // ADC and antenna routing
		0x92c, 0x930, 0x938, 0x93c, // external front end
		0xe28, 0xe30, 0xe34, 0xe38, 0xe3c, 0xe40, 0xe44, 0xe4c,
		0xe50, 0xe54, 0xe58, 0xe5c, // loopback tone and phase controls
	}
	var saved [len(regs)]uint32
	for i, reg := range regs {
		saved[i] = r.read32(reg)
	}
	rfRegs := [...]byte{0, 0xdf, 0x35, 0x56}
	var rf [2][len(rfRegs)]uint32
	for path := range 2 {
		for i, reg := range rfRegs {
			rf[path][i] = r.readRFSerial(path, reg)
		}
	}
	if r.err != nil {
		return
	}
	defer func() {
		r.cleanup(func(c *registerIO) { c.update32(0xe28, 0xffffff00, 0) })
		for path := range 2 {
			for i, reg := range rfRegs {
				r.cleanup(func(c *registerIO) { b.writeRFSerial(c, path, reg, rf[path][i]) })
			}
		}
		for i, reg := range regs {
			r.cleanup(func(c *registerIO) { c.write32(reg, saved[i]) })
		}
		for _, reg := range []uint16{0xc50, 0xc58} {
			r.cleanup(func(c *registerIO) {
				g := c.read8(reg)
				if c.err == nil {
					c.write8(reg, 0x50)
					c.cleanup(func(c *registerIO) { c.write8(reg, g) })
				}
			})
		}
	}()
	r.update32(0x87c, 1<<31, 1<<31)
	if b.externalPA92F() {
		r.update32(0x930, 0xff0f, 0x7707)
		r.update32(0x938, 0xf00f0, 0x70070)
		r.update32(0x93c, 0xf000, 0x7000)
		r.update32(0x92c, 0x812000d, 0)
	}
	r.write32(0x88c, 0xccf000c0)
	r.write32(0xd94, 0x44ffbb44)
	r.write32(0xe70, 0x00400040)
	r.write32(0xc04, 0x6f005403)
	r.write32(0xc08, 0x000804e4)
	r.write32(0x874, 0x04203400)
	for path := range 2 {
		r.update32(0xe28, 0xffffff00, 0)
		b.writeRFSerial(r, 1-path, 0, 0x10000)
		b.writeRFSerial(r, path, 0, rf[path][0])
		mode := uint32(0x01000100)
		if path == 1 {
			mode = 0x01000000
		}
		r.write32(0x820, mode)
		var prev [2]iq92C
		for run := 0; run < 3 && r.err == nil; run++ {
			sample := b.sample92F(r, path)
			if stableIQ92C(prev[0], sample) || stableIQ92C(prev[1], sample) {
				picked[path] = sample
				break
			}
			if run < len(prev) {
				prev[run] = sample
			}
		}
	}
	return
}

func (b Board) calibrate92F(r *registerIO) {
	pause := r.read8(R92C_TXPAUSE)
	noise := r.read32(0xce4)
	channel := r.readRFSerial(0, 0x18)
	if r.err != nil {
		return
	}
	r.write8(R92C_TXPAUSE, 0xff)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_TXPAUSE, pause) })
	r.update32(0xce4, 3<<30, 0)
	b.writeRFSerial(r, 0, 0x18, channel|1<<15)
	for i := 0; i < 100 && r.err == nil; i++ {
		if r.readRFSerial(0, 0x18)&(1<<15) == 0 {
			break
		}
		r.delay(10 * time.Millisecond)
	}
	r.cleanup(func(c *registerIO) { b.writeRFSerial(c, 0, 0x18, channel) })
	r.cleanup(func(c *registerIO) { c.update32(0xce4, 3<<30, noise) })
	r.update32(0x800, 1<<25, 0)
	r.update32(0x800, 1<<25, 1<<25)
	picked := b.measure92F(r)
	for path, q := range picked {
		if q.valid {
			r.applyRXIQ(path, q)
		}
	}
	b.routeFrontEnd92F(r)
}
