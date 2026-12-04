package mt792x

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"math/bits"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// The variable groups precede the MPDU in order 4, 1, 2, 3, 5. The RCPI
// vector is relocated when Connac2 includes group 5.
func decode(f Family, data []byte, antennas uint8) (usr.Frame, bool) {
	if len(data) < 24 {
		return usr.Frame{}, false
	}
	le := binary.LittleEndian
	d0, d1, d2 := le.Uint32(data), le.Uint32(data[4:]), le.Uint32(data[8:])
	typ, flag := d0>>27, (d0>>16)&15
	if typ != PKT_TYPE_NORMAL && typ != C2_PKT_TYPE_NORMAL_MCU && !(typ == PKT_TYPE_RX_EVENT && flag == 1) {
		return usr.Frame{}, false
	}
	end := int(uint16(d0))
	if end > len(data) {
		return usr.Frame{}, false
	}
	var off, pad, rcpi int
	var bad bool
	switch f {
	case MT7921AU:
		if d1&C2_MT_RXD1_NORMAL_BAND_IDX != 0 {
			return usr.Frame{}, false
		}
		bad = d1&C2_MT_RXD1_NORMAL_FCS_ERR != 0
		pad = int(d2 >> C2_MT_RXD2_NORMAL_HDR_OFFSET_SHIFT & C2_MT_RXD2_NORMAL_HDR_OFFSET_MASK)
		off = 24 + 16*bits.OnesCount32(d1&(C2_MT_RXD1_NORMAL_GROUP_4|C2_MT_RXD1_NORMAL_GROUP_1))
		if d1&C2_MT_RXD1_NORMAL_GROUP_2 != 0 {
			off += 8
		}
		if d1&C2_MT_RXD1_NORMAL_GROUP_3 != 0 {
			rcpi = off + 4
			off += 8
			if d1&C2_MT_RXD1_NORMAL_GROUP_5 != 0 {
				rcpi = off + 24
				off += 72
			}
		}
	case MT7925AU:
		bad = le.Uint32(data[12:])&C3_MT_RXD3_NORMAL_FCS_ERR != 0
		pad = int(d2 >> C3_MT_RXD2_NORMAL_HDR_OFFSET_SHIFT & C3_MT_RXD2_NORMAL_HDR_OFFSET_MASK)
		off = 32 + 16*bits.OnesCount32(d1&(C3_MT_RXD1_NORMAL_GROUP_4|C3_MT_RXD1_NORMAL_GROUP_1|C3_MT_RXD1_NORMAL_GROUP_2))
		if d1&C3_MT_RXD1_NORMAL_GROUP_3 != 0 {
			rcpi = off + 12
			off += 16
			if d1&C3_MT_RXD1_NORMAL_GROUP_5 != 0 {
				off += 96
			}
		}
	default:
		return usr.Frame{}, false
	}
	off += 2 * pad
	if off >= end {
		return usr.Frame{}, false
	}
	signal := -128
	if rcpi != 0 {
		signal = rxSignal(f, data[rcpi:rcpi+4], antennas)
	}
	return usr.Frame{MPDU: bytes.Clone(data[off:end]), RSSI: int8(signal), BadFCS: bad}, true
}

func rxSignal(f Family, rcpi []byte, antennas uint8) int {
	best := -128
	if f == MT7921AU {
		for _, v := range rcpi[:bits.OnesCount8(antennas&15)] {
			signal := (int(v) - 220) >> 1
			if signal < 0 && signal > best {
				best = signal
			}
		}
		return best
	}
	for i, v := range rcpi {
		signal := (int(v) - 220) / 2
		if antennas&(1<<i) == 0 || signal > 0 {
			continue
		}
		if signal > best {
			signal, best = best, signal
		}
		switch diff := best - signal; {
		case diff == 0:
			best += 3
		case diff <= 2:
			best += 2
		case diff <= 6:
			best++
		}
	}
	return best
}

// Sample reads an already configured monitor on its current channel. It leaves
// the RF and monitor configuration alone. The RXD does not supply a frequency
// on every chip, so this diagnostic leaves the frame frequency unspecified.
func Sample(ctx context.Context, u *usr.USB, b Board, c Capabilities, receive func(usr.Frame)) error {
	if b.PowerState != MT_TOP_MISC2_FW_N9_RDY || c.AntennaMask == 0 {
		return errors.New("MT792x: sampling requires running firmware and a receive antenna mask")
	}
	in, err := u.In(EP_IN_BULK & 15)
	if err != nil {
		return err
	}
	buf := make([]byte, 16384)
	for ctx.Err() == nil {
		n, err := in.ReadContext(ctx, buf)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
		if frame, ok := decode(b.Family, buf[:n], c.AntennaMask); ok {
			receive(frame)
		}
	}
	return ctx.Err()
}
