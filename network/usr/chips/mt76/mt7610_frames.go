package mt76

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Aggregation is disabled in startMCU. Each bulk transfer carries one record.
// The DMA length covers RXWI, MPDU and alignment. The FCE word follows it.
func frame7610(data []byte, channel int) (usr.Frame, bool) {
	const rxwi = 32
	var f usr.Frame
	if len(data) < 4+rxwi+4 || channel == 0 {
		return f, false
	}
	n := int(binary.LittleEndian.Uint16(data))
	if n%4 != 0 || n < rxwi || n+4 > len(data) {
		return f, false
	}
	end := 4 + n
	if end == len(data) {
		// Some transfers include the FCE word in the reported length.
		end -= 4
	}
	if end < 4+rxwi || end+4 > len(data) || binary.LittleEndian.Uint32(data[end:])>>30 != 0 {
		return f, false
	}
	return decodeMT76x02RXWI(data[4:end], channel)
}

// wi contains the 32-byte RXWI followed by the frame, optional L2 pad and
// transfer alignment. Both chips report the de-padded MPDU size in RXWI.
func decodeMT76x02RXWI(wi []byte, channel int) (usr.Frame, bool) {
	var f usr.Frame
	if len(wi) < 32 || channel == 0 {
		return f, false
	}
	flags := binary.LittleEndian.Uint32(wi)
	if flags&(MTW_RX_CRCERR|MTW_RX_ICVERR|MTW_RX_MICERR) != 0 {
		return f, false
	}
	size := int(binary.LittleEndian.Uint16(wi[6:]) & 0x3fff)
	body := wi[32:]
	if size < 10 || size > len(body) {
		return f, false
	}
	if flags&MTW_RX_L2PAD != 0 {
		hdr := 24
		fc := binary.LittleEndian.Uint16(body)
		if fc&0x0300 == 0x0300 {
			hdr += 6
		}
		if fc&0x008c == 0x0088 {
			hdr += 2
			if fc&0x8000 != 0 {
				hdr += 4
			}
		}
		if hdr > size || size+2 > len(body) {
			return f, false
		}
		f.MPDU = make([]byte, size)
		copy(f.MPDU, body[:hdr])
		copy(f.MPDU[hdr:], body[hdr+2:size+2])
	} else {
		f.MPDU = bytes.Clone(body[:size])
	}
	phy := binary.LittleEndian.Uint16(wi[10:])
	rate := int(phy & 0x3f)
	switch phy >> MT7650_PHY_SHIFT {
	case 0:
		f.ShortPreamble = rate >= 8
		f.Rate = [4]uint8{2, 4, 11, 22}[rate&3]
	case 1:
		if rate < 8 {
			f.Rate = [8]uint8{12, 18, 24, 36, 48, 72, 96, 108}[rate]
		}
	}
	f.RSSI = int8(wi[12])
	f.Freq = usr.ChannelFreq(channel)
	return f, true
}

func (d *mt7610) receive() {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, 16384)
	for {
		ch := d.channel.Load()
		n, err := d.rx.ReadContext(d.ctx, buf)
		if err != nil {
			return
		}
		if ch != d.channel.Load() {
			continue
		}
		f, ok := frame7610(buf[:n], int(ch))
		if !ok {
			continue
		}
		select {
		case d.frames <- f:
		case <-d.ctx.Done():
			return
		}
	}
}

// probePacket builds only the diagnostic broadcast probe. Firmware appends the FCS.
func (d *mt7610) probePacket(ch int) []byte {
	const ssid = "bettercap-tx-test"
	frame := make([]byte, 24)
	frame[0] = 0x40
	bcast := [6]byte{255, 255, 255, 255, 255, 255}
	copy(frame[4:10], bcast[:])
	copy(frame[10:16], d.MAC())
	copy(frame[16:22], bcast[:])
	binary.LittleEndian.PutUint16(frame[22:], d.probeSeq<<4)
	frame = append(frame, 0, byte(len(ssid)))
	frame = append(frame, ssid...)
	var rate uint16 // CCK 1 Mb/s or OFDM 6 Mb/s
	if ch <= 14 {
		frame = append(frame, 1, 4, 0x82, 0x84, 0x8b, 0x96, 3, 1, byte(ch))
	} else {
		frame = append(frame, 1, 8, 0x8c, 18, 0x98, 36, 0xb0, 72, 96, 108)
		rate = 1 << 13
	}
	const txwi = 20
	n := (txwi + len(frame) + 3) &^ 3
	packet := make([]byte, 4+n+4)
	putLE32(packet, uint32(n)|1<<19|1<<24) // native 802.11, no key, management queue
	packet[5] = 3                          // IFS_BACKOFF for a management probe
	binary.LittleEndian.PutUint16(packet[6:], rate)
	packet[9] = 0xff // broadcast WCID
	binary.LittleEndian.PutUint16(packet[10:], uint16(len(frame)))
	copy(packet[4+txwi:], frame)
	return packet
}

func (d *mt7610) SendDiagnosticProbe() error {
	if d.receiveOnly {
		return errors.ErrUnsupported
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	ch := int(d.channel.Load())
	if d.cancel == nil || ch == 0 {
		return errors.New("mt7610: diagnostic probe needs an open, tuned radio")
	}
	if err := writeBulk(d.ctx, d.probe, d.probePacket(ch)); err != nil {
		return fmt.Errorf("mt7610: diagnostic probe: %w", err)
	}
	d.probeSeq++
	return nil
}

// TX_STA_CNT1 counts successful transmissions in its low half and clears on read.
func (d *mt7610) TXCount() (uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return 0, errors.New("mt7610: radio is closed")
	}
	v, err := d.read(MTW_TX_STA_CNT1)
	if err != nil {
		return 0, err
	}
	d.txTotal += uint64(uint16(v))
	return d.txTotal, nil
}
