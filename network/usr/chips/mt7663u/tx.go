// SPDX-License-Identifier: ISC
// TX descriptor follows Linux mt7615/mac.c and usb_sdio.c.
package mt7663u

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	txWiSize       = 64
	usbHeaderSize  = 4
	txMaxFrame     = 4096
	lmacACBE       = 1
	txTypeSF       = 1
	hdrFormat80211 = 2
	basicTxRetry   = 8
	portIdxLMAC    = 0
)

func buildTXFrame(mpdu []byte, channel int) ([]byte, error) {
	if len(mpdu) < 24 || len(mpdu) > txMaxFrame {
		return nil, fmt.Errorf("mt7663u: invalid frame length %d", len(mpdu))
	}
	fc := binary.LittleEndian.Uint16(mpdu)
	typ, subtype := byte((fc>>2)&3), byte((fc>>4)&0xf)
	multicast := mpdu[4]&1 != 0
	hdrLen := 24
	if typ == 2 {
		if fc&0x0300 == 0x0300 {
			hdrLen += 6
		}
		if fc&0x0080 != 0 {
			hdrLen += 2
		}
	}
	if hdrLen > len(mpdu) {
		return nil, errors.New("mt7663u: truncated 802.11 header")
	}
	sn := binary.LittleEndian.Uint16(mpdu[22:]) >> 4
	txBytes := txWiSize + len(mpdu)
	buf := make([]byte, usbHeaderSize+txWiSize+len(mpdu))
	binary.LittleEndian.PutUint32(buf[:4], uint32(txBytes))
	txwi := buf[usbHeaderSize : usbHeaderSize+txWiSize]
	// TXD0: TX_BYTES | P_IDX | Q_IDX.
	binary.LittleEndian.PutUint32(txwi[0:], uint32(txBytes&0xffff)|uint32(portIdxLMAC)<<31|uint32(lmacACBE)<<26)
	// TXD1: LONG_FORMAT | WLAN_IDX | HDR_FORMAT_802_11 | HDR_INFO | TID | PKT_FMT.
	binary.LittleEndian.PutUint32(txwi[4:], 1<<15|uint32(hdrFormat80211)<<13|uint32(hdrLen/2)<<8|uint32(txTypeSF)<<24)
	// TXD2: frame type/subtype, multicast, BA_DISABLE, fixed rate for mgmt.
	w2 := uint32(typ)<<4 | uint32(subtype) | 1<<29
	if multicast {
		w2 |= 1 << 10
	}
	rateVal := uint32(0)
	if channel > 14 {
		rateVal = 1<<6 | 11 // OFDM 6M
	}
	if typ != 2 || multicast {
		w2 |= 1<<31 | 1<<13
	}
	binary.LittleEndian.PutUint32(txwi[8:], w2)
	// TXD3: retry count, injected sequence number.
	binary.LittleEndian.PutUint32(txwi[12:], uint32(basicTxRetry)<<11|1<<31|uint32(sn)<<16)
	// TXD5: host TX status + software power management.
	binary.LittleEndian.PutUint32(txwi[20:], 1<<10|1<<13)
	// TXD6: fixed bandwidth + fixed rate.
	binary.LittleEndian.PutUint32(txwi[24:], 1<<2|rateVal<<16)
	// TXD7/TXD8: frame type/subtype.
	binary.LittleEndian.PutUint32(txwi[28:], uint32(typ)<<20|uint32(subtype)<<16|0x18<<11)
	binary.LittleEndian.PutUint32(txwi[32:], uint32(typ)<<4|uint32(subtype))
	copy(buf[usbHeaderSize+txWiSize:], mpdu)
	pad := (4-(usbHeaderSize+txWiSize+len(mpdu))%4)%4 + 4
	buf = append(buf, make([]byte, pad)...)
	return buf, nil
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	ctx, tx, ch := d.ctx, d.tx, d.channel
	d.mu.Unlock()
	if ctx == nil || tx == nil || ch == 0 {
		return errors.New("mt7663u: transmitter is not open")
	}
	buf, err := buildTXFrame(mpdu, ch)
	if err != nil {
		return err
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()
	n, err := tx(ctx, buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
