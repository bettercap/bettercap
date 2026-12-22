// SPDX-License-Identifier: GPL-2.0-or-later
package rt2500usb

import (
	"bytes"
	"encoding/binary"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const frameSize = 2432
const descSize = 16

func (d *driver) receive(read bulkRead) {
	defer close(d.done)
	defer close(d.frames)
	// Round up to a full USB packet so the last 64-byte transaction always fits.
	buf := make([]byte, (frameSize+descSize+63)&^63)
	for d.ctx.Err() == nil {
		tuned := d.tuned.Load()
		n, err := read(d.ctx, buf)
		if err != nil {
			return
		}
		if tuned == nil || tuned != d.tuned.Load() || n < descSize || n > len(buf) {
			continue
		}
		frame, ok := decode(buf[:n], *tuned, d.board.offset)
		if !ok {
			continue
		}
		select {
		case d.frames <- frame:
		case <-d.ctx.Done():
			return
		}
	}
}

func decode(buf []byte, channel int, offset byte) (usr.Frame, bool) {
	if len(buf) < descSize {
		return usr.Frame{}, false
	}
	at := len(buf) - descSize
	flags := binary.LittleEndian.Uint32(buf[at:])
	n := int((flags & RXD_W0_DATABYTE_COUNT) >> 16)
	// DATABYTE_COUNT includes FCS. USB alignment bytes are between FCS and RXD.
	if n < 10+4 || n > at || n > frameSize || flags&(RXD_W0_CRC_ERROR|RXD_W0_PHYSICAL_ERROR) != 0 {
		return usr.Frame{}, false
	}
	signal, plcp := buf[at+4], buf[at+5]
	var rate byte
	if flags&RXD_W0_OFDM != 0 {
		rate = [16]byte{8: 96, 9: 48, 10: 24, 11: 12, 12: 108, 13: 72, 14: 36, 15: 18}[plcp&15]
	} else {
		switch plcp {
		case 10, 20, 55, 110:
			rate = plcp / 5
		}
	}
	return usr.Frame{MPDU: bytes.Clone(buf[:n-4]), Freq: usr.ChannelFreq(channel), RSSI: int8(max(-128, min(127, int(signal)-int(offset)))), Rate: rate}, true
}
