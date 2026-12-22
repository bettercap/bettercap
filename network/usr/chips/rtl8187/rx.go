package rtl8187

import (
	"bytes"
	"encoding/binary"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (d *driver) receive(read readBulk) {
	defer close(d.done)
	defer close(d.frames)
	buffer := make([]byte, 0x2400)
	for d.ctx.Err() == nil {
		tuned := d.tuned.Load()
		n, err := read(d.ctx, buffer)
		if err != nil {
			return
		}
		if tuned == nil || tuned != d.tuned.Load() || n < 0 || n > len(buffer) {
			continue
		}
		f, ok := decode(buffer[:n], d.board.b, *tuned)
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

func decode(urb []byte, b bool, ch int) (usr.Frame, bool) {
	size := 16
	if b {
		size = 20
	}
	if len(urb) < size {
		return usr.Frame{}, false
	}
	desc := urb[len(urb)-size:]
	flags := binary.LittleEndian.Uint32(desc)
	length := int(flags & 0xfff)
	if length < 14 || length > len(urb)-size || flags&(URTW_RX_FLAG_CRC32_ERR|URTW_RX_FLAG_RX_ERR|URTW_RX_FLAG_DMA_FAIL) != 0 {
		return usr.Frame{}, false
	}
	rssi := -4 - (27 * int(desc[6]) >> 6)
	if b {
		rssi = 14 - int(desc[14])/2
	}
	rates := [...]byte{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}
	index := int(flags >> 20 & 15)
	var rate byte
	if index < len(rates) {
		rate = rates[index]
	}
	return usr.Frame{MPDU: bytes.Clone(urb[:length-4]), Freq: usr.ChannelFreq(ch), RSSI: int8(rssi), Rate: rate, ShortPreamble: flags&URTW_RX_FLAG_SPLCP != 0}, true
}
