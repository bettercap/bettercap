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
	return decodeAggregate(data, freq, signal8822B)
}

type rxRecord struct {
	header, phy, payload []byte
	flags                uint32
}

func rxRecords(transfer []byte) iter.Seq[rxRecord] {
	return func(yield func(rxRecord) bool) {
		data := transfer
		const hdr = 24
		for len(data) >= hdr {
			w := binary.LittleEndian.Uint32(data)
			n := int(w & 0x3fff)
			phyEnd := hdr + 8*int(w>>16&15)
			start := phyEnd + int(w>>24&3)
			end := start + n
			if n == 0 || end > len(data) {
				return
			}
			if !yield(rxRecord{data[:hdr], data[hdr:phyEnd], data[start:end], w}) {
				return
			}
			data = data[min((end+7)&^7, len(data)):]
		}
	}
}

func decodeAggregate(transfer []byte, freq int, signal func([]byte) int8) iter.Seq[usr.Frame] {
	return func(yield func(usr.Frame) bool) {
		rates := [...]byte{2, 4, 11, 22, 12, 18, 24, 36, 48, 72, 96, 108}
		for rec := range rxRecords(transfer) {
			if len(rec.payload) > 4 && rec.flags&0xc000 == 0 && rec.header[11]&0x10 == 0 {
				f := usr.Frame{MPDU: bytes.Clone(rec.payload[:len(rec.payload)-4]), Freq: freq, RSSI: -128}
				if rec.flags&(1<<26) != 0 {
					f.RSSI = signal(rec.phy)
				}
				if rate := int(rec.header[12] & 0x7f); rate < len(rates) {
					f.Rate = rates[rate]
				}
				if !yield(f) {
					return
				}
			}
		}
	}
}

// Sample8822BU reads a previously initialized monitor on its current channel.
func Sample8822BU(ctx context.Context, u *usr.USB, onFrame func(usr.Frame)) error {
	return sampleMonitor(ctx, u, 0xa, false, onFrame)
}

// Sample8821CU reads a monitor previously configured on the WLAN interface.
// Board wiring and the live AGC latch select the appropriate CCK gain table.
func Sample8821CU(ctx context.Context, u *usr.USB, b Board8821CU, onFrame func(usr.Frame)) error {
	return sampleMonitor(ctx, u, 9, b.frontEnd().btg, onFrame)
}

// Sample8822CU samples the current channel of an already running monitor.
func Sample8822CU(ctx context.Context, u *usr.USB, onFrame func(usr.Frame)) error {
	return sampleMonitor(ctx, u, 0x13, false, onFrame)
}

func sampleMonitor(ctx context.Context, u *usr.USB, chip byte, btg bool, onFrame func(usr.Frame)) error {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil || u.In == nil || u.Intf == nil || onFrame == nil {
		return errors.New("rtw88 monitor requires a claimed WLAN interface and a frame consumer")
	}
	if (chip == 9 || chip == 0x13) && u.Intf.Setting.Class != gousb.ClassVendorSpec {
		return errors.New("rtw88 requires its vendor-class WLAN interface")
	}
	r := registers{ctx: ctx, usb: u}
	id := r.read(reg_sys_cfg2, 1)
	ready := r.read(reg_mcufw_ctrl, 2)
	control := r.read(reg_cr, 2)
	rcr := r.read(reg_rcr, 4)
	if r.err != nil {
		return r.err
	}
	if id != uint32(chip) || ready != 0xc078 || control&macRX == 0 || rcr&0x90000001 != 0x90000001 {
		return errors.New("rtw88 requires running firmware with monitor reception enabled")
	}
	signal := signal8822B
	rfWindow := uint16(0x2800)
	switch chip {
	case 9:
		newAGC := r.read(0xa9c, 4)&(1<<17) != 0
		signal = cck8821C{newAGC: newAGC, btg: btg}.signal
	case 0x13:
		rfWindow = 0x3c00
		signal = r.cckBounds8822C().signal
	}
	rf := r.read(rfWindow+0x18*4, 4)
	if r.err != nil {
		return r.err
	}
	channel := int(rf & 0xff)
	if channel == 0 || channel > 177 || (channel > 14 && channel < 36) {
		return fmt.Errorf("unexpected rtw88 RF channel %d", channel)
	}
	if (chip == 9 || chip == 0x13) && (rf&(1<<16) != 0) != (channel > 14) {
		return fmt.Errorf("rtw88 synthesizer band disagrees with channel %d", channel)
	}
	ep, ok := u.Intf.Setting.Endpoints[0x84]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return errors.New("rtw88 monitor bulk IN endpoint 4 is missing")
	}
	input, err := u.In(4)
	if err != nil {
		return err
	}
	buf := make([]byte, 32768)
	for ctx.Err() == nil {
		n, err := input.ReadContext(ctx, buf)
		for f := range decodeAggregate(buf[:n], usr.ChannelFreq(channel), signal) {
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
