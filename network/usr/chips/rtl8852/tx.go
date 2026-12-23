// SPDX-License-Identifier: BSD-3-Clause
// RTL8852 AX-generation TX descriptors follow Linux rtw89/core.c
// rtw89_core_fill_txdesc and rtw89/usb.c rtw89_usb_ops_tx_write.
package rtl8852

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	txBodySize  = 24 // sizeof(struct rtw89_txwd_body)
	txInfoSize  = 24 // sizeof(struct rtw89_txwd_info)
	txDescSize  = txBodySize + txInfoSize
	txMaxFrame  = 4096
	rtwQSELMgmt = 0x12
	rtwDMAB0Mg  = 8
	hwRateCCK1  = 0x0
	hwRateOFDM6 = 0x4
)

func buildTXFrame(mpdu []byte, channel int) ([]byte, error) {
	if len(mpdu) < 24 || len(mpdu) > txMaxFrame {
		return nil, fmt.Errorf("RTL8852: invalid frame length %d", len(mpdu))
	}
	fc := binary.LittleEndian.Uint16(mpdu)
	typ := byte((fc >> 2) & 3)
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
		return nil, errors.New("RTL8852: truncated 802.11 header")
	}
	multicast := mpdu[4]&1 != 0
	sn := binary.LittleEndian.Uint16(mpdu[22:]) >> 4
	buf := make([]byte, txDescSize+len(mpdu))
	body := buf[:txBodySize]
	info := buf[txBodySize:txDescSize]

	// Body 0: WD_INFO_EN | CH_DMA=B0_MGMT | WD_PAGE | HW_SSN_SEL | HW_SSN_MODE.
	binary.LittleEndian.PutUint32(body[0:], 1<<22|uint32(rtwDMAB0Mg)<<16|1<<7|1<<2|1)
	// Body 2: TXPKT_SIZE | QSEL.
	binary.LittleEndian.PutUint32(body[8:], uint32(len(mpdu)&0x3fff)|uint32(rtwQSELMgmt)<<17)
	// Body 3: software sequence number for injected frames.
	binary.LittleEndian.PutUint32(body[12:], uint32(sn&0xfff))
	// Info 0: fixed management rate (lowest basic rate for the band), no rate fallback.
	rate := uint32(hwRateCCK1)
	if channel > 14 {
		rate = hwRateOFDM6
	}
	binary.LittleEndian.PutUint32(info[0:], 1<<30|rate<<16|1<<10)
	// Info 4: hardware RTS for unicast, no RTS for multicast management.
	w4 := uint32(1 << 31)
	if !multicast {
		w4 |= 1 << 27
	}
	binary.LittleEndian.PutUint32(info[16:], w4)
	copy(buf[txDescSize:], mpdu)
	return buf, nil
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	ctx, tx, ch := d.ctx, d.tx, d.channel
	d.mu.Unlock()
	if ctx == nil || tx == nil || ch == 0 {
		return errors.New("RTL8852: transmitter is not open")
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
