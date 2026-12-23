// SPDX-License-Identifier: GPL-2.0-or-later
// TX descriptor derived from Linux rt73usb.c. See PROVENANCE.md.
package rt73usb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	txDescSize = 24
	txMaxFrame = 4096
)

type bulkWrite interface {
	Write([]byte) (int, error)
}

func openBulkOUT(u *usr.USB) (bulkWrite, error) {
	if u.Intf == nil || u.Out == nil {
		return nil, errors.New("rt73usb: no claimed USB interface")
	}
	num := 0
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 == 0 && ep.TransferType == gousb.TransferTypeBulk {
			n := int(addr & 0x0f)
			if num == 0 || n < num {
				num = n
			}
		}
	}
	if num == 0 {
		return nil, errors.New("rt73usb: missing bulk OUT endpoint")
	}
	ep, err := u.Out(num)
	if err != nil || ep == nil {
		return nil, fmt.Errorf("rt73usb: open bulk OUT %#x: %w", num, err)
	}
	return ep, nil
}

// buildTXFrame emits the 24-byte RT73USB TX descriptor and MPDU. The transfer
// length is rounded up to 4 bytes and an extra 4 bytes are appended whenever
// that lands on a USB max-packet multiple (rt73usb_get_tx_data_len).
func buildTXFrame(mpdu []byte, channel, packetSize int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > txMaxFrame {
		return nil, fmt.Errorf("rt73usb: invalid frame length %d", len(mpdu))
	}
	total := (txDescSize + len(mpdu) + 3) &^ 3
	if packetSize > 0 && total%packetSize == 0 {
		total += 4
	}
	buf := make([]byte, total)
	ack := uint32(1) << 3
	if len(mpdu) >= 4 && mpdu[4]&1 != 0 {
		ack = 0
	}
	ofdm := uint32(0)
	if channel > 14 {
		ofdm = 1 << 5
	}
	w0 := uint32(1)<<1 | ack | ofdm | uint32(len(mpdu)&0xfff)<<16
	// Host queue BE, AIFS 2, CWmin 5, CWmax 10, hardware sequence.
	w1 := uint32(2) | uint32(2)<<4 | uint32(5)<<8 | uint32(10)<<12 | uint32(1)<<28
	duration := uint32(len(mpdu)+4) * 8 / 1 // CCK 1 Mbps
	signal := uint32(0x00)
	service := uint32(0x04) << 8
	if channel > 14 {
		duration = (uint32(len(mpdu)+4) * 8) / 6 // OFDM 6 Mbps
		signal = 0x0b
	}
	w2 := signal | service | duration<<16
	w5 := uint32(24)<<16 | uint32(1)<<24 // default Tx power, DMA done indicator
	binary.LittleEndian.PutUint32(buf[0:], w0)
	binary.LittleEndian.PutUint32(buf[4:], w1)
	binary.LittleEndian.PutUint32(buf[8:], w2)
	// Words 3 and 4 are the IV/EIV for encrypted frames and remain zero.
	binary.LittleEndian.PutUint32(buf[20:], w5)
	copy(buf[txDescSize:], mpdu)
	return buf, nil
}

func (r registers) configureMAC(mac []byte) error {
	if len(mac) != 6 {
		return errors.New("rt73usb: invalid MAC address")
	}
	if err := r.write(0x3008, binary.LittleEndian.Uint32(mac[0:])); err != nil {
		return err
	}
	w := uint32(binary.LittleEndian.Uint16(mac[4:])) | 0xff<<16
	return r.write(0x300c, w)
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.txMu.Lock()
	defer d.txMu.Unlock()
	if d.cancel == nil {
		return errors.New("rt73usb: radio is not open")
	}
	if d.out == nil {
		return errors.New("rt73usb: transmit endpoint is unavailable")
	}
	ch := 1
	if p := d.tuned.Load(); p != nil {
		ch = *p
	}
	buf, err := buildTXFrame(mpdu, ch, d.packetSize)
	if err != nil {
		return err
	}
	n, err := d.out.Write(buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
