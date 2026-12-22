package rtw88

import (
	"context"
	"time"
)

// The upstream unassociated monitor pins the gain index at 0x1c and adapts
// CCK packet detection using an exponentially smoothed false-alarm counter.
type detector struct {
	average                uint32
	initialized, sensitive bool
}

func (s *detector) sample(r *registers) {
	n := r.read(0xa5c, 4) & 0xffff
	r.bb(0x9a4, 1<<17, 1)
	r.bb(0x9a4, 1<<17, 0)
	r.bb(0xa2c, 1<<15, 0)
	r.bb(0xa2c, 1<<15, 1)
	r.bb(0xb58, 1, 1)
	r.bb(0xb58, 1, 0)
	if r.err != nil {
		return
	}
	if s.initialized {
		n = (3*s.average + n) / 4
	}
	s.average, s.initialized = n, true
	threshold := uint32(0)
	if n < 500 && !s.sensitive {
		threshold = 0x40
	}
	if n > 1000 && s.sensitive {
		threshold = 0x83
	}
	if threshold != 0 {
		r.write(0xa0a, 1, threshold)
		if r.err == nil {
			s.sensitive = threshold == 0x40
			s.initialized = false
		}
	}
}

func (d *driver) trackDetector(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	ticks := time.NewTicker(2 * time.Second)
	defer ticks.Stop()
	var detector detector
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
			if d.mu.TryLock() {
				if d.tuned.Load() != nil && ctx.Err() == nil {
					r := registers{ctx: ctx, usb: d.usb}
					detector.sample(&r)
					if r.err != nil {
						d.cancel()
					}
				}
				d.mu.Unlock()
			}
		}
	}
}
