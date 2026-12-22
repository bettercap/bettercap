package rtw88

// The monitor always uses 20 MHz. Each receive-path count has its own fused
// power-detection byte and carrier-sense ratio in the same baseband registers.
type gain8822C struct {
	igi         int
	pd, cs      [2]uint32
	average     uint32
	level, lane int
}

func (g *gain8822C) initialize(r *registers) {
	*g = gain8822C{igi: int(r.read(0x1d70, 4) & 127), average: ^uint32(0), level: -1}
	if g.igi == 0 {
		g.igi = 0x20
	}
	r.write(0x1e80, 4, 0x55005500)
	pd, cs := r.read(0x1ac8, 4), r.read(0x1ad0, 4)
	for i := range 2 {
		g.pd[i] = pd >> (8 * i) & 255
		g.cs[i] = cs >> (5 * i) & 31
	}
	g.setLevel(r, 1)
}

func (g *gain8822C) setLevel(r *registers, level int) {
	lane := int(r.read(0x1a2c, 4) >> 17 & 3)
	if lane > 1 || level == g.level && lane == g.lane {
		return
	}
	cs := g.cs[lane]
	if cs == 0x1b || cs == 0x1d {
		cs++
	}
	r.bb(0x1ac8, 0xff<<(8*lane), g.pd[lane]+uint32(level*9))
	r.bb(0x1ad0, 31<<(5*lane), cs)
	g.level, g.lane, g.average = level, lane, ^uint32(0)
}

func (g *gain8822C) sample(r *registers) {
	syncs := r.read(0x2d20, 4)
	errors := r.read(0x2d08, 4)
	mcs := r.read(0x2d10, 4)
	count := (syncs & 0xffff) + (syncs >> 16) + (r.read(0x2d04, 4) >> 16) + (errors & 0xffff) + (errors >> 16) + (mcs & 0xffff) + (mcs >> 16) + (r.read(0x2d0c, 4) & 0xffff)
	cck := r.read(0x1a5c, 4) & 0xffff
	if r.read(0x1a14, 4)&0x300 == 0 {
		count += cck
	}
	for _, mask := range [...]uint32{0xc000, 0x3000} {
		r.bb(0x1a2c, mask, 0)
		r.bb(0x1a2c, mask, 2)
	}
	r.bb(0x1d2c, 1<<31, 0)
	r.bb(0x1eb4, 1<<25, 1)
	r.bb(0x1eb4, 1<<25, 0)
	r.bb(0x1d2c, 1<<31, 1)
	igi := g.igi
	switch {
	case count > 5000:
		igi += 2
	case count > 4000:
		igi++
	case count < 2000:
		igi -= 2
	}
	igi = max(0x1c, min(0x2a, igi))
	if igi != g.igi {
		r.bb(0x1d70, 127, uint32(igi))
		r.bb(0x1d70, 0x7f00, uint32(igi))
		g.igi = igi
	}
	if g.average == ^uint32(0) {
		g.average = cck
	} else {
		g.average = (3*g.average + cck) / 4
	}
	switch {
	case g.average > 1000:
		g.setLevel(r, 1)
	case g.average < 500:
		g.setLevel(r, 0)
	}
}
