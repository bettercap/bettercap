// SPDX-License-Identifier: ISC
// EEPROM TX power calibration, PDADC tables and open-loop compensation
// follow Linux ath9k eeprom.c, eeprom_def.c, eeprom_9287.c, hw.c,
// ar9002_phy.c and ar9002_calib.c.
package ar7010

import (
	"encoding/binary"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	ar5416RateSize = 35

	rate6mb, rate9mb, rate12mb, rate18mb, rate24mb, rate36mb, rate48mb, rate54mb = 0, 1, 2, 3, 4, 5, 6, 7
	rate1l, rate2l, rate2s, rate5_5l, rate5_5s, rate11l, rate11s, rateXr         = 8, 9, 10, 11, 12, 13, 14, 15
	rateHt20_0, rateHt20_1, rateHt20_2, rateHt20_3                               = 16, 17, 18, 19
	rateHt20_4, rateHt20_5, rateHt20_6, rateHt20_7                               = 20, 21, 22, 23
	rateHt40_0, rateHt40_7                                                       = 24, 31
	rateDupCck, rateDupOfdm, rateExtCck, rateExtOfdm                             = 32, 33, 34, 35

	maxRatePower               = 63
	maxCombinedPower           = 254
	defaultPowerLimit          = 40 // 20 dBm in half-dBm units
	ar5416BchanUnused          = 0xff
	ar5416NumPdadcValues       = 128
	ar5416MaxPwrRangeHalfDB    = 64
	ar9280TxGainTableSize      = 22
	ar5416PwrTableOffsetDB     = -5
	ar9287PwrTableOffsetDB     = -5
	powerCorrectionTwoChain    = 6
	powerCorrectionThreeChain  = 10
	ar5416Num2GCalPiers        = 4
	ar5416Num5GCalPiers        = 8
	ar5416Num2GCckTargetPowers = 3
	ar9287Num2GCckTargetPowers = 3
	ar5416Num2G20TargetPowers  = 4
	ar9287Num2G20TargetPowers  = 3
	ar9287Num2GCalPiers        = 3
	ar5416Num5G20TargetPowers  = 8
	ar5416NumCtlModes5G        = 2
	ar5416NumCtlModes2G        = 3
	ar5416NumCtlsDef           = 24
	ar5416NumBandEdges         = 8
	ar9287NumCtls              = 12
	ar9287NumBandEdges         = 4
	ar5416PdGainsInMask        = 4
	ar5416PdGainIcepts         = 5
	ar9287PdGainIcepts         = 1
)

const (
	ctl11a      = 0
	ctl11b      = 1
	ctl11g      = 2
	ctl2ght20   = 5
	ctl5ght20   = 6
	ctl2ght40   = 7
	ctl5ght40   = 8
	sdNoCtl     = 0xe0
	noCtl       = 0xff
	ctlModeM    = 0xf
	extAdditive = 0x8000
)

const (
	// eeprom_def.c layout offsets (struct ar5416_eeprom_def).
	defModal5GOff       = 128
	defModal2GOff       = 232
	defCalFreq5GOff     = 336
	defCalFreq2GOff     = 344
	defCalPier5GOff     = 348
	defCalPier2GOff     = 988
	defTarget5GOff      = 1788
	defTarget5GHT20Off  = 1828
	defTargetCckOff     = 1972
	defTarget2GOff      = 1987
	defTarget2GHT20Off  = 2007
	defCtlIndexOff      = 2079
	defCtlDataOff       = 2103
	defCalPierSize      = 40
	defCtlSize          = 48
	defCtlEdgesPerChain = 8

	// eeprom_9287.c layout offsets (struct ar9287_eeprom).
	e9287CalFreqOff    = 195
	e9287CalPierOff    = 198
	e9287TargetCckOff  = 438
	e9287Target2GOff   = 453
	e9287Target2GHT20  = 468
	e9287CtlIndexOff   = 522
	e9287CtlDataOff    = 534
	e9287CtlSize       = 16
	e9287CtlEdgesChain = 4
	e9287CalPierSize   = 40

	arPhyPDAdcBase          = 0xa280 // AR_PHY_BASE + (672 << 2)
	ar9280TxGainTbl1        = 0xa300
	arPhyTxPwrCtrl4         = 0xa264
	arPhyTxPwrCtrl6_0       = 0xa270
	arPhyTxPwrCtrl6_1       = 0xb270
	arPhyTxPwrCtrl7         = 0xa274
	arPhyTxPwrCtrl9         = 0xa27c
	arPhyCh0TxPwrCtrl11     = 0xa398
	arPhyCh1TxPwrCtrl11     = 0xb398
	arPhyTxPwrCtrl11Temp    = 0x0000fc00
	arPhyTxPwrCtrl9ResDcRm  = 0x80000000
	ar9287AnTxpc0           = 0x7898
	ar9287AnTxpc0ModeMask   = 0x0000c000
	ar9287AnTxpc0TempSense  = 2
	arPhyTxGainMask         = 0x0007f000
	arPhyTxGainShift        = 12
	arPhyTxPwrCtrl4PdAvg    = 0x000001fe
	arPhyTxPwrCtrl6ErrMode  = 0x03000000
	arPhyTxPwrCtrl7InitGain = 0x01f80000
	arPhyTpcRG1NumGain      = 0x0000c000
	arPhyTpcRG1Gain1        = 0x00030000
	arPhyTpcRG1Gain2        = 0x000c0000
	arPhyTpcRG1Gain3        = 0x00300000
	arPhyTpcRG5Overlap      = 0x0000000f
	arPhyTpcRG5Bound1       = 0x000003f0
	arPhyTpcRG5Bound2       = 0x0000fc00
	arPhyTpcRG5Bound3       = 0x003f0000
	arPhyTpcRG5Bound4       = 0x0fc00000
)

