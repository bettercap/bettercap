package rtl8812au

import "time"

// Maintain the two initial gain registers using the false alarm count during
// the last measurement interval. The thresholds are for an unassociated radio.
func (r *registerIO) countAlarmsAC() (int, int) {
	alarms := int(r.read16(0xf48))
	cck := 0
	cckEnabled := r.read32(R12A_OFDMCCK_EN)&(1<<28) != 0
	if cckEnabled || r.chip == rtl8814 {
		cck = int(r.read16(0xa5c))
	}
	if cckEnabled {
		alarms += cck
	}
	r.update32(0x9a4, 1<<17, 1<<17)
	r.update32(0x9a4, 1<<17, 0)
	r.update32(0xa2c, 1<<15, 0)
	r.update32(0xa2c, 1<<15, 1<<15)
	r.update32(0xb58, 1, 1)
	r.update32(0xb58, 1, 0)
	return alarms, cck
}

func (r *registerIO) adjustGain() {
	gain := int(r.read32(0xc50) & 0x7f)
	var alarms, cck int
	if r.chip == rtl8188 || r.chip == rtl8188ftv {
		alarms, cck = r.countAlarms8188()
	} else {
		alarms, _ = r.countAlarmsAC()
	}
	minimum, step := 0x1c, 1
	if r.chip == rtl8188ftv {
		minimum, step = 0x1e, 2
		threshold := byte(0x40)
		if cck > 1000 {
			threshold = 0x83
		}
		r.write8(0xa0a, threshold)
		r.update32(0xc4c, 0xff00ff, 0x3e0046)
	}
	next := unassociatedGain(gain, alarms, minimum, step)
	if next != gain {
		r.update32(0xc50, 0x7f, uint32(next))
		if r.chip == rtl8812 {
			r.update32(0xe50, 0x7f, uint32(next))
		}
	}
}

func unassociatedGain(gain, alarms, minimum, step int) int {
	switch {
	case alarms > 5000:
		gain += 2 * step
	case alarms > 4000:
		gain += step
	case alarms < 2000:
		gain -= 2
	}
	return max(minimum, min(gain, 0x2a))
}

func (r *registerIO) adjustGain8814(average int) int {
	gain := int(r.read32(0xc50) & 127)
	total, cck := r.countAlarmsAC()
	next := unassociatedGain(gain, total, 0x1c, 1)
	if next != gain {
		for _, reg := range [...]uint16{0xc50, 0xe50, 0x1850, 0x1a50} {
			r.update32(reg, 127, uint32(next))
		}
	}
	if average < 0 {
		average = cck
	} else {
		average = (average*3 + cck) / 4
	}
	level := r.read8(0xa0a)
	if average > 1000 && level != 0x83 {
		r.write8(0xa0a, 0x83)
		average = -1
	} else if average < 500 && level != 0x40 {
		r.write8(0xa0a, 0x40)
		average = -1
	}
	l2h := max(next+8, 48)
	r.update32(0x8a4, 0xffff, uint32(l2h)|uint32(l2h-8)<<8)
	return average
}

func (d *driver) trackGain(done chan struct{}) {
	defer close(done)
	if d.chip == rtl8192cu || d.chip.is92EF() {
		return // these unassociated receivers use the factory gain program
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	cckAverage := -1
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-tick.C:
			// Defer maintenance to the next interval if tuning or closing.
			if !d.mu.TryLock() {
				continue
			}
			r := registerIO{ctx: d.ctx, usb: d.usb, chip: d.chip}
			if d.tuned.Load() != nil {
				if d.chip == rtl8814 {
					cckAverage = r.adjustGain8814(cckAverage)
				} else {
					r.adjustGain()
				}
			}
			d.mu.Unlock()
			if r.err != nil {
				d.cancel()
				return
			}
		}
	}
}
