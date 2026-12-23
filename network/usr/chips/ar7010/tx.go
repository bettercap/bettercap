// SPDX-License-Identifier: ISC
// TX wire format from Linux hif_usb_send_mgmt and ath9k_htc tx_mgmt_hdr.
package ar7010

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	athTxKeyInvalid = 0xff
	athTxKeyClear   = 0
	athDataTypeNorm = 2
	athHdrMgmt      = 8
	athHdrData      = 12
	athMaxFrame     = 1536
)

func buildTXFrame(mpdu []byte, endpoint byte, data bool) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > athMaxFrame {
		return nil, fmt.Errorf("AR7010: invalid frame length %d", len(mpdu))
	}
	hdrLen := athHdrMgmt
	if data {
		hdrLen = athHdrData
	}
	if endpoint == 0 {
		if data {
			endpoint = dataBeEPDefault
		} else {
			endpoint = monitorEPDefault
		}
	}
	htcLen := 8 + hdrLen + len(mpdu)
	buf := make([]byte, 4+htcLen)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(htcLen))
	binary.LittleEndian.PutUint16(buf[2:4], htcTXStreamTag)
	buf[4] = endpoint
	buf[5] = 0
	be.PutUint16(buf[6:8], uint16(hdrLen+len(mpdu)))
	// buf[8:12] is the zero HTC control word; TX header begins at offset 12.
	if data {
		buf[12] = athDataTypeNorm
		buf[13], buf[14], buf[15] = 0, 0, 0
		buf[20] = athTxKeyClear
		buf[21] = athTxKeyInvalid
		buf[22], buf[23] = 0, 0
		copy(buf[24:], mpdu)
	} else {
		buf[12] = 0 // node_idx (monitor station 0)
		buf[13] = 0 // vif_idx (monitor VAP 0)
		buf[14] = 0 // tidno
		buf[15] = 0 // flags
		buf[16] = athTxKeyClear
		buf[17] = athTxKeyInvalid
		buf[18] = 0 // cookie
		buf[19] = 0 // pad
		copy(buf[20:], mpdu)
	}
	return buf, nil
}

func (l *link) inject(ctx context.Context, mpdu []byte) error {
	if len(mpdu) == 0 || len(mpdu) > athMaxFrame {
		return fmt.Errorf("AR7010: invalid frame length %d", len(mpdu))
	}
	l.mu.Lock()
	active, tx, mgmt, be := l.active, l.tx, l.c.mgmtEndpoint, l.c.dataBeEndpoint
	l.mu.Unlock()
	if !active || tx == nil {
		return errors.New("AR7010: transmitter is not open")
	}
	if mgmt == 0 {
		mgmt = monitorEPDefault
	}
	if be == 0 {
		be = dataBeEPDefault
	}
	isData := len(mpdu) >= 2 && (mpdu[0]>>2)&3 == 2
	frame, err := buildTXFrame(mpdu, map[bool]byte{true: be, false: mgmt}[isData], isData)
	if err != nil {
		return err
	}
	n, err := tx.WriteContext(ctx, frame)
	if err == nil && n != len(frame) {
		err = io.ErrShortWrite
	}
	return err
}