type olcState struct {
	originalGain [ar9280TxGainTableSize]int
	initPDADC    int
	pdadcDelta   int
	gainInit     bool
}

func powSm(v int16, shift uint) uint32 {
	return uint32(uint16(v)&0x3f) << shift
}

func freqToFBin(freq int, is2G bool) uint8 {
	if is2G {
		return uint8(freq - 2300)
	}
	return uint8((freq - 4800) / 5)
}

func fbinToFreq(bin uint8, is2G bool) int {
	if bin == ar5416BchanUnused {
		return int(bin)
	}
	if is2G {
		return 2300 + int(bin)
	}
	return 4800 + 5*int(bin)
}

func clampPower(v int) int16 {
	if v < 0 {
		return 0
	}
	if v > maxRatePower {
		return maxRatePower
	}
	return int16(v)
}

func interpolate(target, srcLeft, srcRight int, targetLeft, targetRight int) int {
	if srcRight == srcLeft {
		return targetLeft
	}
	return ((target-srcLeft)*targetRight + (srcRight-target)*targetLeft) / (srcRight - srcLeft)
}

func lowerUpperIndex(target uint8, list []byte) (uint16, uint16, bool) {
	if len(list) == 0 {
		return 0, 0, true
	}
	if target <= list[0] {
		return 0, 0, true
	}
	if target >= list[len(list)-1] {
		i := uint16(len(list) - 1)
		return i, i, true
	}
	for i := 0; i < len(list)-1; i++ {
		if list[i] == target {
			return uint16(i), uint16(i), true
		}
		if target < list[i+1] {
			return uint16(i), uint16(i + 1), false
		}
	}
	return 0, 0, false
}

func (p *phy) openLoop() bool {
	if p.board == nil || !p.board.OpenLoopPwr {
		return false
	}
	if p.is9287() {
		return true
	}
	return p.board.EEPROMVersion&0x0fff >= 19
}

func (p *phy) eepromRev() int {
	if p.board == nil {
		return 0
	}
	return int(p.board.EEPROMVersion & 0x0fff)
}

func (p *phy) modal(is2G bool) []byte {
	if p.board == nil || len(p.board.eeprom) == 0 {
		return nil
	}
	e := p.board.eeprom
	if p.is9287() {
		if len(e) < e9287Modal+e9287ModalLen {
			return nil
		}
		return e[e9287Modal : e9287Modal+e9287ModalLen]
	}
	off := defModal5GOff
	if is2G {
		off = defModal2GOff
	}
	if len(e) < off+defModalLen {
		return nil
	}
	return e[off : off+defModalLen]
}

func (p *phy) modalU8(is2G bool, off int, fallback uint8) uint8 {
	m := p.modal(is2G)
	if len(m) <= off {
		return fallback
	}
	return m[off]
}

func (p *phy) xpdGain(is2G bool) uint8 { return p.modalU8(is2G, 38, p.modalU8(is2G, 26, 0)) }
func (p *phy) ht40PowerInc(is2G bool) uint8 {
	if p.eepromRev() < 2 {
		return 2
	}
	if p.is9287() {
		return p.modalU8(true, 36, 2)
	}
	return p.modalU8(is2G, 54, 2)
}

func (p *phy) pdGainOverlap(is2G bool) uint8 {
	if p.is9287() {
		if p.eepromRev() < 2 {
			return uint8(p.read(arPhyTPCRG5) & arPhyTpcRG5Overlap)
		}
		return p.modalU8(true, 32, 6)
	}
	if p.eepromRev() < 2 {
		return uint8(p.read(arPhyTPCRG5) & arPhyTpcRG5Overlap)
	}
	return p.modalU8(is2G, 46, 6)
}

func (p *phy) pwrTableOffset(is2G bool) int8 {
	e := p.board.eeprom
	if p.is9287() {
		if len(e) > 32 {
			return int8(e[32])
		}
		return ar9287PwrTableOffsetDB
	}
	if p.eepromRev() >= 21 && len(e) > 41 {
		return int8(e[41])
	}
	return ar5416PwrTableOffsetDB
}

func (p *phy) antennaGain(is2G bool) uint8 {
	m := p.modal(is2G)
	if p.is9287() {
		if len(m) < 14 {
			return 0
		}
		return max(m[12], m[13])
	}
	if len(m) < 19 {
		return 0
	}
	return max(m[16], max(m[17], m[18]))
}

func (p *phy) scaledPower(powerLimit int, antennaReduction uint8) uint16 {
	reduction := int(antennaReduction)
	switch chains := popcount8(p.board.TXMask); chains {
	case 0, 1:
	case 2:
		reduction += powerCorrectionTwoChain
	default:
		reduction += powerCorrectionThreeChain
	}
	if powerLimit > reduction {
		powerLimit -= reduction
	} else {
		powerLimit = 0
	}
	if powerLimit > maxRatePower {
		powerLimit = maxRatePower
	}
	return uint16(powerLimit)
}

func popcount8(v byte) int {
	n := 0
	for ; v != 0; v >>= 1 {
		n += int(v & 1)
	}
	return n
}

