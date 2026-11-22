package rtl8812au

import "time"

// Maintain the two initial gain registers using the false alarm count during
// the last measurement interval. The thresholds are for an unassociated radio.
func (r *registerIO) countAlarmsAC() int {
	alarms := int(r.read16(0xf48))
	if r.read32(R12A_OFDMCCK_EN)&(1<<28) != 0 {
		alarms += int(r.read16(0xa5c))
	}
	r.update32(0x9a4, 1<<17, 1<<17)
	r.update32(0x9a4, 1<<17, 0)
	r.update32(0xa2c, 1<<15, 0)
	r.update32(0xa2c, 1<<15, 1<<15)
	r.update32(0xb58, 1, 1)
	r.update32(0xb58, 1, 0)
	return alarms
}

func (r *registerIO) adjustGain() {
	gain := int(r.read32(0xc50) & 0x7f)
	var alarms, cck int
	if r.chip == rtl8188 || r.chip == rtl8188ftv {
		alarms, cck = r.countAlarms8188()
	} else {
		alarms = r.countAlarmsAC()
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
	next := gain
	switch {
	case alarms > 5000:
		next += 2 * step
	case alarms > 4000:
		next += step
	case alarms < 2000:
		next -= 2
	}
	next = max(minimum, min(next, 0x2a))
	if next != gain {
		r.update32(0xc50, 0x7f, uint32(next))
		if r.chip == rtl8812 {
			r.update32(0xe50, 0x7f, uint32(next))
		}
	}
}

func (d *driver) trackGain(done chan struct{}) {
	defer close(done)
	if d.chip == rtl8192cu || d.chip == rtl8192eu {
		return // these unassociated receivers use the factory gain program
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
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
				r.adjustGain()
			}
			d.mu.Unlock()
			if r.err != nil {
				d.cancel()
				return
			}
		}
	}
}
