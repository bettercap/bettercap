package rtl8812au

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	rtlQSLTMgnt       = 0x12
	rtlDescSizeOld    = 32
	rtlDescSizeNew    = 40
	rtlMaxTXFrameSize = 4096
	rtlRATE1M         = 0
	rtlRATE6M         = 4
)

type bulkWrite interface {
	WriteContext(context.Context, []byte) (int, error)
}

// openTX resolves the bulk OUT pipe used for raw injection. Realtek adapters
// can expose one to four bulk OUT pipes; the first (lowest address) accepts
// management frames on all configurations supported here.
func openTX(u *usr.USB) (bulkWrite, error) {
	if u == nil || u.Intf == nil || u.Out == nil {
		return nil, errors.New("usb: transmitter needs a claimed interface")
	}
	var addrs []int
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 == 0 && ep.TransferType == gousb.TransferTypeBulk {
			addrs = append(addrs, int(addr&15))
		}
	}
	slices.Sort(addrs)
	for _, addr := range addrs {
		out, err := u.Out(addr)
		if err != nil {
			return nil, err
		}
		if out != nil {
			return out, nil
		}
	}
	return nil, errors.New("usb: missing bulk OUT endpoint")
}

func (c chip) txDescSize() int {
	if c == rtl8188 || c == rtl8192cu {
		return rtlDescSizeOld
	}
	return rtlDescSizeNew
}

func txChecksum(desc []byte) uint16 {
	var sum uint16
	for i := 0; i+1 < 32; i += 2 {
		sum ^= binary.LittleEndian.Uint16(desc[i:])
	}
	return sum
}

// buildTXFrame builds the Realtek bulk OUT record: TX descriptor followed by
// the raw MPDU. The descriptor follows rtl8188eu_xmit.c for old ICs and
// rtl8812au_xmit.c / rtl8812a_fill_fake_txdesc for 40-byte descriptor ICs.
func buildTXFrame(c chip, mpdu []byte, channel, packetSize int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > rtlMaxTXFrameSize {
		return nil, fmt.Errorf("%s: invalid frame length %d", c, len(mpdu))
	}
	descSize := c.txDescSize()
	total := descSize + len(mpdu)
	if packetSize > 0 && total%packetSize == 0 {
		total += 2 // avoid an exact bulk packet boundary
	}
	buf := make([]byte, total)
	d := buf[:descSize]
	w0 := uint32(len(mpdu)) | uint32(descSize)<<16 | 1<<26 | 1<<27 | 1<<31
	if len(mpdu) >= 4 && mpdu[4]&1 != 0 {
		w0 |= 1 << 24 // broadcast/multicast
	}
	binary.LittleEndian.PutUint32(d[0:], w0)
	// Management queue, MAC ID 0, rate_id B for 2.4 GHz.
	w1 := uint32(rtlQSLTMgnt)<<8 | uint32(6)<<16
	if channel > 14 {
		w1 = uint32(rtlQSLTMgnt)<<8 | uint32(1)<<16
	}
	binary.LittleEndian.PutUint32(d[4:], w1)
	rate := uint32(rtlRATE1M)
	if channel > 14 {
		rate = rtlRATE6M
	}
	if descSize == rtlDescSizeNew {
		// USE_RATE + retry limit 12, hardware sequence number in txdw8.
		binary.LittleEndian.PutUint32(d[12:], 1<<8)
		binary.LittleEndian.PutUint32(d[16:], rate|1<<17|12<<18)
		binary.LittleEndian.PutUint32(d[32:], 1<<15)
	} else {
		// Old descriptor: sequence control, hardware sequence number, user rate.
		binary.LittleEndian.PutUint32(d[12:], 1<<31)
		binary.LittleEndian.PutUint32(d[16:], 1<<7|1<<8)
		binary.LittleEndian.PutUint32(d[20:], rate|1<<17|12<<18)
	}
	sum := txChecksum(d)
	binary.LittleEndian.PutUint16(d[28:], sum)
	copy(buf[descSize:], mpdu)
	return buf, nil
}

func (d *driver) injectFrame(mpdu []byte) error {
	d.mu.Lock()
	open := d.cancel != nil && d.tx != nil
	tx := d.tx
	ch := 1
	if p := d.tuned.Load(); p != nil {
		ch = *p
	}
	d.mu.Unlock()
	if !open {
		return fmt.Errorf("%s: transmitter is not open", d.chip)
	}
	buf, err := buildTXFrame(d.chip, mpdu, ch, 64)
	if err != nil {
		return err
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()
	n, err := tx.WriteContext(d.ctx, buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
