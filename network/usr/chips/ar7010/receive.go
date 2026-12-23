// SPDX-License-Identifier: ISC
// RX descriptor parsing matches the AR7010/AR9271 HTC receiver layout.
package ar7010

import (
	"bytes"
	"encoding/binary"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	transferSize = 16384
	rxStreamTag  = 0x4e00
	rxEndpoint   = 3
	rxStatusSize = 40
)

type rxStream struct {
	pending []byte
	padding int
}

func (s *rxStream) decode(chunk []byte, freq int, emit func(usr.Frame)) {
	owned := len(s.pending) != 0
	if owned {
		chunk = append(s.pending, chunk...)
		s.pending = nil
	}
	for len(chunk) > 0 {
		skip := min(s.padding, len(chunk))
		chunk = chunk[skip:]
		s.padding -= skip
		if len(chunk) < 4 {
			break
		}
		length := int(binary.LittleEndian.Uint16(chunk))
		if binary.LittleEndian.Uint16(chunk[2:]) != rxStreamTag || length < 8 || length > 2*transferSize {
			return
		}
		end := 4 + length
		if len(chunk) < end {
			break
		}
		if frame, ok := decodeRX(chunk[4:end], freq); ok {
			emit(frame)
		}
		chunk = chunk[end:]
		s.padding = (-length) & 3
	}
	if len(chunk) > 0 {
		if owned {
			s.pending = chunk
		} else {
			s.pending = bytes.Clone(chunk)
		}
	}
}

func decodeRX(wire []byte, freq int) (usr.Frame, bool) {
	ep, status, err := htcPayload(wire)
	if err != nil || ep != rxEndpoint || int(be.Uint16(wire[2:])) != len(wire)-8 || len(status) < rxStatusSize {
		return usr.Frame{}, false
	}
	data := status[rxStatusSize:]
	if int(be.Uint16(status[8:])) != len(data) || len(data) < 14 || status[10]&(0x01|0x02|0x04|0x40) != 0 || status[22] != 0 {
		return usr.Frame{}, false
	}
	if key := status[19]; key >= 128 && key != 0xff {
		return usr.Frame{}, false
	}
	mpdu := data[:len(data)-4]
	frameType := (mpdu[0] >> 2) & 3
	header := 24
	if frameType == 2 && mpdu[1]&3 == 3 {
		header += 6
	}
	if frameType == 2 && mpdu[0]&0x80 != 0 {
		header += 2
		if mpdu[1]&0x80 != 0 {
			header += 4
		}
	}
	if (frameType == 0 || frameType == 2) && len(mpdu) < header {
		return usr.Frame{}, false
	}
	if frameType == 2 && header%4 == 2 && len(mpdu) >= header+2 {
		b := make([]byte, len(mpdu)-2)
		copy(b, mpdu[:header])
		copy(b[header:], mpdu[header+2:])
		mpdu = b
	} else {
		mpdu = bytes.Clone(mpdu)
	}
	noise := int8(-95)
	signal := noise
	if rssi := int8(status[12]); rssi > 0 {
		signal += rssi
	}
	rate, short := legacyRate(status[20])
	return usr.Frame{MPDU: mpdu, Freq: freq, Noise: noise, RSSI: signal, Rate: rate, ShortPreamble: short}, true
}

func legacyRate(code byte) (byte, bool) {
	switch code {
	case 0x1b:
		return 2, false
	case 0x1a, 0x1e:
		return 4, code == 0x1e
	case 0x19, 0x1d:
		return 11, code == 0x1d
	case 0x18, 0x1c:
		return 22, code == 0x1c
	case 0xb:
		return 12, false
	case 0xf:
		return 18, false
	case 0xa:
		return 24, false
	case 0xe:
		return 36, false
	case 0x9:
		return 48, false
	case 0xd:
		return 72, false
	case 0x8:
		return 96, false
	case 0xc:
		return 108, false
	default:
		return 0, false
	}
}

func (d *driver) receive(read readPipe) {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, transferSize)
	var stream rxStream
	for {
		n, err := read.ReadContext(d.ctx, buf)
		if n > 0 {
			ch := d.tuned.Load()
			if ch != 0 {
				stream.decode(buf[:n], usr.ChannelFreq(int(ch)), func(f usr.Frame) {
					select {
					case d.frames <- f:
					default:
					}
				})
			}
		}
		if err != nil || d.ctx.Err() != nil {
			return
		}
	}
}
