// SPDX-License-Identifier: GPL-2.0-or-later
// TX descriptor derived from Linux rt2500usb.c. See PROVENANCE.md.
package rt2500usb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	txDescSize     = 20
	txRetryLimit   = 7
	txIFSBackoff   = 0
	txWord0ACK     = 1 << 9
	txWord0NewSeq  = 1 << 12
	txWord0ByteCnt = 0x0fff << 16
	// EDCA defaults used by rt2x00queue_init: AIFS 2, CWmin 5, CWmax 10.
	txWord1AIFS  = 2 << 6
	txWord1CWMin = 5 << 8
	txWord1CWMax = 10 << 12
	// PLCP service field value from rt2x00queue_create_tx_descriptor_plcp.
	txPLCPCCK1  = 0x00
	txPLCPOfdm6 = 0x0b
	txService   = 0x04
)

type bulkWrite interface {
	Write([]byte) (int, error)
}

func openBulkOUT(u *usr.USB) (bulkWrite, error) {
	if u.Intf == nil || u.Out == nil {
		return nil, errors.New("rt2500usb: no claimed USB interface")
	}
	num := 0
	for addr, desc := range u.Intf.Setting.Endpoints {
		if desc.TransferType == gousb.TransferTypeBulk && addr&0x80 == 0 {
			n := int(addr & 0x0f)
			if num == 0 || n < num {
				num = n
			}
		}
	}
	if num == 0 {
		return nil, errors.New("rt2500usb: missing bulk OUT endpoint")
	}
	ep, err := u.Out(num)
	if err != nil {
		return nil, err
	}
	if ep == nil {
		return nil, fmt.Errorf("rt2500usb: opening bulk OUT endpoint %#x returned no endpoint", num)
	}
	return ep, nil
}

// buildTXFrame builds the exact transfer written to the bulk OUT endpoint:
// 20-byte TX descriptor followed by the MPDU, padded to 2 bytes and kept off
// the USB packet-size boundary as required by rt2500usb_get_tx_data_len.
func buildTXFrame(mpdu []byte, packetSize int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > 4094 {
		return nil, fmt.Errorf("rt2500usb: invalid frame length %d", len(mpdu))
	}
	total := txDescSize + len(mpdu)
	if total%2 != 0 {
		total++
	}
	if packetSize > 0 && total%packetSize == 0 {
		total += 2
	}
	buf := make([]byte, total)
	word0 := uint32(txRetryLimit<<4) | txWord0NewSeq | uint32(len(mpdu))<<16
	if len(mpdu) >= 4 && mpdu[4]&1 == 0 {
		word0 |= txWord0ACK
	}
	// CCK 1 Mbps; length is the on-air duration in microseconds including FCS.
	length := len(mpdu) + 4
	duration := (length * 8 * 10) / 10 // bitrate 10 * 100 kbps
	word2 := uint32(txPLCPCCK1) | uint32(txService)<<8 |
		uint32(duration&0xff)<<16 | uint32((duration>>8)&0xff)<<24
	_ = txIFSBackoff
	_ = txWord0ByteCnt
	binary.LittleEndian.PutUint32(buf[0:4], word0)
	binary.LittleEndian.PutUint32(buf[4:8], txWord1AIFS|txWord1CWMin|txWord1CWMax)
	binary.LittleEndian.PutUint32(buf[8:12], word2)
	// Words 3 and 4 stay zero for unencrypted frames.
	copy(buf[txDescSize:], mpdu)
	return buf, nil
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.txMu.Lock()
	defer d.txMu.Unlock()
	if d.cancel == nil {
		return errors.New("rt2500usb: radio is not open")
	}
	if d.out == nil {
		return errors.New("rt2500usb: transmit endpoint is unavailable")
	}
	buf, err := buildTXFrame(mpdu, d.packetSize)
	if err != nil {
		return err
	}
	n, err := d.out.Write(buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}

func (r registers) configureTX(mac []byte) error {
	if len(mac) != 6 {
		return errors.New("rt2500usb: invalid MAC address")
	}
	for i := 0; i < 3; i++ {
		reg := uint16(0x0404 + 2*i)
		if err := r.write(reg, binary.LittleEndian.Uint16(mac[2*i:])); err != nil {
			return err
		}
	}
	return r.update(0x0442, 0, 0x8000) // TXRX_CSR1 auto sequence
}