func pickLegacyTargetPowers(e []byte, off, entries, freq int, is2G bool) [4]uint8 {
	var out [4]uint8
	if entries <= 0 {
		return out
	}
	power := make([][5]byte, entries)
	for i := 0; i < entries; i++ {
		base := off + i*5
		if base+5 > len(e) {
			power[i][0] = ar5416BchanUnused
			continue
		}
		copy(power[i][:], e[base:base+5])
	}
	match, low := -1, -1
	if freq <= fbinToFreq(power[0][0], is2G) {
		match = 0
	} else {
		i := 0
		for ; i < entries && power[i][0] != ar5416BchanUnused; i++ {
			f := fbinToFreq(power[i][0], is2G)
			if freq == f {
				match = i
				break
			}
			if freq < f && i > 0 && freq > fbinToFreq(power[i-1][0], is2G) {
				low = i - 1
				break
			}
		}
		if match == -1 && low == -1 {
			match = i - 1
		}
	}
	if match >= 0 {
		if match < entries {
			copy(out[:], power[match][1:])
		}
		return out
	}
	if low < 0 || low+1 >= entries {
		return out
	}
	clo := fbinToFreq(power[low][0], is2G)
	chi := fbinToFreq(power[low+1][0], is2G)
	for i := 0; i < 4; i++ {
		out[i] = uint8(interpolate(freq, clo, chi, int(power[low][1+i]), int(power[low+1][1+i])))
	}
	return out
}

func pickHTTargetPowers(e []byte, off, entries, freq int, is2G bool) [8]uint8 {
	var out [8]uint8
	if entries <= 0 {
		return out
	}
	power := make([][9]byte, entries)
	for i := 0; i < entries; i++ {
		base := off + i*9
		if base+9 > len(e) {
			power[i][0] = ar5416BchanUnused
			continue
		}
		copy(power[i][:], e[base:base+9])
	}
	match, low := -1, -1
	if freq <= fbinToFreq(power[0][0], is2G) {
		match = 0
	} else {
		i := 0
		for ; i < entries && power[i][0] != ar5416BchanUnused; i++ {
			f := fbinToFreq(power[i][0], is2G)
			if freq == f {
				match = i
				break
			}
			if freq < f && i > 0 && freq > fbinToFreq(power[i-1][0], is2G) {
				low = i - 1
				break
			}
		}
		if match == -1 && low == -1 {
			match = i - 1
		}
	}
	if match >= 0 {
		if match < entries {
			copy(out[:], power[match][1:])
		}
		return out
	}
	if low < 0 || low+1 >= entries {
		return out
	}
	clo := fbinToFreq(power[low][0], is2G)
	chi := fbinToFreq(power[low+1][0], is2G)
	for i := 0; i < 8; i++ {
		out[i] = uint8(interpolate(freq, clo, chi, int(power[low][1+i]), int(power[low+1][1+i])))
	}
	return out
}

func maxEdgePower(freq int, edges []byte, is2G bool) uint16 {
	maxPower := uint16(maxRatePower)
	for i := 0; i < len(edges)/2; i++ {
		bin, ctl := edges[2*i], edges[2*i+1]
		if bin == ar5416BchanUnused {
			break
		}
		f := fbinToFreq(bin, is2G)
		if freq == f {
			return uint16(ctl & 0x3f)
		}
		if i > 0 && freq < f {
			prevBin, prevCtl := edges[2*(i-1)], edges[2*(i-1)+1]
			if fbinToFreq(prevBin, is2G) < freq && prevCtl&0xc0 != 0 {
				maxPower = uint16(prevCtl & 0x3f)
			}
			break
		}
	}
	return maxPower
}

