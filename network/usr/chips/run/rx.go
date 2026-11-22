package run

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// RX path. The chip aggregates up to N 802.11 frames per USB transfer, each
// record laid out as:
//
//	u32 dma_len (low 16 bits = RXWI + MPDU length)
//	u8  rxwi[16] (24 on RT5592)
//	u8  mpdu[dma_len-sizeof(rxwi)]
//	u32 rxd (flags)
//
// See run_bulk_rx_callback() and run_rx_frame().

const rxwiSize = 16

func (d *Driver) rxLoop(read readBulk) {
	defer close(d.done)
	defer close(d.frames)

	buf := make([]byte, 8192)
	for {
		generation := d.tuneGeneration.Load()
		ch := d.channel.Load()
		n, err := read(d.ctx, buf)
		if err != nil {
			return
		}
		if n <= 0 || ch == 0 || ch != d.channel.Load() || generation != d.tuneGeneration.Load() {
			continue
		}
		d.handleRX(buf[:n], int(ch))
	}
}

func (d *Driver) handleRX(buf []byte, channel int) {
	for len(buf) >= 8 {
		dmaLen := int(binary.LittleEndian.Uint32(buf) & 0xffff)
		if dmaLen == 0 || dmaLen&3 != 0 || dmaLen+8 > len(buf) {
			return
		}

		record := buf[4 : 4+dmaLen]
		rxd := binary.LittleEndian.Uint32(buf[4+dmaLen : 8+dmaLen])

		d.deliver(record, rxd, channel)

		buf = buf[8+dmaLen:]
	}
}

func (d *Driver) deliver(record []byte, rxd uint32, channel int) {
	headerSize := rxwiSize
	if d.macVer == 0x5592 {
		headerSize = 24
	}
	if len(record) < headerSize+10 {
		return
	}

	// Drop frames the MAC flagged as corrupt: bettercap would drop them
	// anyway when wifi.skip-broken is on, and a bad FCS means the contents
	// cannot be trusted.
	if rxd&(RT2860_RX_CRCERR|RT2860_RX_ICVERR) != 0 {
		return
	}

	rxwi := record[:headerSize]
	frameLen := int(binary.LittleEndian.Uint16(rxwi[2:4]) & 0x0fff)
	if frameLen < 10 || headerSize+frameLen > len(record) {
		return
	}

	mpdu := record[headerSize : headerSize+frameLen]

	l2pad := rxd&RT2860_RX_L2PAD != 0
	if l2pad {
		// The MAC pads the 802.11 header to a 32-bit boundary; radiotap
		// tells gopacket to remove the two bytes again.
		if len(mpdu)+2 > len(record)-headerSize {
			return
		}
		mpdu = record[headerSize : headerSize+frameLen+2]
	}

	// RT5370 has already stripped the FCS. The older parts sometimes
	// include it in the reported length.
	if d.monitorMAC == 0 {
		if body, _, ok := splitFCS(mpdu); ok {
			mpdu = body
		}
	}

	ant := d.maxRSSIChain(rxwi)
	rssi := int8(rxwi[8+ant])

	signal := d.rssiToDBM(rssi, ant, channel)
	if d.monitorMAC != 0 && d.nrxchains == 2 {
		// The stronger calibrated signal can have the smaller raw AGC byte.
		signal = max(d.rssiToDBM(int8(rxwi[8]), 0, channel), d.rssiToDBM(int8(rxwi[9]), 1, channel))
	}
	frame := usr.Frame{
		MPDU:  bytes.Clone(mpdu),
		Freq:  usr.ChannelFreq(channel),
		RSSI:  signal,
		Rate:  phyToRate(rxwi),
		L2Pad: l2pad,
	}

	select {
	case d.frames <- frame:
	case <-d.ctx.Done():
	}
}

// splitFCS returns the frame without its trailing CRC32 when the trailer
// actually is the CRC32 of the frame.
func splitFCS(mpdu []byte) (body []byte, fcs uint32, ok bool) {
	if len(mpdu) < 24+4 {
		return mpdu, 0, false
	}

	body = mpdu[:len(mpdu)-4]
	fcs = binary.LittleEndian.Uint32(mpdu[len(mpdu)-4:])
	if crc32.ChecksumIEEE(body) == fcs {
		return body, fcs, true
	}

	return mpdu, fcs, false
}

// maxRSSIChain ports run_maxrssi_chain().
func (d *Driver) maxRSSIChain(rxwi []byte) int {
	chain := 0
	if d.nrxchains > 1 && rxwi[8+1] > rxwi[8+chain] {
		chain = 1
	}
	if d.nrxchains > 2 && rxwi[8+2] > rxwi[8+chain] {
		chain = 2
	}
	return chain
}

// rssiToDBM ports run_rssi2dbm().
func (d *Driver) rssiToDBM(rssi int8, chain, channel int) int8 {
	delta := int8(0)
	if d.monitorMAC != 0 {
		if rssi == 0 {
			return -128
		}
		offset, gain := d.rssi2ghz[chain], d.lna[0]
		if channel > 14 {
			offset, gain = d.rssi5ghz[chain], d.lna[lnaGroup5592(channel)]
		}
		return int8(max(-128, min(127, -12-int(offset)-int(gain)-int(rssi))))
	}

	if channel > 14 {
		delta = d.rssi5ghz[chain]
		switch {
		case channel <= 64:
			delta -= int8(d.lna[1])
		case channel <= 128:
			delta -= int8(d.lna[2])
		default:
			delta -= int8(d.lna[3])
		}
	} else {
		delta = d.rssi2ghz[chain] - int8(d.lna[0])
	}

	return int8(-12 - int(delta) - int(rssi))
}

// phyToRate converts the RXWI PHY field to a radiotap rate (500 Kbit/s units).
func phyToRate(rxwi []byte) uint8 {
	phy := binary.LittleEndian.Uint16(rxwi[6:8])

	switch phy & RT2860_PHY_MODE {
	case RT2860_PHY_CCK:
		switch phy & RT2860_PHY_MCS &^ RT2860_PHY_SHPRE {
		case 0:
			return 2
		case 1:
			return 4
		case 2:
			return 11
		case 3:
			return 22
		}
	case RT2860_PHY_OFDM:
		switch phy & RT2860_PHY_MCS {
		case 0:
			return 12
		case 1:
			return 18
		case 2:
			return 24
		case 3:
			return 36
		case 4:
			return 48
		case 5:
			return 72
		case 6:
			return 96
		case 7:
			return 108
		}
	}

	return 2
}
