// SPDX-License-Identifier: ISC
// RX descriptor parsing follows Linux mt7615/mac.c mt7615_mac_fill_rx and
// mt7615/mac.h for the MT7663U RX DMA format.
package mt7663u

import (
	"bytes"
	"encoding/binary"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	rxBaseDescSize = 16
	rxGroup4Size   = 16
	rxGroup1Size   = 16
	rxGroup2Size   = 8
	rxGroup3Size   = 24
)

// mt7663Rates maps the firmware's RXV1 rate encoding to 500 Kbit/s radiotap
// units, mirroring the mt76 CCK/OFDM hw_value table.
func mt7663Rates(phyType byte, index byte) (rate byte, short bool) {
	switch phyType {
	case 0: // CCK
		if index <= 3 {
			return [...]byte{2, 4, 11, 22}[index], false
		}
		if index >= 4 && index <= 7 {
			return [...]byte{2, 4, 11, 22}[index-4], true
		}
	case 1: // OFDM
		switch index {
		case 0x0b:
			return 12, false
		case 0x0f:
			return 18, false
		case 0x0a:
			return 24, false
		case 0x0e:
			return 36, false
		case 0x09:
			return 48, false
		case 0x0d:
			return 72, false
		case 0x08:
			return 96, false
		case 0x0c:
			return 108, false
		}
	}
	return 0, false
}

// mt76RSSI mirrors mt76_rx_signal for the four RXV4 RCPI bytes.
func mt76RSSI(rxvg3 uint32, chains int) int8 {
	signal := -128
	for i := 0; i < chains && i < 4; i++ {
		cur := (int((rxvg3>>(8*i))&0xff) - 220) / 2
		if cur > 0 {
			continue
		}
		if cur > signal {
			cur, signal = signal, cur
		}
		diff := signal - cur
		switch {
		case diff == 0:
			signal += 3
		case diff <= 2:
			signal += 2
		case diff <= 6:
			signal++
		}
	}
	if signal <= -128 {
		return -128
	}
	if signal > 0 {
		return 0
	}
	return int8(signal)
}

// decodeRX parses one MT7663U USB receive record. The 16-byte base RXD is
// followed by optional group 4, 1, 2 and 3 descriptors in that order, then
// the 802.11 MPDU. The MT7663 RX path strips the FCS in hardware.
func decodeRX(data []byte, freq int) (usr.Frame, bool) {
	if len(data) < rxBaseDescSize {
		return usr.Frame{}, false
	}
	le := binary.LittleEndian
	d0 := le.Uint32(data)
	d1 := le.Uint32(data[4:])
	d2 := le.Uint32(data[8:])

	total := int(d0 & 0xffff)
	if total < rxBaseDescSize || total > len(data) {
		return usr.Frame{}, false
	}
	pktType := byte(d0 >> 29)
	pktFlag := byte((d0 >> 16) & 0xf)
	if pktType == 7 && pktFlag == 1 { // RX_EVENT with flag 1 is NORMAL_MCU
		pktType = 8
	}
	if pktType != 2 && pktType != 8 { // only NORMAL/NORMAL_MCU carry MPDUs
		return usr.Frame{}, false
	}
	if d2&(1<<23) != 0 || d2&(1<<24) != 0 { // AMSDU_ERR, MAX_LEN_ERROR
		return usr.Frame{}, false
	}
	if d1&(1<<23) != 0 { // HDR_TRANS: payload is 802.3, not an 802.11 MPDU
		return usr.Frame{}, false
	}

	offset := rxBaseDescSize
	var rxg0, rxg1, rxg3 uint32
	if d0&(1<<28) != 0 { // GROUP_4
		if offset+rxGroup4Size > total {
			return usr.Frame{}, false
		}
		offset += rxGroup4Size
	}
	if d0&(1<<25) != 0 { // GROUP_1
		if offset+rxGroup1Size > total {
			return usr.Frame{}, false
		}
		offset += rxGroup1Size
	}
	if d0&(1<<26) != 0 { // GROUP_2
		if offset+rxGroup2Size > total {
			return usr.Frame{}, false
		}
		offset += rxGroup2Size
	}
	if d0&(1<<27) != 0 { // GROUP_3 (RXV)
		if offset+rxGroup3Size > total {
			return usr.Frame{}, false
		}
		rxg0 = le.Uint32(data[offset:])
		rxg1 = le.Uint32(data[offset+4:])
		rxg3 = le.Uint32(data[offset+12:])
		offset += rxGroup3Size
	}
	if d1&(1<<22) != 0 { // remove_pad: two-byte header offset
		offset += 2
	}
	if offset >= total {
		return usr.Frame{}, false
	}

	frame := usr.Frame{
		MPDU:   bytes.Clone(data[offset:total]),
		Freq:   freq,
		RSSI:   -128,
		BadFCS: d2&(1<<17) != 0,
	}
	if d0&(1<<27) != 0 {
		phyType := byte((rxg0 >> 12) & 7)
		rateIdx := byte(rxg0 & 0x7f)
		frame.Rate, frame.ShortPreamble = mt7663Rates(phyType, rateIdx)
		// RXV1 carries the receive chain count in bits 23:22.
		chains := int((rxg0>>22)&3) + 1
		frame.RSSI = mt76RSSI(rxg3, chains)
		_ = rxg1 // NSTS is preserved in the descriptor for future metadata use.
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
		ch := int(d.tuned.Load())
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