func (p *phy) ratePower(channel, powerLimit int, cfgCtl uint16) [ar5416RateSize]int16 {
	e := p.board.eeprom
	is2G := channel <= 14
	freq := usr.ChannelFreq(channel)
	modes := []uint16{ctl11a, ctl5ght20}
	if is2G {
		modes = []uint16{ctl11b, ctl11g, ctl2ght20}
	}
	var cck, ofdm, ht20 [8]uint8
	if p.is9287() {
		cck4 := pickLegacyTargetPowers(e, e9287TargetCckOff, ar9287Num2GCckTargetPowers, freq, is2G)
		copy(cck[:], cck4[:])
		ofdm4 := pickLegacyTargetPowers(e, e9287Target2GOff, ar9287Num2G20TargetPowers, freq, is2G)
		copy(ofdm[:], ofdm4[:])
		ht := pickHTTargetPowers(e, e9287Target2GHT20, ar9287Num2G20TargetPowers, freq, is2G)
		copy(ht20[:], ht[:])
	} else if is2G {
		cck4 := pickLegacyTargetPowers(e, defTargetCckOff, ar5416Num2GCckTargetPowers, freq, is2G)
		copy(cck[:], cck4[:])
		ofdm4 := pickLegacyTargetPowers(e, defTarget2GOff, ar5416Num2G20TargetPowers, freq, is2G)
		copy(ofdm[:], ofdm4[:])
		ht := pickHTTargetPowers(e, defTarget2GHT20Off, ar5416Num2G20TargetPowers, freq, is2G)
		copy(ht20[:], ht[:])
	} else {
		ofdm4 := pickLegacyTargetPowers(e, defTarget5GOff, ar5416Num5G20TargetPowers, freq, is2G)
		copy(ofdm[:], ofdm4[:])
		ht := pickHTTargetPowers(e, defTarget5GHT20Off, ar5416Num5G20TargetPowers, freq, is2G)
		copy(ht20[:], ht[:])
	}
	scaled := p.scaledPower(powerLimit, p.antennaGain(is2G))
	ctlIdxOff, ctlDataOff, numCtls, ctlSize, edgesPerChain := defCtlIndexOff, defCtlDataOff, ar5416NumCtlsDef, defCtlSize, defCtlEdgesPerChain
	if p.is9287() {
		ctlIdxOff, ctlDataOff, numCtls, ctlSize, edgesPerChain = e9287CtlIndexOff, e9287CtlDataOff, ar9287NumCtls, e9287CtlSize, e9287CtlEdgesChain
	}
	txChains := popcount8(p.board.TXMask)
	if txChains < 1 {
		txChains = 1
	}
	for _, mode := range modes {
		twiceMaxEdge := uint16(maxRatePower)
		want := (cfgCtl &^ ctlModeM) | (mode & ctlModeM)
		for i := 0; i < numCtls; i++ {
			if ctlIdxOff+i >= len(e) {
				break
			}
			idx := e[ctlIdxOff+i]
			if idx == 0 {
				break
			}
			if want == uint16(idx) || want == uint16((idx&ctlModeM)|sdNoCtl) {
				chainIdx := min(txChains, edgesPerChain) - 1
				base := ctlDataOff + i*ctlSize + chainIdx*edgesPerChain*2
				if base+edgesPerChain*2 > len(e) {
					continue
				}
				twiceMin := maxEdgePower(freq, e[base:base+edgesPerChain*2], is2G)
				if cfgCtl&^ctlModeM == sdNoCtl {
					twiceMaxEdge = min(twiceMaxEdge, twiceMin)
				} else {
					twiceMaxEdge = twiceMin
					break
				}
			}
		}
		minCtl := min(twiceMaxEdge, scaled)
		switch mode {
		case ctl11b:
			for i := range cck {
				cck[i] = uint8(min(uint16(cck[i]), minCtl))
			}
		case ctl11a, ctl11g:
			for i := range ofdm {
				ofdm[i] = uint8(min(uint16(ofdm[i]), minCtl))
			}
		case ctl2ght20, ctl5ght20:
			for i := range ht20 {
				ht20[i] = uint8(min(uint16(ht20[i]), minCtl))
			}
		}
	}
	var rates [ar5416RateSize]int16
	for _, r := range []int{rate6mb, rate9mb, rate12mb, rate18mb, rate24mb} {
		rates[r] = clampPower(int(ofdm[0]))
	}
	rates[rate36mb] = clampPower(int(ofdm[1]))
	rates[rate48mb] = clampPower(int(ofdm[2]))
	rates[rate54mb] = clampPower(int(ofdm[3]))
	rates[rateXr] = clampPower(int(ofdm[0]))
	for i := 0; i < 8; i++ {
		rates[rateHt20_0+i] = clampPower(int(ht20[i]))
	}
	if is2G {
		rates[rate1l] = clampPower(int(cck[0]))
		rates[rate2l], rates[rate2s] = clampPower(int(cck[1])), clampPower(int(cck[1]))
		rates[rate5_5l], rates[rate5_5s] = clampPower(int(cck[2])), clampPower(int(cck[2]))
		rates[rate11l], rates[rate11s] = clampPower(int(cck[3])), clampPower(int(cck[3]))
	}
	return rates
}

func fillVPDTable(pwrMin, pwrMax uint8, pwrList, vpdList []byte, intercepts int) []byte {
	out := make([]byte, ar5416MaxPwrRangeHalfDB)
	if intercepts <= 0 || pwrMax < pwrMin {
		return out
	}
	if intercepts == 1 {
		v := byte(0)
		if len(vpdList) > 0 {
			v = vpdList[0]
		}
		for i := 0; i <= (int(pwrMax)-int(pwrMin))/2; i++ {
			out[i] = v
		}
		return out
	}
	if len(pwrList) < intercepts || len(vpdList) < intercepts {
		return out
	}
	curr := int(pwrMin)
	for i := 0; i <= (int(pwrMax)-int(pwrMin))/2; i++ {
		l, r, _ := lowerUpperIndex(uint8(curr), pwrList[:intercepts])
		idxL, idxR := int(l), int(r)
		if idxR < 1 {
			idxR = 1
		}
		if idxL == intercepts-1 {
			idxL = intercepts - 2
		}
		if idxL < 0 {
			idxL = 0
		}
		if idxR >= len(pwrList) {
			idxR = len(pwrList) - 1
		}
		var k int
		if pwrList[idxL] == pwrList[idxR] {
			k = int(vpdList[idxL])
		} else {
			k = ((curr-int(pwrList[idxL]))*int(vpdList[idxR]) + (int(pwrList[idxR])-curr)*int(vpdList[idxL])) /
				(int(pwrList[idxR]) - int(pwrList[idxL]))
		}
		out[i] = byte(k)
		curr += 2
	}
	return out
}

func adjustPDADC(pdadc []byte, diff int) {
	if diff <= 0 || diff >= len(pdadc)-1 {
		return
	}
	n := len(pdadc)
	tail := pdadc[n-diff]
	copy(pdadc, pdadc[diff:])
	for j := n - diff; j < n; j++ {
		pdadc[j] = tail
	}
}

