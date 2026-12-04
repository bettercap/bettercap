package mt76

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// RX wire format, as parsed by mtw_bulk_rx_callback()/mtw_rx_frame(): one USB
// transfer holds one or more records of
//
//	u32 dma_len (low 16 bits, 4-byte aligned)
//	u8  rxwi[28]
//	u8  mpdu[dma_len-28]
//	u32 rxd
const (
	rxwiSize = 28
	rxdSize  = 4
)

// rxFrame is one decoded record.
type rxFrame struct {
	MPDU          []byte
	Flags         uint32
	Phy           uint16
	Antenna, Gain uint8
	RSSI          [4]uint8
	L2Pad         bool
	BadCRC        bool
	BadICV        bool
	BadMIC        bool
	Seq           uint16
	WCID          uint8
	KeyIdx        uint8
	FromTap       bool
}

// parseRX decodes every record in a USB RX buffer. It is a pure function so
// the framing can be tested without a device.
func parseRX(buf []byte) []rxFrame {
	var frames []rxFrame

	for len(buf) >= 4+rxwiSize+rxdSize {
		dmaLen := int(binary.LittleEndian.Uint32(buf) & 0xffff)
		if dmaLen == 0 || dmaLen&3 != 0 || dmaLen+8 > len(buf) {
			break
		}

		record := buf[4 : 4+dmaLen]
		rxd := buf[4+dmaLen : 8+dmaLen]

		if f, ok := parseRecord(record, rxd); ok {
			frames = append(frames, f)
		}

		buf = buf[8+dmaLen:]
	}

	return frames
}

func parseRecord(record, _ []byte) (rxFrame, bool) {
	if len(record) < rxwiSize {
		return rxFrame{}, false
	}

	rxwi := record[:rxwiSize]
	f := rxFrame{
		Flags:   binary.LittleEndian.Uint32(rxwi[0:4]),
		Antenna: rxwi[17],
		Gain:    rxwi[18],
		WCID:    rxwi[4],
		KeyIdx:  rxwi[5],
		Seq:     binary.LittleEndian.Uint16(rxwi[8:10]),
		Phy:     binary.LittleEndian.Uint16(rxwi[10:12]),
	}
	copy(f.RSSI[:], rxwi[12:16])

	length := int(binary.LittleEndian.Uint16(rxwi[6:8]) & 0x0fff)
	if length <= 0 || rxwiSize+length > len(record) {
		return rxFrame{}, false
	}

	f.L2Pad = f.Flags&MTW_RX_L2PAD != 0
	f.BadCRC = f.Flags&MTW_RX_CRCERR != 0
	f.BadICV = f.Flags&MTW_RX_ICVERR != 0
	f.BadMIC = f.Flags&MTW_RX_MICERR != 0

	end := rxwiSize + length
	if f.L2Pad && end+2 <= len(record) {
		// The MAC padded the 802.11 header to a 32-bit boundary; radiotap
		// tells gopacket to strip the two bytes again.
		end += 2
	}

	f.MPDU = record[rxwiSize:end]
	return f, true
}

// phyRate converts the RXWI PHY field into a radiotap rate (500 Kbit/s units).
func phyRate(phy uint16) uint8 {
	switch (phy >> MT7601_PHY_SHIFT) & 0x3 {
	case 0: // CCK
		switch phy & 0x3 {
		case 0:
			return 2
		case 1:
			return 4
		case 2:
			return 11
		case 3:
			return 22
		}
	case 1: // OFDM
		switch phy & 0x7 {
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

// MT7601U reports the VGA value and LNA stage in gain, and the selected
// auxiliary amplifier in the antenna byte. The factory offsets are signed.
func (d *Driver) signal7601(f rxFrame) int8 {
	compensation := [2][2][3]int{{{-2, 15, 33}, {0, 16, 34}}, {{-2, 15, 33}, {-2, 16, 34}}}
	stage := max(int(f.Gain>>6)-1, 0)
	dbm := 8 - compensation[f.Antenna>>7][f.Phy>>7&1][stage] - int(f.Gain&63) - int(int8(d.lna[0])) - int(d.rssi2ghz[0])
	return int8(max(-128, min(dbm, 127)))
}

// RSSIToDBM mirrors mtw_rssi2dbm() for the 2.4GHz band this port supports.
func (d *Driver) RSSIToDBM(rssi uint8, chain int) int8 {
	delta := int8(d.rssi2ghz[chain]) - int8(d.lna[0])
	return int8(-12 - int(delta) - int(rssi))
}

var errShortTransfer = errors.New("mt76: short RX transfer")

// checkTransfer validates the minimum length the reference driver requires.
func checkTransfer(n int) error {
	if n < 4+rxwiSize+rxdSize {
		return fmt.Errorf("%w: %d bytes", errShortTransfer, n)
	}
	return nil
}
