// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import "encoding/binary"

// The four gain bands are 2.4 GHz and the low, middle and high 5 GHz subbands.
// Each receiver stores its LNA and TIA gain errors, one-dB compression points,
// and receive-power offsets for the primary and secondary subchannels.
type pathGain struct {
	lna, opLNA [7]byte
	tia        [2]byte
	opTIA      [8]byte
	offsets    [4][8]byte
}
type rxGain [4][2]pathGain

func decodeGain(program []regPair) rxGain {
	var result rxGain
	for _, p := range program {
		kind, path, width, band, group := p.addr&255, (p.addr>>8)&15, (p.addr>>12)&15, (p.addr>>16)&255, p.addr>>24
		if path > 1 || width != 0 || band >= 4 || (p.addr >= 0xf9 && p.addr <= 0xfe) {
			continue
		}
		g := &result[band][path]
		var data [4]byte
		binary.LittleEndian.PutUint32(data[:], p.value)
		switch group {
		case 0, 3:
			table := g.lna[:]
			if group == 3 {
				table = g.opLNA[:]
			}
			switch kind {
			case 0:
				copy(table, data[:])
			case 1:
				copy(table[4:], data[:3])
			case 2:
				if group == 3 {
					copy(g.opTIA[:], data[:])
				} else {
					copy(g.tia[:], data[:2])
				}
			case 3:
				if group == 3 {
					copy(g.opTIA[4:], data[:])
				}
			}
		case 1:
			sub := kind >> 4
			if sub < 4 {
				start := 0
				if sub == 3 && kind&15 != 0 {
					start = 4
				}
				copy(g.offsets[sub][start:], data[:min(1<<sub, 4)])
			}
		}
	}
	return result
}

func (r *registers) signalGain(phy, path, band int, g *pathGain) {
	lna, tia, opLNA, opTIA := lna5G[:], tia5G[:], opLNA5G[:], opTIA5G[:]
	if band == 0 {
		lna, tia, opLNA, opTIA = lna2G[:], tia2G[:], opLNA2G[:], opTIA2G[:]
	}
	for _, group := range []struct {
		fields [][3]uint32
		values []byte
	}{
		{lna, g.lna[:]}, {tia, g.tia[:]}, {opLNA, g.opLNA[:]}, {opTIA, g.opTIA[:]},
	} {
		for i, f := range group.fields {
			r.bbField(phy, f[path], f[2], uint32(int8(group.values[i])))
		}
	}
	for sub, table := range [...][][2]uint32{rpl160[:], rpl80[:], rpl40[:], rpl20[:]} {
		for i, f := range table {
			r.bbField(phy, f[0]|uint32(path)<<10, f[1], uint32(int8(g.offsets[3-sub][i])))
		}
	}
}
func (r *registers) gainOffset(board *Factory, path, band int) {
	if !board.GainValid {
		return
	}
	if band == 0 {
		value := -int(board.Gain[path][GAIN_OFFSET_2G_CCK])
		frac := value & 3
		adjust := uint32((-frac & 3) * 2)
		r.bbField(0, R_MGAIN_BIAS, B_MGAIN_BIAS_BW20, adjust)
		r.bbField(0, R_MGAIN_BIAS, B_MGAIN_BIAS_BW40, adjust)
		r.bbField(0, R_CCK_RPL_OFST, B_CCK_RPL_OFST, uint32(((value+3)>>2)+0xdc))
	}
	offset := int(board.Gain[path][GAIN_OFFSET_2G_OFDM+band])
	r.bbField(0, rssiOffset[path], 0xff000000, uint32(offset+0xf8))
	remainder := -4 * offset
	var parts [3]uint32
	for i := range parts {
		part := max(-128, min(127, remainder))
		parts[i] = uint32(part)
		remainder -= part
	}
	r.bbField(0, rplBias[path], 0xff, parts[0])
	r.bbField(0, rplExt[path], 0xff, parts[1])
	r.bbField(0, rplExt[path], 0xff00, parts[2])
	r.bbField(0, tbBias[path], 0xff0000, parts[0])
	r.bbField(0, tbExt[path], 0xff0000, parts[1])
	r.bbField(0, tbExt[path], 0xff000000, parts[2])
}