func (p *phy) calBChans(is2G bool) ([]byte, int) {
	e := p.board.eeprom
	if p.is9287() {
		if e9287CalFreqOff+ar9287Num2GCalPiers > len(e) {
			return nil, 0
		}
		chans := e[e9287CalFreqOff : e9287CalFreqOff+ar9287Num2GCalPiers]
		n := len(chans)
		for n > 0 && chans[n-1] == ar5416BchanUnused {
			n--
		}
		return chans[:n], n
	}
	off, count := defCalFreq5GOff, ar5416Num5GCalPiers
	if is2G {
		off, count = defCalFreq2GOff, ar5416Num2GCalPiers
	}
	if off+count > len(e) {
		return nil, 0
	}
	chans := e[off : off+count]
	n := count
	for n > 0 && chans[n-1] == ar5416BchanUnused {
		n--
	}
	return chans[:n], n
}

func (p *phy) pierBase(is2G bool, chain int) int {
	if p.is9287() {
		return e9287CalPierOff
	}
	if is2G {
		return defCalPier2GOff
	}
	return defCalPier5GOff
}

func (p *phy) pierRecord(is2G bool, chain, idx int) ([]byte, bool) {
	e := p.board.eeprom
	count := ar9287Num2GCalPiers
	if !p.is9287() {
		if is2G {
			count = ar5416Num2GCalPiers
		} else {
			count = ar5416Num5GCalPiers
		}
	}
	off := p.pierBase(is2G, chain) + (chain*count+idx)*defCalPierSize
	if off < 0 || off+defCalPierSize > len(e) {
		return nil, false
	}
	return e[off : off+defCalPierSize], true
}

func (p *phy) pierRows(is2G bool, chain, idx int) (pwr, vpd []byte, ok bool) {
	row, ok := p.pierRecord(is2G, chain, idx)
	if !ok {
		return nil, nil, false
	}
	if p.is9287() {
		return row[:4], row[4:8], true
	}
	return row[:20], row[20:40], true
}

