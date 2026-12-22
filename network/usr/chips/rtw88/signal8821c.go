package rtw88

// RTL8821C has a single RF chain. Old CCK reports encode two gain indices
// instead of a power byte. The front-end switch selects the LNA gain table.
type cck8821C struct{ newAGC, btg bool }

func (c cck8821C) signal(p []byte) int8 {
	if len(p) < 2 {
		return -128
	}
	if p[0]&15 != 0 || c.newAGC {
		dbm := int(p[1]) - 110
		if p[0]&15 == 0 {
			dbm = int(p[1]) - 100
		}
		if dbm > 127 {
			return -128
		}
		return int8(dbm)
	}
	if len(p) < 15 {
		return -128
	}
	index := p[13]>>5 | (p[14]>>7)<<3
	vga := int8(p[13] & 31)
	if c.btg {
		gains := [...]int8{10, 6, 2, -2, -6, -10, -14, -17, -20, -24, -28, -31, -34, -37, -40, -44}
		return gains[index] - 2*vga
	}
	gains := [...]int8{22, 8, -6, -22, -31, -40, -46, -52}
	return gains[min(index, 7)] - 2*vga
}
