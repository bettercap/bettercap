package rt73usb

import (
	"bytes"
	"encoding/binary"
	"iter"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const rxDescSize = 24

// decodeRX parses one rt73usb RX descriptor and returns its frame. The bulk
// transfer carries the descriptor followed by the received payload.
func decodeRX(buf []byte, freq int, lnaGain byte) (usr.Frame, bool) {
	if len(buf) < rxDescSize {
		return usr.Frame{}, false
	}
	w0 := binary.LittleEndian.Uint32(buf)
	w1 := binary.LittleEndian.Uint32(buf[4:])
	size := int(w0>>16) & 0xfff
	if size == 0 || rxDescSize+size > len(buf) {
		return usr.Frame{}, false
	}
	if w0&2 != 0 { // DROP
		return usr.Frame{}, false
	}
	p := buf[rxDescSize : rxDescSize+size]
	if len(p) > 4 {
		p = p[:len(p)-4]
	}
	if len(p) == 0 {
		return usr.Frame{}, false
	}
	f := usr.Frame{MPDU: bytes.Clone(p), Freq: freq, BadFCS: w0&0x40 != 0, RSSI: -128}
	agc := int(w1>>8&0x1f) * 2
	lna := w1 >> 13 & 3
	offset := int(lnaGain)
	switch lna {
	case 3:
		offset += 90
	case 2:
		offset += 74
	case 1:
		offset += 64
	default:
		offset = 0
	}
	if offset != 0 {
		f.RSSI = int8(agc - offset)
	}
	signal := int(w1 & 0xff)
	ofdm := w0&0x80 != 0
	if ofdm {
		// PLCP signal rates for 6..54 Mbit/s.
		rates := map[int]byte{0x0b: 6, 0x0f: 9, 0x0a: 12, 0x0e: 18, 0x09: 24, 0x0d: 36, 0x08: 48, 0x0c: 54}
		f.Rate = rates[signal]
	} else {
		if signal >= 10 {
			f.Rate = byte(signal / 10)
		}
	}
	return f, true
}

func decodeStream(transfer []byte, freq int, lnaGain byte) iter.Seq[usr.Frame] {
	return func(yield func(usr.Frame) bool) {
		for len(transfer) >= rxDescSize {
			if f, ok := decodeRX(transfer, freq, lnaGain); ok {
				if !yield(f) {
					return
				}
			}
			size := int(binary.LittleEndian.Uint32(transfer)>>16) & 0xfff
			next := (rxDescSize + size + 3) &^ 3
			if next <= rxDescSize || next >= len(transfer) {
				return
			}
			transfer = transfer[next:]
		}
	}
}

func (d *driver) receive(read bulkRead) {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, 32768)
	for {
		n, err := read(d.ctx, buf)
		if err != nil || d.ctx.Err() != nil {
			return
		}
		ch := d.tuned.Load()
		if ch == nil || n <= rxDescSize {
			continue
		}
		for f := range decodeStream(buf[:n], usr.ChannelFreq(*ch), 0) {
			select {
			case d.frames <- f:
			default:
			}
		}
	}
}