func (p *phy) gainBoundariesPDAdcs(channel, chain int, is2G bool, numXpd int, overlap uint8) ([4]uint16, []byte) {
	var boundaries [4]uint16
	pdadc := make([]byte, ar5416NumPdadcValues)
	if numXpd < 1 {
		numXpd = 1
	}
	if numXpd > ar5416PdGainsInMask {
		numXpd = ar5416PdGainsInMask
	}
	chans, numPiers := p.calBChans(is2G)
	if numPiers == 0 {
		return boundaries, pdadc
	}
	freq := usr.ChannelFreq(channel)
	bin := freqToFBin(freq, is2G)
	idxL16, idxR16, match := lowerUpperIndex(bin, chans)
	idxL, idxR := int(idxL16), int(idxR16)
	var vpdI [ar5416PdGainsInMask][]byte
	var minPwr, maxPwr [ar5416PdGainsInMask]uint8
	intercepts := ar5416PdGainIcepts
	if p.is9287() {
		intercepts = ar9287PdGainIcepts
	}
	if match {
		pwr, vpd, ok := p.pierRows(is2G, chain, idxL)
		if !ok {
			return boundaries, pdadc
		}
		for i := 0; i < numXpd; i++ {
			var rowPwr, rowVpd []byte
			if p.is9287() {
				if i >= len(pwr) || i >= len(vpd) {
					break
				}
				rowPwr, rowVpd = pwr[i:i+1], vpd[i:i+1]
			} else {
				if (i+1)*intercepts > len(pwr) || (i+1)*intercepts > len(vpd) {
					break
				}
				rowPwr = pwr[i*intercepts : (i+1)*intercepts]
				rowVpd = vpd[i*intercepts : (i+1)*intercepts]
			}
			minPwr[i], maxPwr[i] = rowPwr[0], rowPwr[len(rowPwr)-1]
			vpdI[i] = fillVPDTable(minPwr[i], maxPwr[i], rowPwr, rowVpd, len(rowPwr))
		}
	} else {
		pwrL, vpdLRow, okL := p.pierRows(is2G, chain, idxL)
		pwrR, vpdRRow, okR := p.pierRows(is2G, chain, idxR)
		if !okL || !okR {
			return boundaries, pdadc
		}
		for i := 0; i < numXpd; i++ {
			var rowPwrL, rowVpdL, rowPwrR, rowVpdR []byte
			if p.is9287() {
				if i >= len(pwrL) || i >= len(pwrR) {
					break
				}
				rowPwrL, rowVpdL = pwrL[i:i+1], vpdLRow[i:i+1]
				rowPwrR, rowVpdR = pwrR[i:i+1], vpdRRow[i:i+1]
			} else {
				if (i+1)*intercepts > len(pwrL) || (i+1)*intercepts > len(pwrR) {
					break
				}
				rowPwrL = pwrL[i*intercepts : (i+1)*intercepts]
				rowVpdL = vpdLRow[i*intercepts : (i+1)*intercepts]
				rowPwrR = pwrR[i*intercepts : (i+1)*intercepts]
				rowVpdR = vpdRRow[i*intercepts : (i+1)*intercepts]
			}
			if len(rowPwrL) == 1 {
				pl, pr := rowPwrL[0], rowPwrR[0]
				minPwr[i], maxPwr[i] = min(pl, pr), max(pl, pr)
				v := interpolate(int(bin), int(chans[idxL]), int(chans[idxR]), int(rowVpdL[0]), int(rowVpdR[0]))
				vpdI[i] = make([]byte, ar5416MaxPwrRangeHalfDB)
				for j := range vpdI[i] {
					vpdI[i][j] = byte(v)
				}
				continue
			}
			minPwr[i] = max(rowPwrL[0], rowPwrR[0])
			maxPwr[i] = min(rowPwrL[len(rowPwrL)-1], rowPwrR[len(rowPwrR)-1])
			vpdL := fillVPDTable(minPwr[i], maxPwr[i], rowPwrL, rowVpdL, intercepts)
			vpdR := fillVPDTable(minPwr[i], maxPwr[i], rowPwrR, rowVpdR, intercepts)
			vpdI[i] = make([]byte, ar5416MaxPwrRangeHalfDB)
			for j := 0; j <= (int(maxPwr[i])-int(minPwr[i]))/2; j++ {
				vpdI[i][j] = byte(interpolate(int(bin), int(chans[idxL]), int(chans[idxR]), int(vpdL[j]), int(vpdR[j])))
			}
		}
	}
	k := 0
	for i := 0; i < numXpd; i++ {
		if i == numXpd-1 {
			boundaries[i] = uint16(maxPwr[i] / 2)
		} else {
			boundaries[i] = uint16((int(maxPwr[i]) + int(minPwr[i+1])) / 4)
		}
		boundaries[i] = min(boundaries[i], maxRatePower)
		var ss int
		if i == 0 {
			ss = -int(minPwr[i] / 2)
		} else {
			ss = int(boundaries[i-1]) - int(minPwr[i]/2) - int(overlap) + 1
		}
		if len(vpdI[i]) == 0 {
			vpdI[i] = make([]byte, ar5416MaxPwrRangeHalfDB)
		}
		step := int(vpdI[i][1]) - int(vpdI[i][0])
		if step < 1 {
			step = 1
		}
		for ss < 0 && k < ar5416NumPdadcValues-1 {
			tmp := int(vpdI[i][0]) + ss*step
			if tmp < 0 {
				tmp = 0
			}
			pdadc[k] = byte(tmp)
			k++
			ss++
		}
		sizeCurr := int(maxPwr[i]-minPwr[i])/2 + 1
		if sizeCurr < 1 {
			sizeCurr = 1
		}
		if sizeCurr > len(vpdI[i]) {
			sizeCurr = len(vpdI[i])
		}
		tgtIndex := int(boundaries[i]) + int(overlap) - int(minPwr[i]/2)
		if tgtIndex < 0 {
			tgtIndex = 0
		}
		maxIndex := min(tgtIndex, sizeCurr)
		if maxIndex < 0 {
			maxIndex = 0
		}
		for ss < maxIndex && k < ar5416NumPdadcValues-1 {
			if ss < 0 || ss >= len(vpdI[i]) {
				break
			}
			pdadc[k] = vpdI[i][ss]
			k++
			ss++
		}
		if sizeCurr >= 2 {
			step = int(vpdI[i][sizeCurr-1]) - int(vpdI[i][sizeCurr-2])
		} else {
			step = 1
		}
		if step < 1 {
			step = 1
		}
		if tgtIndex >= maxIndex {
			for ss <= tgtIndex && k < ar5416NumPdadcValues-1 {
				tmp := int(vpdI[i][sizeCurr-1]) + (ss-maxIndex+1)*step
				if tmp > 255 {
					tmp = 255
				}
				pdadc[k] = byte(tmp)
				k++
				ss++
			}
		}
	}
	lastBoundary := boundaries[numXpd-1]
	for i := numXpd; i < len(boundaries); i++ {
		boundaries[i] = lastBoundary
	}
	last := byte(0)
	if k > 0 {
		last = pdadc[k-1]
	}
	for k < ar5416NumPdadcValues {
		pdadc[k] = last
		k++
	}
	if p.is9287() {
		if off := p.pwrTableOffset(is2G); off != ar9287PwrTableOffsetDB {
			diff := (int(off) - ar9287PwrTableOffsetDB) * 2
			adjustPDADC(pdadc, diff)
		}
		return boundaries, pdadc
	}
	pwrOffset := p.pwrTableOffset(is2G)
	diff := 0
	if pwrOffset != ar5416PwrTableOffsetDB {
		diff = (int(pwrOffset) - ar5416PwrTableOffsetDB) * 2
		for i := 0; i < numXpd; i++ {
			v := int(boundaries[i]) - diff
			if v < 0 {
				v = 0
			}
			boundaries[i] = uint16(v)
		}
	}
	limit := uint16(maxRatePower - int(overlap))
	for i := 0; i < numXpd; i++ {
		if boundaries[i] > limit {
			boundaries[i] = limit
		}
	}
	lastBoundary = boundaries[numXpd-1]
	for i := numXpd; i < len(boundaries); i++ {
		boundaries[i] = lastBoundary
	}
	adjustPDADC(pdadc, diff)
	return boundaries, pdadc
}

func (p *phy) olcInit() {
	if !p.openLoop() || p.board == nil {
		return
	}
	st := p.board.olcState()
	if p.is9287() {
		p.change(arPhyTxPwrCtrl9, 0, arPhyTxPwrCtrl9ResDcRm)
		p.field(ar9287AnTxpc0, ar9287AnTxpc0ModeMask, ar9287AnTxpc0TempSense)
		time.Sleep(100 * time.Microsecond)
		st.gainInit = true
		return
	}
	for i := 0; i < ar9280TxGainTableSize; i++ {
		st.originalGain[i] = int((p.read(ar9280TxGainTbl1+uint32(i*4)) & arPhyTxGainMask) >> arPhyTxGainShift)
	}
	st.pdadcDelta = 0
	st.gainInit = true
}

