// SPDX-License-Identifier: BSD-3-Clause
// RX descriptor parsing follows Linux rtw89/core.c (v1 AX descriptor used by
// RTL8852A/B) and rtw89/usb.c receive aggregation.
package rtl8852

import (
	"bytes"
	"encoding/binary"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	rxDescShortSize = 16
	rxDescLongSize  = 32
	rxPktTypeWiFi   = 0
	rxFcsSize       = 4
)

// legacyRates maps the RTL8852 legacy hardware rate index to 500 Kbit/s
// radiotap units. Indexes 0..3 are CCK, 4..11 are OFDM.
var legacyRates = [...]byte{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}

// decodeRX parses one RTL8852AX receive record. The caller owns the buffer;
// returned MPDUs are copied and never include the four-byte FCS.
func decodeRX(data []byte, freq int) (usr.Frame, bool) {
	if len(data) < rxDescShortSize {
		return usr.Frame{}, false
	}
	le := binary.LittleEndian
	w0 := le.Uint32(data)
	w1 := le.Uint32(data[4:])
	w3 := le.Uint32(data[12:])

	pktLen := int(w0 & 0x3fff)
	pktType := int((w0 >> 24) & 0xf)
	if pktType != rxPktTypeWiFi || pktLen <= rxFcsSize {
		return usr.Frame{}, false
	}
	long := w0&(1<<31) != 0
	descLen := rxDescShortSize
	if long {
		if len(data) < rxDescLongSize {
			return usr.Frame{}, false
		}
		descLen = rxDescLongSize
	}
	shiftLen := int((w0>>14)&3) * 2
	drvInfoLen := int((w0>>28)&7) * 8
	offset := descLen + shiftLen + drvInfoLen
	end := offset + pktLen
	if offset < descLen || end > len(data) {
		return usr.Frame{}, false
	}

	mpdu := data[offset : end-rxFcsSize]
	if len(mpdu) == 0 {
		return usr.Frame{}, false
	}
	frame := usr.Frame{
		MPDU:   bytes.Clone(mpdu),
		Freq:   freq,
		RSSI:   -128,
		BadFCS: w3&(1<<9) != 0,
	}
	// The v1 RX word carries the compressed hardware rate encoding used by
	// rtw89_get_data_rate_mode/not_ht_idx. Only 500 Kbit/s legacy rates fit in
	// usr.Frame.Rate; HT/VHT/HE frames are still delivered with Rate zero.
	dataRate := (w1 >> 16) & 0x1ff
	mode := (dataRate >> 7) & 3
	if mode == 0 {
		idx := int(dataRate & 0xf)
		if idx < len(legacyRates) {
			frame.Rate = legacyRates[idx]
		}
	}
	// Some firmware revisions report short preamble for CCK rates in the
	// upper hardware-rate bit. Preserve it when the legacy index is valid.
	if mode == 0 && frame.Rate <= 22 && dataRate&0x10 != 0 {
		frame.ShortPreamble = true
	}
	return frame, true
}

func (d *driver) receive() {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, 32768)
	for {
		n, err := d.read(d.ctx, buf)
		if err != nil || d.ctx.Err() != nil {
			return
		}
		ch := int(d.ch.Load())
		if n <= 0 || ch == 0 {
			continue
		}
		if frame, ok := decodeRX(buf[:n], usr.ChannelFreq(ch)); ok {
			select {
			case d.frames <- frame:
			default:
			}
		}
	}
}
