// SPDX-License-Identifier: ISC
// TX descriptor and control path from FreeBSD urtw(4). See PROVENANCE.md.
package rtl8187

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	urtwTXMaxSize   = 0x9c4
	urtwTXMaxRetry  = 11
	urtwTXRateCCK11 = 3 // rate index used by monitor TX
	urtwTXPipeBE    = 6
	urtwTXPipeEP12  = 0x0c
	urtwTXPipeLowL  = 2

	txFlagNoEnc      = 1 << 15
	txFlagSPLCP      = 1 << 16
	txFlagMoreFrag   = 1 << 17
	txFlagRTS        = 1 << 23
	txFlagTXRateMask = 0xf << 24

	txConfLoopbackMask = 0x60000
	txConfDPRetryMask  = 0xff00
	txConfRTSRetryMask = 0xff
	txConfNoCRC        = 0x10000
	txConfMXDMA        = 0xe00000
	txConfMXDMA2048    = 7 << 21
	txConfDISCW        = 1 << 20
	txConfSWPLCPLEN    = 1 << 24
	txConfNoICV        = 0x80000
	txConfCWMIN        = 1 << 31
	txConfDisReqQSize  = 1 << 28
	txConfHWSeqNum     = 1 << 30
	txConfLinkEnEDCA   = 1 << 4

	urtwCWConf        = 0x00bc
	urtwTXAGCCtl      = 0x009c
	cwConfPerPacketCW = 1 << 0
	cwConfPerPacketRT = 1 << 1
	agcPerGain        = 1 << 0
	agcPerAntSel      = 1 << 1
	agcFeedbackAnt    = 1 << 2
)

type bulkWrite interface {
	Write([]byte) (int, error)
}

func openTXEndpoint(u *usr.USB, number int) (bulkWrite, error) {
	if u.Intf == nil || u.Out == nil {
		return nil, errors.New("rtl8187: transmitter needs a claimed interface")
	}
	addr := gousb.EndpointAddress(number)
	ep, ok := u.Intf.Setting.Endpoints[addr]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return nil, fmt.Errorf("rtl8187: missing transmit endpoint %#02x", uint8(addr))
	}
	out, err := u.Out(number)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, fmt.Errorf("rtl8187: no endpoint at %#02x", uint8(addr))
	}
	return out, nil
}

// openTX opens the endpoints used for raw monitor injection: the RTL8187L
// normal/low queue, or the RTL8187B management and best-effort queues.
func openTX(u *usr.USB, b bool) (mgmt, data bulkWrite, err error) {
	if b {
		if mgmt, err = openTXEndpoint(u, urtwTXPipeEP12); err != nil {
			return nil, nil, err
		}
		if data, err = openTXEndpoint(u, urtwTXPipeBE); err != nil {
			return nil, nil, err
		}
		return mgmt, data, nil
	}
	out, err := openTXEndpoint(u, urtwTXPipeLowL)
	return out, out, err
}

// computeTxtime mirrors urtw_compute_txtime for the supported CCK rates.
func computeTxtime(framelen, rate uint16, isMgt bool) uint16 {
	if rate < 2 {
		return 0
	}
	frametime := uint16(144 + 48 + (int(framelen)*8)/int(rate/2))
	if (int(framelen)*8)%int(rate/2) != 0 {
		frametime++
	}
	_ = isMgt
	return frametime
}

// buildTXFrame constructs the USB bulk transfer written to a TX endpoint.
func buildTXFrame(mpdu []byte, b bool, packetSize int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > urtwTXMaxSize-32 {
		return nil, fmt.Errorf("rtl8187: invalid frame length %d", len(mpdu))
	}
	hdrLen := 12
	if b {
		hdrLen = 32
	}
	xfer := len(mpdu) + hdrLen
	if packetSize > 0 && (xfer%64 == 0 || xfer%512 == 0) {
		xfer++
	}
	buf := make([]byte, xfer)
	flags := uint32(len(mpdu)&0xfff) | txFlagNoEnc | (urtwTXRateCCK11 << 24)
	multicast := len(mpdu) >= 4 && mpdu[4]&1 != 0
	var txdur uint16
	if b {
		pkttime := computeTxtime(uint16(len(mpdu)+4), urtwTXRateCCK11, false)
		if multicast {
			txdur = pkttime
		} else {
			acktime := computeTxtime(14, 2, false)
			txdur = pkttime + 10 + acktime
		}
	}
	if b {
		binary.LittleEndian.PutUint32(buf[0:4], flags)
		binary.LittleEndian.PutUint16(buf[14:16], txdur)
		buf[21] = urtwTXMaxRetry
	} else {
		binary.LittleEndian.PutUint32(buf[0:4], flags)
		retry := uint32(3) | 7<<4 | urtwTXMaxRetry<<8
		binary.LittleEndian.PutUint32(buf[8:12], retry)
	}
	copy(buf[hdrLen:], mpdu)
	return buf, nil
}

func (d *driver) injectFrame(mpdu []byte) error {
	d.txMu.Lock()
	defer d.txMu.Unlock()
	if d.cancel == nil || d.outData == nil {
		return errors.New("rtl8187: radio is not open")
	}
	buf, err := buildTXFrame(mpdu, d.board.b, d.packetSize)
	if err != nil {
		return err
	}
	out := d.outData
	if d.board.b && d.outMgmt != nil && len(mpdu) >= 2 && (mpdu[0]>>2)&3 != 2 {
		out = d.outMgmt
	}
	n, err := out.Write(buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}

// enableTX mirrors urtw_tx_enable.
func (b board) enableTX(r *registers) {
	if b.b {
		v := r.r32(URTW_TX_CONF)
		v &^= txConfLoopbackMask | txConfDPRetryMask | txConfRTSRetryMask | txConfNoCRC | txConfMXDMA | txConfSWPLCPLEN
		v |= txConfHWSeqNum | txConfDisReqQSize | 7<<8 | 7<<0 | 7<<21
		r.w32(URTW_TX_CONF, v)
		msr := r.r8(URTW_MSR)
		r.w8(URTW_MSR, msr|txConfLinkEnEDCA)
		return
	}
	cw := r.r8(urtwCWConf)
	r.w8(urtwCWConf, cw&^(cwConfPerPacketCW|cwConfPerPacketRT))
	agc := r.r8(urtwTXAGCCtl)
	r.w8(urtwTXAGCCtl, agc&^(agcPerGain|agcPerAntSel|agcFeedbackAnt))
	v := r.r32(URTW_TX_CONF)
	v &^= txConfLoopbackMask | txConfDPRetryMask | txConfRTSRetryMask | txConfNoCRC | txConfMXDMA | txConfSWPLCPLEN
	v |= txConfMXDMA2048 | txConfCWMIN | txConfDISCW | txConfNoICV | 7<<0 | 7<<8
	r.w32(URTW_TX_CONF, v)
	cmd := r.r8(URTW_CMD)
	r.w8(URTW_CMD, cmd|URTW_CMD_TX_ENABLE)
}