func (p *phy) chainOffset(chain int) uint32 {
	if !p.is9287() && (p.board.RXMask == 5 || p.board.TXMask == 5) && chain != 0 {
		if chain == 1 {
			return 0x2000
		}
		return 0x1000
	}
	return uint32(chain * 0x1000)
}

func (p *phy) applyPowerCalTable(channel int) {
	is2G := channel <= 14
	xpdGain := p.xpdGain(is2G)
	var xpdValues [ar5416PdGainsInMask]uint16
	numXpd := 0
	for i := 1; i <= ar5416PdGainsInMask; i++ {
		if (xpdGain>>uint(ar5416PdGainsInMask-i))&1 != 0 {
			if numXpd >= ar5416PdGainsInMask {
				break
			}
			xpdValues[numXpd] = uint16(ar5416PdGainsInMask - i)
			numXpd++
		}
	}
	if numXpd == 0 {
		numXpd = 1
		xpdValues[0] = 0
	}
	p.field(arPhyTPCRG1, arPhyTpcRG1NumGain, uint32((numXpd-1)&3))
	p.field(arPhyTPCRG1, arPhyTpcRG1Gain1, uint32(xpdValues[0]))
	p.field(arPhyTPCRG1, arPhyTpcRG1Gain2, uint32(xpdValues[1]))
	p.field(arPhyTPCRG1, arPhyTpcRG1Gain3, uint32(xpdValues[2]))
	overlap := p.pdGainOverlap(is2G)
	for chain := 0; chain < 2; chain++ {
		if p.board.TXMask&(1<<chain) == 0 {
			continue
		}
		if p.openLoop() {
			if p.is9287() {
				p.applyOLPC9287(channel, chain)
			} else {
				p.applyOLPCDef(channel, chain)
			}
			continue
		}
		boundaries, pdadc := p.gainBoundariesPDAdcs(channel, chain, is2G, numXpd, overlap)
		off := p.chainOffset(chain)
		reg := packed(arPhyTpcRG5Overlap, uint32(overlap))
		masks := []uint32{arPhyTpcRG5Bound1, arPhyTpcRG5Bound2, arPhyTpcRG5Bound3, arPhyTpcRG5Bound4}
		for i := range masks {
			reg |= packed(masks[i], uint32(boundaries[i]))
		}
		p.write(arPhyTPCRG5+off, reg)
		base := uint32(arPhyPDAdcBase) + off
		regs := make([]setting, 0, 32)
		for j := 0; j < 32; j++ {
			regs = append(regs, setting{base + uint32(j*4), binary.LittleEndian.Uint32(pdadc[j*4:])})
		}
		p.writes(regs...)
	}
}

func (p *phy) applyOLPCDef(channel, chain int) {
	is2G := channel <= 14
	chans, n := p.calBChans(is2G)
	if n == 0 {
		return
	}
	freq := usr.ChannelFreq(channel)
	bin := freqToFBin(freq, is2G)
	idxL16, idxR16, match := lowerUpperIndex(bin, chans)
	idxL, idxR := int(idxL16), int(idxR16)
	pwrL, okL := p.pierRecord(is2G, chain, idxL)
	pwrR, okR := p.pierRecord(is2G, chain, idxR)
	if !okL || !okR {
		return
	}
	txPower := int(pwrL[0])
	pcdac := int(pwrL[20])
	if !match {
		txPower = (int(pwrL[0]) + int(pwrR[0])) / 2
		pcdac = int(pwrR[20])
	}
	st := p.board.olcState()
	if !st.gainInit {
		p.olcInit()
	}
	index := 0
	for index < ar9280TxGainTableSize-1 && pcdac > st.originalGain[index] {
		index++
	}
	p.change(arPhyTxPwrCtrl6_0, arPhyTxPwrCtrl6ErrMode, 3<<24)
	p.change(arPhyTxPwrCtrl6_1, arPhyTxPwrCtrl6ErrMode, 3<<24)
	p.field(arPhyTxPwrCtrl7, arPhyTxPwrCtrl7InitGain, uint32(index))
	pdadc := make([]byte, ar5416NumPdadcValues)
	offset := txPower / 2
	for i := range pdadc {
		if i < offset {
			pdadc[i] = 0
		} else {
			pdadc[i] = 0xff
		}
	}
	if off := p.pwrTableOffset(is2G); off != ar5416PwrTableOffsetDB {
		adjustPDADC(pdadc, (int(off)-ar5416PwrTableOffsetDB)*2)
	}
	off := p.chainOffset(chain)
	p.write(arPhyTPCRG5+off,
		packed(arPhyTpcRG5Overlap, 6)|packed(arPhyTpcRG5Bound1, 0x38)|
			packed(arPhyTpcRG5Bound2, 0x38)|packed(arPhyTpcRG5Bound3, 0x38)|
			packed(arPhyTpcRG5Bound4, 0x38))
	base := uint32(arPhyPDAdcBase) + off
	for j := 0; j < 32; j++ {
		p.write(base+uint32(j*4), binary.LittleEndian.Uint32(pdadc[j*4:]))
	}
	if is2G && len(p.board.eeprom) > defCalPier2GOff+10 {
		st.initPDADC = int(p.board.eeprom[defCalPier2GOff+10])
	}
}

