package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func signal8822B(p []byte) int8 {
	if len(p) < 2 {
		return -128
	}
	var paths []byte
	switch p[0] & 15 {
	case 0:
		paths = p[1:2]
	case 1, 2:
		if len(p) < 3 {
			return -128
		}
		paths = p[1:3]
	default:
		return -128
	}
	var best int8
	valid := false
	for _, raw := range paths {
		v := int8(raw - 110)
		if v <= 0 && (!valid || v > best) {
			best, valid = v, true
		}
	}
	if !valid {
		return -110
	}
	return best
}

// decode8822B walks one bulk transfer. Every emitted MPDU owns its storage.
func decode8822B(data []byte, freq int) iter.Seq[usr.Frame] {
	return func(yield func(usr.Frame) bool) {
		const hdr = 24
		rates := [...]byte{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}
		for len(data) >= hdr {
			w := binary.LittleEndian.Uint32(data)
			length := int(w & 0x3fff)
			phyEnd := hdr + 8*int(w>>16&15)
			start := phyEnd + int(w>>24&3)
			end := start + length
			if length == 0 || end > len(data) {
				return
			}
			if length > 4 && w&0xc000 == 0 && data[11]&0x10 == 0 {
				f := usr.Frame{MPDU: bytes.Clone(data[start : end-4]), Freq: freq, RSSI: -128}
				if w&(1<<26) != 0 {
					f.RSSI = signal8822B(data[hdr:phyEnd])
				}
				if rate := int(data[12] & 0x7f); rate < len(rates) {
					f.Rate = rates[rate]
				}
				if !yield(f) {
					return
				}
			}
			data = data[min((end+7)&^7, len(data)):]
		}
	}
}

// Sample8822BU reads a previously initialized monitor on its current channel.
func Sample8822BU(ctx context.Context, u *usr.USB, onFrame func(usr.Frame)) error {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil || u.In == nil || u.Intf == nil || onFrame == nil {
		return errors.New("RTL8822BU monitor requires a claimed WLAN interface and a frame consumer")
	}
	r := registers{ctx: ctx, usb: u}
	id := r.read(reg_sys_cfg2, 1)
	ready := r.read(reg_mcufw_ctrl, 2)
	control := r.read(reg_cr, 2)
	rcr := r.read(reg_rcr, 4)
	rf := r.read(0x2800+0x18*4, 4)
	if r.err != nil {
		return r.err
	}
	if id != 0xa || ready != 0xc078 || control&(1<<9) == 0 || rcr&0x90000001 != 0x90000001 {
		return errors.New("RTL8822BU requires running firmware with monitor reception enabled")
	}
	channel := int(rf & 0xff)
	if channel == 0 || channel > 177 || (channel > 14 && channel < 36) {
		return fmt.Errorf("unexpected RTL8822BU RF channel %d", channel)
	}
	ep, ok := u.Intf.Setting.Endpoints[0x84]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return errors.New("RTL8822BU monitor bulk IN endpoint 4 is missing")
	}
	input, err := u.In(4)
	if err != nil {
		return err
	}
	buf := make([]byte, 32768)
	for ctx.Err() == nil {
		n, err := input.ReadContext(ctx, buf)
		for f := range decode8822B(buf[:n], usr.ChannelFreq(channel)) {
			onFrame(f)
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
	}
	return ctx.Err()
}
