package mt76

import (
	"encoding/binary"
	"fmt"
)

// TX wire format, from mtw_set_tx_desc(): a 4-byte descriptor, the 20-byte TX
// wireless information, then the MPDU padded to a 32-bit boundary.
const (
	txdSize  = 4
	txwiSize = 20
)

// buildTXFrame assembles the buffer written to the bulk OUT endpoint. It is
// pure so the exact bytes can be asserted in tests.
//
// Management frames set MTW_TXD_80211 and MTW_TXD_WIV (the firmware then reads
// the 802.11 header); WCID 0xff means "no station table entry", which is what
// the reference driver uses for raw/monitor transmission.
func buildTXFrame(mpdu []byte, mgmt bool) []byte {
	xferLen := txwiSize + len(mpdu)
	xferLen = (xferLen + 3) & ^3

	buf := make([]byte, txdSize+xferLen)

	// TX descriptor.
	flags := uint16(MTW_TXD_DATA | MTW_TXD_WLAN | MTW_TXD_QSEL_EDCA)
	if mgmt {
		flags |= MTW_TXD_80211 | MTW_TXD_WIV
	}
	binary.LittleEndian.PutUint16(buf[0:2], uint16(xferLen))
	binary.LittleEndian.PutUint16(buf[2:4], flags)

	// TX wireless information.
	txwi := buf[txdSize : txdSize+txwiSize]
	txwi[0] = 0                                                 // flags
	txwi[1] = MTW_TX_TXOP_BACKOFF                               // txop
	binary.LittleEndian.PutUint16(txwi[2:4], 0)                 // phy: 1Mbps CCK
	txwi[4] = MTW_TX_NSEQ | MTW_TX_ACK                          // xflags
	txwi[5] = 0xff                                              // wcid: raw
	binary.LittleEndian.PutUint16(txwi[6:8], uint16(len(mpdu))) // len

	copy(buf[txdSize+txwiSize:], mpdu)

	return buf
}

// checkTXFrame rejects frames the hardware cannot carry.
func checkTXFrame(mpdu []byte) error {
	if len(mpdu) == 0 {
		return fmt.Errorf("mt76: empty frame")
	}
	if len(mpdu) > 4096 {
		return fmt.Errorf("mt76: frame too large (%d bytes)", len(mpdu))
	}
	return nil
}

// buildTXFrame02 assembles the MT76x0/MT76x2 USB TX record:
// 4-byte TXD info, 20-byte TXWI, MPDU padded to 4 bytes, 4-byte zero FCE.
func buildTXFrame02(mpdu []byte, channel int) ([]byte, error) {
	if err := checkTXFrame(mpdu); err != nil {
		return nil, err
	}
	const txwi = 20
	mgmt := (mpdu[0]>>2)&0x3 == 0
	n := (txwi + len(mpdu) + 3) &^ 3
	packet := make([]byte, 4+n+4)
	flags := uint32(n) | 1<<19 | 1<<24 // 802.11 native, no key (WIV)
	if !mgmt {
		flags |= 2 << 25 // EDCA queue for data frames
	}
	binary.LittleEndian.PutUint32(packet, flags)
	packet[5] = 3 // TXOP backoff
	var rate uint16
	if channel > 14 {
		rate = 1 << 13 // OFDM 6 Mb/s on 5 GHz
	}
	binary.LittleEndian.PutUint16(packet[6:], rate)
	packet[9] = 0xff // raw WCID
	binary.LittleEndian.PutUint16(packet[10:], uint16(len(mpdu)))
	copy(packet[4+txwi:], mpdu)
	return packet, nil
}
