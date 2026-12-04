package rtw88

// The CCK gain limits are six-bit fields split between three BB registers.
type cck8822C struct{ low, high int }

func (r *registers) cckBounds8822C() cck8822C {
	shared := r.read(0x1a98, 4)
	return cck8822C{
		low:  int((shared>>6&3)<<4 | r.read(0x1a70, 4)>>24&15),
		high: int((shared>>14&3)<<4 | r.read(0x1aa8, 4)>>16&15),
	}
}

func (c cck8822C) pathPower(raw, gain byte) int {
	power := int(int8(raw))
	g := int(gain & 63)
	if g < c.low {
		return power + 2*(c.low-g)
	}
	if g > c.high {
		return power - 2*(g-c.high)
	}
	return power
}

// Jaguar3 CCK reports carry a gain index for each path. OFDM reports
// carry the signed power directly. Frame.RSSI stores one dBm value.
func (c cck8822C) signal(p []byte) int8 {
	if len(p) < 3 {
		return -128
	}
	var best int
	switch p[0] & 15 {
	case 0:
		best = c.pathPower(p[1], p[2])
		if len(p) >= 20 {
			best = max(best, c.pathPower(p[16], p[19]))
		}
	case 1, 2, 3, 4, 5:
		best = int(max(int8(p[1]), int8(p[2])))
	default:
		return -128
	}
	return int8(min(127, max(-120, best-110)))
}
