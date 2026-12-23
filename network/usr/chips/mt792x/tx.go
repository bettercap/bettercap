package mt792x

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	mt792xTXDSize      = 64
	mt792xHeaderSize   = 4
	mt792xMaxTXFrame   = 4096
	mt792xQIDXBE       = 1 // MT_LMAC_AC01 for AC_BE
	mt792xTxTypeSF     = 1
	mt792xHdrFormat802 = 2
	mt792xBasicRateTbl = 11
)

func dot11HeaderLen(fc uint16) int {
	typ := (fc >> 2) & 3
	length := 24
	if typ == 2 {
		if fc&0x0300 == 0x0300 { // ToDS and FromDS
			length += 6
		}
		if fc&0x0080 != 0 { // QoS data
			length += 2
		}
	}
	if typ == 1 && fc&0x0004 != 0 { // control frame with FCS? keep base
		length = 16
	}
	return length
}

func buildTXFrame(f Family, mpdu []byte, channel int) ([]byte, error) {
	if f != MT7921AU && f != MT7925AU {
		return nil, fmt.Errorf("unsupported %s", f)
	}
	if len(mpdu) < 24 || len(mpdu) > mt792xMaxTXFrame {
		return nil, fmt.Errorf("MT792x invalid frame length %d", len(mpdu))
	}
	fc := binary.LittleEndian.Uint16(mpdu)
	typ, subtype := byte((fc>>2)&3), byte((fc>>4)&0xf)
	multicast := mpdu[4]&1 != 0
	hdrLen := dot11HeaderLen(fc)
	if hdrLen > len(mpdu) {
		return nil, errors.New("MT792x truncated 802.11 header")
	}
	sn := binary.LittleEndian.Uint16(mpdu[22:]) >> 4

	// USB/SDIO header followed by the 64-byte TXWI and the MPDU.
	buf := make([]byte, mt792xHeaderSize+mt792xTXDSize+len(mpdu))
	hdr := buf[:mt792xHeaderSize]
	txwi := buf[mt792xHeaderSize : mt792xHeaderSize+mt792xTXDSize]
	payload := buf[mt792xHeaderSize+mt792xTXDSize:]
	txBytes := mt792xTXDSize + len(mpdu)
	binary.LittleEndian.PutUint32(hdr, uint32(txBytes))
	binary.LittleEndian.PutUint32(txwi[0:], uint32(txBytes&0xffff)|uint32(mt792xTxTypeSF)<<23|uint32(mt792xQIDXBE)<<25)

	if f == MT7921AU {
		w1 := uint32(1)<<31 | uint32(mt792xHdrFormat802)<<16 | uint32(hdrLen/2)<<11
		binary.LittleEndian.PutUint32(txwi[4:], w1)
		w2 := uint32(typ)<<4 | uint32(subtype) | uint32(1)<<31 | uint32(1)<<13
		if multicast {
			w2 |= 1 << 10
		}
		binary.LittleEndian.PutUint32(txwi[8:], w2)
		w3 := uint32(15)<<11 | uint32(1)<<28 | uint32(1)<<31 | uint32(sn)<<16
		binary.LittleEndian.PutUint32(txwi[12:], w3)
		rate := uint32(0) // CCK 1M
		if channel > 14 {
			rate = 1<<6 | 11 // OFDM 6M
		}
		binary.LittleEndian.PutUint32(txwi[24:], uint32(1)<<2|rate<<16)
		// USB path records frame type/subtype in TXD8.
		binary.LittleEndian.PutUint32(txwi[32:], uint32(typ)<<4|uint32(subtype))
	} else {
		// Connac3 (MT7925): fixed rate uses the basic rates table index.
		w1 := uint32(mt792xHdrFormat802)<<14 | uint32(hdrLen/2)<<16 | uint32(1)<<31
		binary.LittleEndian.PutUint32(txwi[4:], w1)
		w2 := uint32(typ)<<4 | uint32(subtype) | uint32(1)<<13
		binary.LittleEndian.PutUint32(txwi[8:], w2)
		w3 := uint32(15)<<11 | uint32(1)<<28 | uint32(1)<<31 | uint32(sn)<<16
		if multicast {
			w3 |= 1 << 4 // MT_TXD3_BCM
		}
		binary.LittleEndian.PutUint32(txwi[12:], w3)
		w6 := uint32(1)<<2 | uint32(1)<<3 | uint32(1)<<4 | uint32(mt792xBasicRateTbl)<<16
		binary.LittleEndian.PutUint32(txwi[24:], w6)
	}
	copy(payload, mpdu)

	// Linux pads with round_up(len,4)-len+4 bytes for the USB frame boundary.
	total := mt792xHeaderSize + mt792xTXDSize + len(mpdu)
	pad := (4-total%4)%4 + 4
	buf = append(buf, make([]byte, pad)...)
	return buf, nil
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	bus := d.bus
	ctx := d.ctx
	ch := int(d.ch.Load())
	d.mu.Unlock()
	if bus == nil || ctx == nil || ch == 0 {
		return fmt.Errorf("%s transmitter is not open", d.f)
	}
	buf, err := buildTXFrame(d.f, mpdu, ch)
	if err != nil {
		return err
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()
	n, err := bus.firmware(ctx, buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
