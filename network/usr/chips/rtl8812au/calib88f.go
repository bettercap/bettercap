package rtl8812au

import (
	"errors"
	"time"
)

// 88F loops its own local oscillator back into the receiver during calibration.
// The three measurements use different RF mixer and baseband tone settings.
type iqTone88F struct {
	osc, mixer, gain, i, q, phaseI, phaseQ, trigger uint32
}

var tones88F = [...]iqTone88F{
	{0x20000, 0x7ff7, 0x5102a, 0x18008c1c, 0x38008c1c, 0x821403ff, 0x28160000, 0x00462911},
	{0x30000, 0xf1173, 0x5102a, 0x10008c1c, 0x30008c1c, 0x82160fff, 0x28160000, 0x00462911},
	{0x30000, 0xf7ff2, 0x51000, 0x30008c1c, 0x10008c1c, 0x82160000, 0x281613ff, 0x0046a911},
}

func (r *registerIO) tone88F(t iqTone88F) {
	r.update32(0xe28, 0xffffff00, 0)
	r.rf8188(0xef, r.readRF8188(0xef)|1<<19)
	r.rf8188(0x30, t.osc)
	r.rf8188(0x31, 0xf)
	r.rf8188(0x32, t.mixer)
	r.rf8188(0xdf, 0x980)
	r.rf8188(0x56, t.gain)
	r.update32(0xe28, 0xffffff00, 0x80800000)
	r.write32(0xe30, t.i)
	r.write32(0xe34, t.q)
	r.write32(0xe38, t.phaseI)
	r.write32(0xe3c, t.phaseQ)
	r.write32(0xe4c, t.trigger)
	r.write32(0xe48, 0xf9000000)
	r.write32(0xe48, 0xf8000000)
	r.delay(25 * time.Millisecond)
	r.update32(0xe28, 0xffffff00, 0)
	r.rf8188(0xdf, 0x180)
}

func (r *registerIO) sample88F() iq92C {
	var oscillator uint32
	for stage := range 2 {
		r.write32(0xe40, 0x01007c00)
		r.write32(0xe44, 0x01004800)
		r.tone88F(tones88F[stage])
		i, q := r.read32(0xe94)>>16&0x3ff, r.read32(0xe9c)>>16&0x3ff
		if r.read32(0xeac)&(1<<28) != 0 || i == 0 || i == 0x142 || q == 0x42 || r.err != nil {
			return iq92C{}
		}
		if stage == 0 {
			oscillator = r.readRF8188(0x08)
		} else {
			r.write32(0xe40, 0x80007c00|i<<16|q)
		}
	}
	r.tone88F(tones88F[2])
	r.rf8188(0x08, oscillator)
	status := r.read32(0xeac)
	x, y := int(r.read32(0xea4)>>16&0x3ff), int(status>>16&0x3ff)
	return iq92C{x, y, r.err == nil && status&(1<<27) == 0 && x != 0 && x != 0x132 && y != 0x36}
}

func (r *registerIO) receiveIQ88F() iq92C {
	regs := append([]uint16{}, adda92C[:]...)
	regs = append(regs, 0xc04, 0xc08, 0x874, 0x948, 0xe28, 0xe30, 0xe34, 0xe38, 0xe3c, 0xe40, 0xe44, 0xe4c, 0xc50)
	saved := make([]uint32, len(regs))
	for i, reg := range regs {
		saved[i] = r.read32(reg)
	}
	rfRegs := [...]byte{0x08, 0xb0, 0xef, 0x30, 0x31, 0x32, 0xdf, 0x56}
	var rfValues [len(rfRegs)]uint32
	for i, reg := range rfRegs {
		rfValues[i] = r.readRF8188(reg)
	}
	if r.err != nil {
		return iq92C{}
	}
	defer func() {
		r.cleanup(func(c *registerIO) { c.update32(0xe28, 0xffffff00, 0) })
		for i, reg := range rfRegs {
			r.cleanup(func(c *registerIO) { c.rf8188(reg, rfValues[i]) })
		}
		for i, reg := range regs {
			r.cleanup(func(c *registerIO) { c.write32(reg, saved[i]) })
		}
	}()
	for _, reg := range adda92C {
		r.write32(reg, 0x03c00014)
	}
	r.write32(0xc04, 0x03a05600)
	r.write32(0xc08, 0x000800e4)
	r.write32(0x874, 0x25204000)
	var previous [2]iq92C
	for i := range 3 {
		if r.err != nil {
			break
		}
		q := r.sample88F()
		for _, p := range previous {
			if stableIQ92C(p, q) {
				return q
			}
		}
		if i < len(previous) {
			previous[i] = q
		}
	}
	return iq92C{}
}

func (r *registerIO) calibrate88F() {
	channel := r.readRF8188(0x18)
	pause := r.read8(R92C_TXPAUSE)
	if r.err != nil {
		return
	}
	r.write8(R92C_TXPAUSE, 0xff)
	defer r.cleanup(func(c *registerIO) { c.write8(R92C_TXPAUSE, pause) })
	r.rf8188(0x18, channel|1<<15)
	for i := 0; r.err == nil && r.readRF8188(0x18)&(1<<15) != 0; i++ {
		if i >= 100 {
			r.err = errors.New("RTL8188FTV: oscillator calibration timed out")
			break
		}
		r.delay(10 * time.Millisecond)
	}
	r.cleanup(func(c *registerIO) { c.rf8188(0x18, channel) })
	q := r.receiveIQ88F()
	if q.valid {
		r.update32(0xc14, 0xffff, uint32(q.x|(q.y&63)<<10))
		r.update32(0xca0, 0xf0000000, uint32(q.y>>6)<<28)
	}
}
