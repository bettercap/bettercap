// SPDX-License-Identifier: ISC
package ar7010

import "encoding/binary"

func (p *phy) spurChannels(is2G bool) [5]uint16 {
	var spurs [5]uint16
	for i := range spurs {
		spurs[i] = arNoSpur
	}
	if len(p.board.eeprom) == 0 {
		return spurs
	}
	offset := -1
	if p.is9287() {
		if len(p.board.eeprom) >= e9287Modal+e9287ModalLen {
			offset = e9287Modal + 79
		}
	} else {
		modal := defModal5G
		if is2G {
			modal = defModal2G
		}
		if modal+defModalLen <= len(p.board.eeprom) {
			offset = modal + 84
		}
	}
	if offset < 0 {
		return spurs
	}
	for i := range spurs {
		spurs[i] = binary.LittleEndian.Uint16(p.board.eeprom[offset+4*i:])
	}
	return spurs
}

func (p *phy) mitigateSpur(channel int) {
	is2G := channel <= 14
	freq := 0
	if channel <= 14 {
		freq = 2407 + 5*channel
		if channel == 14 {
			freq = 2484
		}
	} else {
		// The caller only needs the center frequency here.
		for _, candidate := range []int{36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 149, 153, 157, 161, 165} {
			if channel == candidate {
				freq = 5000 + 5*candidate
				break
			}
		}
	}
	p.change(arPhyForceClkenCCK, arPhyForceClkenMRC, 0)
	spur := int(arNoSpur)
	for _, raw := range p.spurChannels(is2G) {
		if raw == arNoSpur {
			break
		}
		center := int(raw)/10 + baseFreq2GHz
		if !is2G {
			center = int(raw)/10 + baseFreq5GHz
		}
		delta := center - freq
		if delta > -95 && delta < 95 {
			spur = delta
			break
		}
	}
	if spur == int(arNoSpur) {
		return
	}
	bin := spur * 320
	p.change(arPhyTimingCtrl4, 0, arPhyTimingCtrl4SpurRSSI|arPhyTimingCtrl4SpurFilt|
		arPhyTimingCtrl4ChanMask|arPhyTimingCtrl4PilotMask)
	p.write(arPhySpurReg, arPhySpurMaskRateCntl|arPhySpurEnableMaskPpm|arPhySpurMaskRateSel|
		arPhySpurEnableVitRssi|packed(arPhySpurRSSIThresh, spurRSSIThresh))
	denom := 400
	if is2G {
		denom = 440
	}
	phase := ((spur * 524288) / 100) & arPhyTiming11Delta
	freqSD := ((spur * 2048) / denom) & 0x3ff
	p.write(arPhyTiming11, arPhyTiming11SpurAGC|packed(arPhyTiming11SpurSD, uint32(freqSD))|
		packed(arPhyTiming11Delta, uint32(phase)))
	p.write(arPhySFCorrExt, 0)
	p.spurMasks(bin)
}

func (p *phy) spurMasks(bin int) {
	pilot := [...]uint32{arPhyTiming7, arPhyTiming8, arPhyPilotMask0, arPhyPilotMask1}
	channel := [...]uint32{arPhyTiming9, arPhyTiming10, arPhyChannelMask0, arPhyChannelMask1}
	subcarrier := -6000
	var regs []setting
	for i, reg := range pilot {
		var mask uint32
		for bit := 0; bit < 30; bit++ {
			if subcarrier > bin-100 && subcarrier < bin+100 {
				mask |= 1 << bit
			}
			subcarrier += 100
		}
		if i == 1 {
			subcarrier += 100
		}
		regs = append(regs, setting{reg, mask}, setting{channel[i], mask})
	}
	masks := [...]struct {
		reg, mirror uint32
		indices     []int
	}{
		{arPhyBinMask1, arPhyMask2M46_61, []int{-46, -47, -48, -49, -50, -51, -52, -53, -54, -55, -56, -57, -58, -59, -60, -61}},
		{arPhyBinMask2, arPhyMask2M31_45, []int{-31, -32, -33, -34, -35, -36, -37, -48, -39, -40, -41, -42, -43, -44, -45}},
		{arPhyBinMask3, arPhyMask2M16_30, []int{-16, -16, -18, -18, -20, -20, -22, -22, -24, -24, -25, -26, -27, -28, -29, -30}},
		{arPhyMaskCtl, arPhyMask2M00_15, []int{0, -1, -2, -3, -4, -5, -6, -7, -8, -9, -10, -11, -12, -13, -14, -15}},
		{arPhyBinMask2_1, arPhyMask2P15_01, []int{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}},
		{arPhyBinMask2_2, arPhyMask2P30_16, []int{30, 29, 28, 27, 26, 25, 24, 23, 22, 21, 20, 19, 18, 17, 16}},
		{arPhyBinMask2_3, arPhyMask2P45_31, []int{45, 44, 43, 42, 41, 40, 39, 38, 37, 36, 35, 34, 33, 32, 31}},
		{arPhyBinMask2_4, arPhyMask2P61_45, []int{61, 60, 59, 58, 57, 56, 55, 54, 53, 52, 51, 50, 49, 48, 47, 46}},
	}
	for _, m := range masks {
		var mask uint32
		for _, idx := range m.indices {
			mask <<= 2
			if idx != 0 && idx*100 > bin-75 && idx*100 < bin+75 {
				mask |= 1
			}
		}
		regs = append(regs, setting{m.reg, mask}, setting{m.mirror, mask})
	}
	p.writes(regs...)
}