func (p *phy) applyOLPC9287(channel, chain int) {
	chans, n := p.calBChans(true)
	if n == 0 {
		return
	}
	freq := usr.ChannelFreq(channel)
	bin := freqToFBin(freq, true)
	idxL16, idxR16, match := lowerUpperIndex(bin, chans)
	idxL, idxR := int(idxL16), int(idxR16)
	rowL, okL := p.pierRecord(true, chain, idxL)
	rowR, okR := p.pierRecord(true, chain, idxR)
	if !okL || !okR {
		return
	}
	txPower := int(int8(rowL[0]))
	if !match {
		txPower = (int(int8(rowL[0])) + int(int8(rowR[0]))) / 2
	}
	st := p.board.olcState()
	if !st.gainInit {
		p.olcInit()
	}
	p.change(arPhyTxPwrCtrl6_0, arPhyTxPwrCtrl6ErrMode, 3<<24)
	p.change(arPhyTxPwrCtrl6_1, arPhyTxPwrCtrl6ErrMode, 3<<24)
	off := p.chainOffset(chain)
	p.change(arPhyCh0TxPwrCtrl11+off, 0x00ff0000, uint32(txPower&0xff)<<16)
	if len(p.board.eeprom) > e9287CalPierOff+10 {
		st.initPDADC = int(p.board.eeprom[e9287CalPierOff+10])
	}
}

func (p *phy) applyTxPower(channel int, state *olcState) {
	if p.board == nil || len(p.board.eeprom) == 0 {
		return
	}
	if state == nil {
		state = p.board.olcState()
	}
	p.olc = state
	if p.openLoop() && !state.gainInit {
		p.olcInit()
	}
	p.applyPowerCalTable(channel)
	if p.err != nil {
		return
	}
	is2G := channel <= 14
	cfgCtl := uint16(noCtl)
	rates := p.ratePower(channel, defaultPowerLimit, cfgCtl)
	pwrOffset := int(p.pwrTableOffset(is2G)) * 2
	if p.is9287() {
		pwrOffset = ar9287PwrTableOffsetDB * 2
	}
	for i := range rates {
		rates[i] -= int16(pwrOffset)
	}
	r1 := powSm(rates[rate18mb], 24) | powSm(rates[rate12mb], 16) | powSm(rates[rate9mb], 8) | powSm(rates[rate6mb], 0)
	r2 := powSm(rates[rate54mb], 24) | powSm(rates[rate48mb], 16) | powSm(rates[rate36mb], 8) | powSm(rates[rate24mb], 0)
	r5 := powSm(rates[rateHt20_3], 24) | powSm(rates[rateHt20_2], 16) | powSm(rates[rateHt20_1], 8) | powSm(rates[rateHt20_0], 0)
	r6 := powSm(rates[rateHt20_7], 24) | powSm(rates[rateHt20_6], 16) | powSm(rates[rateHt20_5], 8) | powSm(rates[rateHt20_4], 0)
	regs := []setting{{0x9934, r1}, {0x9938, r2}, {0xa38c, r5}, {0xa390, r6}}
	if is2G {
		delta := int16(0)
		if p.openLoop() && !p.is9287() {
			delta = 2
		}
		r3 := powSm(rates[rate2s]-delta, 24) | powSm(rates[rate2l]-delta, 16) | powSm(rates[rateXr], 8) | powSm(rates[rate1l]-delta, 0)
		r4 := powSm(rates[rate11s]-delta, 24) | powSm(rates[rate11l]-delta, 16) | powSm(rates[rate5_5s]-delta, 8) | powSm(rates[rate5_5l]-delta, 0)
		regs = append(regs, setting{0xa234, r3}, setting{0xa238, r4})
	}
	if p.is9287() {
		regs = append(regs, setting{0x993c, maxRatePower})
	} else {
		dec2 := uint32(p.modalU8(is2G, 50, 0))
		dec3 := uint32(p.modalU8(is2G, 51, 0))
		regs = append(regs,
			setting{0xa3c8, powSm(int16(dec3), 6) | powSm(int16(dec2), 0)},
			setting{0x993c, maxRatePower})
	}
	p.writes(regs...)
}

func (p *phy) olcTemperatureCompensation() {
	if p.err != nil || p.board == nil || !p.openLoop() {
		return
	}
	st := p.board.olcState()
	if st.initPDADC == 0 {
		return
	}
	rd := p.read(arPhyTxPwrCtrl4)
	curr := int((rd & arPhyTxPwrCtrl4PdAvg) >> 1)
	if curr == 0 {
		return
	}
	if p.is9287() {
		slope := 0
		if p.eepromRev() >= 2 && len(p.board.eeprom) > 33 {
			slope = int(int8(p.board.eeprom[33]))
		}
		delta := 0
		if slope != 0 {
			delta = (curr - st.initPDADC) * 4 / slope
		}
		p.field(arPhyCh0TxPwrCtrl11, arPhyTxPwrCtrl11Temp, uint32(delta))
		p.field(arPhyCh1TxPwrCtrl11, arPhyTxPwrCtrl11Temp, uint32(delta))
		return
	}
	hpwr := false
	if p.eepromRev() >= 20 && len(p.board.eeprom) > 35 {
		hpwr = p.board.eeprom[35] != 0
	}
	var delta int
	if hpwr {
		delta = (curr - st.initPDADC + 4) / 8
	} else {
		delta = (curr - st.initPDADC + 5) / 10
	}
	if delta != st.pdadcDelta {
		st.pdadcDelta = delta
		for i := 1; i < ar9280TxGainTableSize; i++ {
			val := st.originalGain[i] - delta
			if val < 0 {
				val = 0
			}
			p.field(ar9280TxGainTbl1+uint32(i*4), arPhyTxGainMask, uint32(val))
		}
	}
}
