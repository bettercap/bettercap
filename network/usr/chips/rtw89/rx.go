package rtw89

import (
	"bytes"
	"context"
	"encoding/binary"
	"iter"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type record struct {
	kind    byte
	payload []byte
	rssi    int8
	badFCS  bool
}

// records walks the 16-byte aligned BE RX aggregates, keeping chipset events
// distinct from FCS-inclusive 802.11 records. Payloads borrow the input buffer.
func records(buf []byte) iter.Seq[record] {
	return func(yield func(record) bool) {
		le := binary.LittleEndian
		for len(buf) >= 24 {
			d := le.Uint32(buf)
			desc := 24 + 16*int(d>>31)
			phy := int(d>>22&3) * 8
			off := desc + int(d>>14&3)*2 + int(d>>18&3)*8 + int(d>>20&3)*16 + phy
			size := int(d & 0x3fff)
			end := off + size
			if size == 0 || end > len(buf) {
				return
			}
			item := record{kind: byte(d >> 24 & 63), payload: buf[off:end], rssi: -128}
			switch item.kind {
			case 0:
				if size > 4 && d&(1<<30) == 0 {
					item.payload = item.payload[:size-4]
					if phy == 8 {
						v := le.Uint16(buf[desc:]) & 0xfff
						if v > 1 && v>>2 <= 110 {
							item.rssi = int8(int(v>>2) - 110)
						}
					}
					item.badFCS = le.Uint32(buf[12:])&(1<<6) != 0
					if !yield(item) {
						return
					}
				}
			case 10:
				if size >= 8 && !yield(item) {
					return
				}
			}
			next := (end + 15) &^ 15
			if next >= len(buf) {
				return
			}
			buf = buf[next:]
		}
	}
}

// Sample reads a previously configured monitor on its current channel.
func Sample(ctx context.Context, u *usr.USB, receive func(usr.Frame)) error {
	in, _, err := endpoints(u)
	if err != nil {
		return err
	}
	ep, err := u.In(in[0])
	if err != nil {
		return err
	}
	buf := make([]byte, 20480)
	for ctx.Err() == nil {
		n, err := ep.ReadContext(ctx, buf)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
		for r := range records(buf[:n]) {
			if r.kind == 0 {
				receive(usr.Frame{MPDU: bytes.Clone(r.payload), RSSI: r.rssi, BadFCS: r.badFCS})
			}
		}
	}
	return ctx.Err()
}
