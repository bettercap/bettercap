package rtw88

type gain8821C struct {
	base, average       uint32
	averaged, sensitive bool
}

func (g *gain8821C) initialize(r *registers) {
	*g = gain8821C{base: r.read(0xaaa, 1) & 31}
	r.bb(0x19a8, 0xf0000000, 0xd)
	r.bb(0x944, 3<<28, 1)
	r.bb(0x8a4, 0xffff, 0x7f7f)
	r.bb(0x520, 1<<15, 0)
	r.bb(0x524, 1<<11, 1)
	g.level(r, false)
}

func (g *gain8821C) level(r *registers, sensitive bool) {
	threshold, ratio := uint32(7), g.base+2
	if sensitive {
		threshold, ratio = 3, g.base
	}
	r.bb(0xa08, 0x3f0000, threshold)
	r.bb(0xaa8, 0x1f0000, ratio)
	g.sensitive, g.averaged = sensitive, false
}

func (g *gain8821C) sample(r *registers) {
	ofdm := r.read(0xf48, 4) & 0xffff
	cck := r.read(0xa5c, 4) & 0xffff
	count := ofdm
	if r.read(0x808, 4)&(1<<28) != 0 {
		count += cck
	}
	r.bb(0x9a4, 1<<17, 1)
	r.bb(0x9a4, 1<<17, 0)
	r.bb(0xa2c, 1<<15, 0)
	r.bb(0xa2c, 1<<15, 1)
	r.bb(0xb58, 1, 1)
	r.bb(0xb58, 1, 0)
	old := int(r.read(0xc50, 4) & 0x7f)
	gain := old
	switch {
	case count > 5000:
		gain += 2
	case count > 4000:
		gain++
	case count < 2000:
		gain -= 2
	}
	gain = min(0x2a, max(0x1c, gain))
	if old != gain {
		r.bb(0xc50, 0x7f, uint32(gain))
	}
	if g.averaged {
		cck = (g.average*3 + cck) / 4
	}
	g.average, g.averaged = cck, true
	if cck < 500 && !g.sensitive {
		g.level(r, true)
	} else if cck > 1000 && g.sensitive {
		g.level(r, false)
	}
	r.write(reg_rxdma_agg_pg_th, 2, 0x100)
}
