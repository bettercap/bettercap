package run

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/google/gousb"
)

// TX path. A frame is sent to one of the bulk OUT endpoints as:
//
//	u8  txd[4]  (length, pad, queue flags)
//	u8  txwi[16] (rate, TXOP, length, WCID, ACK policy)
//	u8  mpdu[], padded to a 32-bit boundary
//
// Ported from run_set_tx_desc() and the tail of run_tx().

const (
	txwiSize = 16

	// TX descriptor flags: queue select EDCA (2 << 1).
	txQSELEDCA = 2 << 1

	// TXOP policies from if_runreg.h.
	txTXOPBackoff = 3

	// TXWI xflags.
	txNSEQ = 1 << 1
	txACK  = 1 << 0

	// Rate: 1Mbps CCK. Management and control frames go out at the lowest
	// basic rate on every network.
	rateCCK1 = 0
)

func (d *Driver) txEndpoint() (*gousb.OutEndpoint, error) {
	if d.out != nil {
		return d.out, nil
	}

	num := 1
	if d.usb.Intf != nil && d.usb.Intf.Setting.Endpoints != nil {
		for _, ep := range d.usb.Intf.Setting.Endpoints {
			if ep.Direction == gousb.EndpointDirectionOut && ep.TransferType == gousb.TransferTypeBulk {
				num = ep.Number
				break
			}
		}
	}

	out, err := d.usb.Out(num)
	if err != nil {
		return nil, fmt.Errorf("run: could not open TX endpoint %d: %w", num, err)
	}

	d.out = out
	return out, nil
}

// InjectFrame implements usr.Driver: transmit one MPDU without FCS.
func (d *Driver) InjectFrame(mpdu []byte) error {
	if d.monitorMAC != 0 || d.receiveOnly {
		return errors.ErrUnsupported
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()

	if !d.open.Load() || d.closed.Load() {
		return errors.New("run: radio is not up")
	}
	if len(mpdu) == 0 || len(mpdu) > 4096 {
		return fmt.Errorf("run: invalid frame length %d", len(mpdu))
	}

	out, err := d.txEndpoint()
	if err != nil {
		return err
	}

	frameLen := len(mpdu)

	buf := make([]byte, 4+txwiSize+frameLen)
	// round the whole transfer up to a 32-bit boundary, like the hardware
	// descriptor expects
	if rem := len(buf) % 4; rem != 0 {
		buf = append(buf, make([]byte, 4-rem)...)
	}

	// TX descriptor.
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(buf))) // length
	buf[2] = 0                                                // pad
	buf[3] = txQSELEDCA                                       // flags

	// TX wireless information.
	txwi := buf[4 : 4+txwiSize]
	txwi[0] = 0                                                       // flags
	txwi[1] = txTXOPBackoff                                           // txop
	binary.LittleEndian.PutUint16(txwi[2:4], rateCCK1|RT2860_PHY_CCK) // phy
	txwi[4] = txNSEQ | txACK                                          // xflags
	// The factory-address broadcast probe used by wifiprobe has no ACK recipient.
	if len(mpdu) >= 24 && mpdu[0] == 0x40 && mpdu[4]&1 != 0 && bytes.Equal(mpdu[10:16], d.mac) {
		txwi[4] &^= txACK
	}
	txwi[5] = 0                                                // wcid: no station table entry in monitor mode
	binary.LittleEndian.PutUint16(txwi[6:8], uint16(frameLen)) // len

	copy(buf[4+txwiSize:], mpdu)

	if _, err := out.Write(buf); err != nil {
		return fmt.Errorf("run: TX failed: %w", err)
	}

	d.txSeq++
	return nil
}
