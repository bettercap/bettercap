package rtl8812au

import "time"

// The EU measures the reference and the receiver in two passes through an
// internal loopback. Both RF mixers must be programmed even when measuring B.
func (b Board) iqTone92E(r *registerIO, path int, receiver bool) {
	r.write32(0xe28, 0)
	mixer, gain := uint32(0xf1173), uint32(0x511e0)
	i, q, trigger := uint32(0x8216031f), uint32(0x6816031f), uint32(0x0046a911)
	tone := uint16(0xe30 + 0x20*path)
	if receiver {
		mixer, gain = 0xf7ff2, 0x510e0
		i, q, trigger = 0x821608ff, 0x281608ff, 0x0046a891
		tone += 4
	}
	for chain := range 2 {
		b.writeRFSerial(r, chain, 0xef, 0x800a0)
		b.writeRFSerial(r, chain, 0x30, 0x30000)
		b.writeRFSerial(r, chain, 0x31, 15)
		b.writeRFSerial(r, chain, 0x32, mixer)
	}
	b.writeRFSerial(r, path, 0xdf, 0x980)
	b.writeRFSerial(r, path, 0x56, gain)
	r.write32(0xe28, 0x80800000)
	r.write32(0xe44, 0x01004800)
	for _, reg := range []uint16{0xe30, 0xe34, 0xe50, 0xe54} {
		v := uint32(0x38008c1c)
		if reg == tone {
			v = 0x18008c1c
		}
		r.write32(reg, v)
	}
	// Both receiver measurements use the PI controls in bank A. Only the
	// reference measurement selects its PI bank by the RF path.
	pi := uint16(0xe38)
	if !receiver {
		pi += uint16(32 * path)
		r.write32(0xe40, 0x01007c00)
	}
	r.write32(pi, i)
	r.write32(pi+4, q)
	r.write32(0xe4c, trigger)
	r.write32(0xe48, 0xf9000000+(uint32(path)<<24))
	r.write32(0xe48, 0xf8000000)
	r.delay(10 * time.Millisecond)
}

func (b Board) sample92E(r *registerIO, path int) iq92C {
	if r.err != nil {
		return iq92C{}
	}
	defer r.cleanup(func(c *registerIO) {
		c.write32(0xe28, 0)
		b.writeRFSerial(c, path, 0xdf, 0x180)
	})
	offset := uint16(32 * path)
	b.iqTone92E(r, path, false)
	flags := r.read32(0xeac)
	i, q := r.read32(0xe94+offset)>>16&1023, r.read32(0xe9c+offset)>>16&1023
	if r.err != nil || flags&(1<<(28+3*path)) != 0 || i == 0 || i == 0x142 || q == 0x42 {
		return iq92C{}
	}
	r.write32(0xe40, 0x80007c00|i<<16|q)
	b.iqTone92E(r, path, true)
	flags = r.read32(0xeac)
	x, y := int(r.read32(0xea4+offset)>>16&1023), int(r.read32(0xeac+offset)>>16&1023)
	return iq92C{x, y, r.err == nil && flags&(1<<(27+3*path)) == 0 && x != 0 && x != 0x132 && y != 0x36}
}

func (b Board) calibrate92E(r *registerIO) {
	// Pause the queues during LC calibration and leave the MAC closed while
	// changing the ADC routing. Restore each register on USB failure as well.
	pause := r.read8(R92C_TXPAUSE)
	channel := r.readRFSerial(0, 0x18)
	if r.err != nil {
		return
	}
	r.write8(R92C_TXPAUSE, 0xff)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_TXPAUSE, pause) })
	b.writeRFSerial(r, 0, 0x18, channel|1<<15)
	r.delay(100 * time.Millisecond)
	r.cleanup(func(c *registerIO) { b.writeRFSerial(c, 0, 0x18, channel) })
	// Disable beacon timing and GPIO antenna switching during loopback.
	for _, pin := range []struct {
		reg  uint16
		mask byte
	}{{0x550, 8}, {0x551, 8}, {R92C_GPIO_MUXCFG, 0x20}} {
		saved := r.read8(pin.reg)
		if r.err != nil {
			return
		}
		defer r.cleanup(func(c *registerIO) { c.write8(pin.reg, saved) })
		r.write8(pin.reg, saved&^pin.mask)
	}
	var chosen [2]iq92C
	b.measure92E(r, &chosen)
	for path, q := range chosen {
		if q.valid {
			r.applyRXIQ(path, q)
		}
	}
}

func (b Board) measure92E(r *registerIO, chosen *[2]iq92C) {
	regs := append([]uint16{}, adda92C[:]...)
	regs = append(regs, 0xa04, 0xc04, 0xc08, 0x874, 0x870, 0x860, 0x864, 0xe28, 0xe30, 0xe34, 0xe38, 0xe3c, 0xe40, 0xe44, 0xe4c, 0xe50, 0xe54, 0xe58, 0xe5c)
	saved := make([]uint32, len(regs))
	for i, reg := range regs {
		saved[i] = r.read32(reg)
	}
	// Save the write-enable register last so the LUT selector can be
	// restored after the active RF settings on both receive paths.
	rfRegs := [...]byte{0, 0x56, 0xdf, 0xef}
	var savedRF [2][len(rfRegs)]uint32
	for path := range 2 {
		for i, reg := range rfRegs {
			savedRF[path][i] = r.readRFSerial(path, reg)
		}
	}
	if r.err != nil {
		return
	}
	defer func() {
		r.cleanup(func(c *registerIO) { c.write32(0xe28, 0) })
		for path := range 2 {
			for i, reg := range rfRegs {
				r.cleanup(func(c *registerIO) { b.writeRFSerial(c, path, reg, savedRF[path][i]) })
			}
		}
		for i, reg := range regs {
			r.cleanup(func(c *registerIO) { c.write32(reg, saved[i]) })
		}
		for _, agc := range []uint16{0xc50, 0xc58} {
			r.cleanup(func(c *registerIO) {
				gain := c.read8(agc)
				if c.err == nil {
					c.write8(agc, 0x50)
					c.cleanup(func(restore *registerIO) { restore.write8(agc, gain) })
				}
			})
		}
	}()
	for _, reg := range adda92C {
		r.write32(reg, 0x0fc01616)
	}
	r.update32(0xa04, 0x0f000000, 0x0f000000)
	r.write32(0xc04, 0x03a05600)
	r.write32(0xc08, 0x000800e4)
	r.write32(0x874, 0x22208200)
	r.update32(0x870, 0x04000400, 0x04000400)
	r.update32(0x860, 0x400, 0x400)
	r.update32(0x864, 0x400, 0x400)
	for path := range 2 {
		if path == 1 {
			r.write32(0xe28, 0)
			b.writeRFSerial(r, 0, 0, 0x10000)
		}
		var prior [2]iq92C
		for n := 0; n < 3 && r.err == nil; n++ {
			measured := b.sample92E(r, path)
			if stableIQ92C(prior[0], measured) || stableIQ92C(prior[1], measured) {
				chosen[path] = measured
				break
			}
			if n < len(prior) {
				prior[n] = measured
			}
		}
	}
}
