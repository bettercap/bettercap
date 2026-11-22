package rtl8812au

import (
	"bytes"
	"encoding/binary"
	"iter"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (c chip) decode(buf []byte, ch int) iter.Seq[usr.Frame] {
	return func(yield func(usr.Frame) bool) {
		const descriptor = 24
		for len(buf) >= descriptor {
			flags := binary.LittleEndian.Uint32(buf)
			length := int(flags & 0x3fff) // includes four-byte FCS in monitor mode
			phyLen := int(flags>>16&15) * 8
			start := descriptor + phyLen + int(flags>>24&3)
			end := start + length
			if length == 0 || end > len(buf) {
				return
			}
			report := buf[11]&0x10 != 0
			if length >= 14 && flags&0xc000 == 0 && !report {
				rate := buf[12] & 0x7f
				f := usr.Frame{MPDU: bytes.Clone(buf[start : end-4]), Freq: usr.ChannelFreq(ch), ShortPreamble: rate <= 3 && buf[16]&1 != 0}
				rates := [...]uint8{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}
				if int(rate) < len(rates) {
					f.Rate = rates[rate]
				}
				if flags&(1<<26) != 0 && phyLen >= 8 {
					phy := buf[descriptor : descriptor+phyLen]
					if rate <= 3 {
						f.RSSI = c.cckRSSI(phy[5])
					} else {
						f.RSSI = int8(int(phy[4]>>1) - 110)
					}
				}
				if !yield(f) {
					return
				}
			}
			buf = buf[min((end+7)&^7, len(buf)):]
		}
	}
}

func (c chip) cckRSSI(agc byte) int8 {
	lna, vga := agc>>5, agc&31
	base := [...]int{20, 14, 10, -4, -16, -22, -38, -40}
	if c == rtl8821 {
		if lna == 3 || lna > 5 {
			return 0
		}
		base = [...]int{15, -1, -17, 0, -30, -38, 0, 0}
	} else if lna == 7 {
		vga = min(vga, 27)
	}
	return int8(base[lna] - 2*int(vga))
}

const rxBufferSize = 65536

func (d *driver) receive(read bulkRead, tuned *int) {
	defer close(d.done)
	defer close(d.frames)
	gainDone := make(chan struct{})
	go d.trackGain(gainDone)
	defer func() { d.cancel(); <-gainDone }()
	buf := make([]byte, rxBufferSize)
	for ; ; tuned = d.tuned.Load() {
		n, err := read(d.ctx, buf)
		if err != nil || d.ctx.Err() != nil {
			return
		}
		if tuned == nil || tuned != d.tuned.Load() || n < 0 || n > len(buf) {
			continue
		}
		for f := range d.chip.decode(buf[:n], *tuned) {
			if tuned != d.tuned.Load() {
				break
			}
			select {
			case d.frames <- f:
			case <-d.ctx.Done():
				return
			}
		}
	}
}
