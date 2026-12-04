package rtl8812au

import (
	"bytes"
	"encoding/binary"
	"iter"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (b Board) decode(buf []byte, ch int) iter.Seq[usr.Frame] {
	return func(yield func(usr.Frame) bool) {
		const descriptor = 24
		alignment := 8
		if b.chip == rtl8188 {
			alignment = 4
		}
		for len(buf) >= descriptor {
			flags := binary.LittleEndian.Uint32(buf)
			length := int(flags & 0x3fff) // includes four-byte FCS in monitor mode
			phyLen := int(flags>>16&15) * 8
			start := descriptor + phyLen + int(flags>>24&3)
			end := start + length
			if length == 0 || end > len(buf) {
				return
			}
			if b.chip == rtl8188ftv && flags&0xc000 != 0 {
				return // 88F discards the rest of a corrupt USB aggregation
			}
			report := buf[11]&0x10 != 0
			rate, short := buf[12]&0x7f, buf[16]&1 != 0
			if b.chip == rtl8188 {
				report = buf[13]&0xc0 != 0
				rate, short = buf[12]&0x3f, buf[13]&1 != 0
			}
			phyOffset := descriptor
			errorMask := uint32(0xc000)
			if b.chip.is92EF() {
				errorMask = 1 << 14 // ICV errors belong to the encrypted payload
			}
			if b.chip == rtl8192cu {
				report = false
				rate, short = buf[12]&0x3f, buf[13]&1 != 0
				phyOffset += int(flags >> 24 & 3)
				errorMask = 1 << 14 // FCS failure, ICV status belongs to the encrypted payload
			}
			if length >= 14 && flags&errorMask == 0 && !report {
				f := usr.Frame{MPDU: bytes.Clone(buf[start : end-4]), Freq: usr.ChannelFreq(ch), ShortPreamble: rate <= 3 && short}
				rates := [...]uint8{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}
				if int(rate) < len(rates) {
					f.Rate = rates[rate]
				}
				if flags&(1<<26) != 0 && phyLen >= 8 {
					phy := buf[phyOffset : phyOffset+phyLen]
					if b.chip == rtl8192fu {
						f.RSSI = b.signal92F(phy)
					} else if rate <= 3 {
						f.RSSI = b.cckRSSI(phy[5])
					} else {
						f.RSSI = int8(int(phy[4]>>1) - 110)
					}
					if b.chip == rtl8192cu {
						f.RSSI += 10 // rtlwifi receive signal offset
					}
				}
				if !yield(f) {
					return
				}
			}
			if b.chip == rtl8192cu {
				return // no USB aggregation on RTL8192CU
			}
			buf = buf[min((end+alignment-1)&^(alignment-1), len(buf)):]
		}
	}
}

func (b Board) cckRSSI(agc byte) int8 {
	if b.chip == rtl8192cu {
		base := [...]int8{16, -12, -26, -46}
		if b.cu.cckHigh {
			return base[(agc>>5)&3] - int8(2*(agc&31))
		}
		return base[agc>>6] - int8(agc&0x3e)
	}
	lna, vga := agc>>5, agc&31
	base := [...]int{20, 14, 10, -4, -16, -22, -38, -40}
	if b.chip == rtl8192eu {
		base = [...]int{15, 9, -10, -21, -23, -27, -43, -44}
		if b.eu.cckHigh {
			base = [...]int{24, 18, 13, -4, -11, -18, -31, -36}
		}
	} else if b.chip == rtl8188ftv {
		if lna&1 == 0 {
			return 0
		}
		base = [...]int{0, -6, 0, -20, 0, -32, 0, -46}
		if lna == 7 {
			vga = min(vga, 27)
		}
	} else if b.chip == rtl8188 {
		base = [...]int{29, 20, 12, 3, -6, -15, -24, -33}
		if b.Cut >= 8 {
			base = [...]int{17, -1, -13, -29, -32, -35, -38, -41}
		}
	} else if b.chip == rtl8814 {
		if lna != 2 && lna != 3 && lna != 5 && lna != 7 {
			return 0
		}
		base = [...]int{0, 0, -1, -8, 0, -28, 0, -38}
	} else if b.chip == rtl8821 {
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
		for f := range d.board.decode(buf[:n], *tuned) {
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
