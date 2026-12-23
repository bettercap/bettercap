// SPDX-License-Identifier: ISC
// AR9280/AR9287 PHY initialization ported from Linux ath9k
// (ar5008_phy.c, ar9002_phy.c and ar9002_initvals.h).
package ar7010

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	arRTCRcMacWarm = 1

	arPhyTest          = 0x9800
	arPhyTurbo         = 0x9804
	arPhyTiming3       = 0x9814
	arPhyRFCTL2        = 0x9824
	arPhyRFCTL3        = 0x9828
	arPhyADCCtl        = 0x982c
	arPhyADCSerialCtl  = 0x9830
	arPhyRFCTL4        = 0x9834
	arPhySettling      = 0x9844
	arPhyRXGain        = 0x9848
	arPhyDesiredSz     = 0x9850
	arPhyAGCControl    = 0x9860
	arPhyCCA           = 0x9864
	arPhySynthControl  = 0x9874
	arPhyRXDelay       = 0x9914
	arPhyTimingCtrl4   = 0x9920
	arPhySpurReg       = 0x994c
	arPhySwitchChain0  = 0x9960
	arPhySwitchCom     = 0x9964
	arPhyRFBusReq      = 0x997c
	arPhyTiming7       = 0x9980
	arPhyTiming8       = 0x9984
	arPhyTiming9       = 0x9998
	arPhyTiming10      = 0x999c
	arPhyTiming11      = 0x99a0
	arPhyRXChainmask   = 0x99a4
	arPhyExtCCA0       = 0x99b8
	arPhyExtCCA        = 0x99bc
	arPhySFCorrExt     = 0x99c0
	arPhyHalfGI        = 0x99d0
	arPhyCalMode       = 0x99f0
	arPhyMode          = 0xa200
	arPhyCCKDetect     = 0xa208
	arPhyGain2GHz      = 0xa20c
	arPhyForceClkenCCK = 0xa22c
	arPhyTPCRG1        = 0xa258
	arPhyTPCRG5        = 0xa26c
	arPhyCalChainmask  = 0xa39c
	arPhyXpaCfg        = 0xa3d8
	arPhyBinMask1      = 0x9900
	arPhyBinMask2      = 0x9904
	arPhyBinMask3      = 0x9908
	arPhyMaskCtl       = 0x990c
	arPhyBinMask2_1    = 0x9988
	arPhyBinMask2_2    = 0x998c
	arPhyBinMask2_3    = 0x9990
	arPhyBinMask2_4    = 0x9994
	arPhyPilotMask0    = 0xa3b0
	arPhyPilotMask1    = 0xa3b4
	arPhyChannelMask0  = 0x99d4
	arPhyChannelMask1  = 0x99d8
	arPhyMask2M00_15   = 0xa3ac
	arPhyMask2M16_30   = 0xa3a8
	arPhyMask2M31_45   = 0xa3a4
	arPhyMask2M46_61   = 0xa3a0
	arPhyMask2P15_01   = 0xa3b8
	arPhyMask2P30_16   = 0xa3bc
	arPhyMask2P45_31   = 0xa3c0
	arPhyMask2P61_45   = 0xa3c4
	arPhyCalMeas0      = 0x9c10
	arPhyRFBusGrant    = 0x9c20
	arPhyCh1CCA        = 0xa864
	arPhyCh2CCA        = 0xb864
	arPhyCh1ExtCCA     = 0xa9bc
	arPhyCh2ExtCCA     = 0xb9bc
	arSelfGenMask      = 0x832c
	arPcuMiscMode2     = 0x8344

	arAnSynth9       = 0x7868
	arAnRF2G1Ch0     = 0x7810
	arAnRF2G1Ch1     = 0x7834
	arAnRF5G1Ch0     = 0x7818
	arAnRF5G1Ch1     = 0x783c
	arAnTop2         = 0x7894
	ar9287AnRF2G3Ch0 = 0x7808
	ar9287AnRF2G3Ch1 = 0x785c
	ar9287AnTop2     = 0x78b4

	arPhyActiveEn  = 1
	arPhyActiveDis = 0

	arPhyAGCControlCal      = 0x00000001
	arPhyAGCControlNF       = 0x00000002
	arPhyAGCControlEnableNF = 0x00008000
	arPhyAGCControlFltrCal  = 0x00010000
	arPhyAGCControlNoUpdate = 0x00020000
	arPhyADCOffPWDADC       = 0x00008000

	arPhyTimingCtrl4IQCalLog  = 0x0000f000
	arPhyTimingCtrl4DoCal     = 0x00010000
	arPhyTimingCtrl4IQCorrEn  = 0x00000800
	arPhyTimingCtrl4IQCorrQ   = 0x0000001f
	arPhyTimingCtrl4IQCorrI   = 0x000007e0
	arPhyTimingCtrl4SpurRSSI  = 0x80000000
	arPhyTimingCtrl4SpurFilt  = 0x40000000
	arPhyTimingCtrl4ChanMask  = 0x20000000
	arPhyTimingCtrl4PilotMask = 0x10000000

	arPhySpurMaskRateCntl  = 0xff << 18
	arPhySpurEnableMaskPpm = 0x00020000
	arPhySpurMaskRateSel   = 0xff << 9
	arPhySpurEnableVitRssi = 0x00000100
	arPhySpurRSSIThresh    = 0x7f
	arPhyTiming11SpurAGC   = 0x40000000
	arPhyTiming11SpurSD    = 0x00003c00
	arPhyTiming11Delta     = 0x000fffff
	arPhyForceClkenMRC     = 0x00000040

	arPhyTurboHT         = 0x00000040 | 0x00000080 | 0x00000100 | 0x00000200
	arPhyTurboDacFifo    = 0x00000800
	arPhyModeDynamic     = 0x00000004
	arPhyCCKJapan        = 0x00000010
	arPhyCCKScalCCK      = 0x0000000c
	arPhySettlingSwitch  = 0x00003f80
	arPhyDesiredSzADC    = 0x000000ff
	arPhyCCAThresh62     = 0x000ff000
	arPhyExtCCA0Thresh62 = 0x000000ff
	arPhyRFCTL2DataStart = 0x000000ff
	arPhyRFCTL2PaOn      = 0x0000ff00
	arPhyRFCTL3A2RxOn    = 0x00ff0000
	arPhyRFCTL4XpaOff    = 0x00ff0000
	arPhyRFCTL4FrameOn   = 0x000000ff
	arPhyGainXatt1Margin = 0x0001f000
	arPhyGainXatt1DB     = 0x0000003f
	arPhyGainXatt2Margin = 0x003e0000
	arPhyGainXatt2DB     = 0x00000fc0
	ar9280RxGainAtten    = 0x00003f80
	ar9280RxGainMargin   = 0x001fc000
	arAnTop2XpaBias      = 0xc0000000
	arAnTop2LocalBias    = 0x00200000
	arAnSynth9RefDivA    = 0xf8000000
	arAnTop2XpaShift     = 30
	arAnSynth9RefShift   = 27
	ar9287RF2G3DB1       = 0xe0000000
	ar9287RF2G3DB2       = 0x1c000000
	ar9287RF2G3OBCCK     = 0x03800000
	ar9287RF2G3OBPSK     = 0x00700000
	ar9287RF2G3OBQAM     = 0x000e0000
	ar9287RF2G3OBPal     = 0x0001c000
	ar9287RF2G3ShiftDB1  = 29
	ar9287RF2G3ShiftDB2  = 26
	ar9287RF2G3ShiftCCK  = 23
	ar9287RF2G3ShiftPSK  = 20
	ar9287RF2G3ShiftQAM  = 17
	ar9287RF2G3ShiftPal  = 14
	arLnaLocalBias       = 1 << 5
	arLnaForceXpa        = 1 << 6
	arPhyForceXpaCfg     = 1
	arNoSpur             = 0x8000
	spurRSSIThresh       = 40
	perMaxLogCount       = 10
	baseFreq2GHz         = 2300
	baseFreq5GHz         = 4900
)

type phy struct {
	c     *control
	ctx   context.Context
	board *Board
	olc   *olcState
	err   error
}

func packed(mask, value uint32) uint32 { return (value << bits.TrailingZeros32(mask)) & mask }

func (p *phy) write(reg, val uint32) {
	if p.err == nil {
		p.err = p.c.set(p.ctx, setting{reg, val})
	}
}

func (p *phy) writes(regs ...setting) {
	if p.err == nil {
		p.err = p.c.set(p.ctx, regs...)
	}
}

func (p *phy) read(reg uint32) uint32 {
	if p.err != nil {
		return 0
	}
	var v uint32
	v, p.err = p.c.reg(p.ctx, reg)
	return v
}

func (p *phy) change(reg, clear, set uint32) {
	if p.err == nil {
		p.err = p.c.rmw(p.ctx, reg, clear, set)
	}
}

func (p *phy) field(reg, mask, val uint32) { p.change(reg, mask, packed(mask, val)) }

func (p *phy) wait(reg, mask, val uint32) {
	if p.err == nil {
		_, p.err = p.c.waitReg(p.ctx, reg, mask, val)
	}
}

func supportedChannel(family string, channel int) bool {
	if channel >= 1 && channel <= 14 {
		return true
	}
	if family != "AR7010+AR9280" {
		return false
	}
	for _, c := range []int{36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 149, 153, 157, 161, 165} {
		if channel == c {
			return true
		}
	}
	return false
}

func (p *phy) is9287() bool { return p.board.family == "AR7010+AR9287" }

func (p *phy) initPLL(is5G bool) {
	refDiv, pllDiv := uint32(5), uint32(0x2c)
	if is5G {
		if p.is9287() {
			pllDiv = 0x28
		} else {
			refDiv, pllDiv = 10, 0x50
		}
	}
	p.write(arRCPLLControl, packed(0x3c00, refDiv)|packed(0x3ff, pllDiv))
	time.Sleep(100 * time.Microsecond)
	p.write(arRTCSleepClk, 2)
}

func (p *phy) applyModeTable(table []modeRow, column int) {
	if p.err != nil || len(table) == 0 {
		return
	}
	regs := make([]setting, 0, len(table))
	for _, row := range table {
		regs = append(regs, setting{row[0], row[column]})
	}
	p.writes(regs...)
}

func (p *phy) applySettings(table []setting) {
	if p.err != nil || len(table) == 0 {
		return
	}
	p.writes(table...)
}

func (p *phy) processIni(channel int) {
	is2G := channel <= 14
	p.write(arPhyTest, 7)
	p.write(arPhyADCSerialCtl, 1)
	p.write(arPhyADCSerialCtl, 0)
	if p.is9287() {
		p.applyModeTable(ar9287Mode, 4)
		p.applyModeTable(ar9287RxGain, 4)
		p.applyModeTable(ar9287TxGain, 4)
		p.applySettings(ar9287Common)
	} else {
		col := 1
		if is2G {
			col = 4
		}
		if is2G {
			p.applyModeTable(ar9280Mode2G, col)
		} else {
			p.applyModeTable(ar9280Mode5G, col)
		}
		switch p.board.RxGainType {
		case 0:
			if is2G {
				p.applyModeTable(ar9280RxGain23DB2G, col)
			} else {
				p.applyModeTable(ar9280RxGain23DB5G, col)
			}
		case 1:
			if is2G {
				p.applyModeTable(ar9280RxGain13DB2G, col)
			} else {
				p.applyModeTable(ar9280RxGain13DB5G, col)
			}
		default:
			if is2G {
				p.applyModeTable(ar9280RxGainOrig2G, col)
			} else {
				p.applyModeTable(ar9280RxGainOrig5G, col)
			}
		}
		if p.board.TxGainType == 1 {
			if is2G {
				p.applyModeTable(ar9280TxGainHigh2G, col)
			} else {
				p.applyModeTable(ar9280TxGainHigh5G, col)
			}
		} else {
			if is2G {
				p.applyModeTable(ar9280TxGainOrig2G, col)
			} else {
				p.applyModeTable(ar9280TxGainOrig5G, col)
			}
		}
		p.applySettings(ar9280Common)
	}
	p.change(arDiagSW, 0, arDiagRxDis|arDiagRxAbort)
	clearMask := uint32(0x40 | 0x00100000)
	if p.is9287() {
		clearMask |= 0x02000000
	}
	p.change(arPcuMiscMode2, clearMask, 0x80)
}

func (p *phy) channelRegs() {
	turbo := uint32(arPhyTurboHT) | (p.read(arPhyTurbo) & arPhyTurboDacFifo)
	p.writes(setting{arPhyTurbo, turbo},
		setting{0x0064, 25 << 16},  // AR_GTXTO
		setting{0x006c, 0xf << 16}) // AR_CST
}

func (p *phy) initChainMasks() {
	rx := uint32(p.board.RXMask)
	tx := uint32(p.board.TXMask)
	if rx == 0 {
		rx = 1
	}
	if tx == 0 {
		tx = 1
	}
	p.writes(setting{arPhyRXChainmask, rx}, setting{arPhyCalChainmask, rx}, setting{arSelfGenMask, tx})
}

func (p *phy) setRFMode(channel int) {
	mode := uint32(0)
	if channel <= 14 {
		mode = arPhyModeDynamic
	}
	p.write(arPhyMode, mode)
}

func (p *phy) boardValues(channel int) {
	if len(p.board.eeprom) == 0 {
		return
	}
	is2G := channel <= 14
	if p.is9287() {
		m := p.board.eeprom[e9287Modal:]
		if len(m) < e9287ModalLen {
			return
		}
		p.write(arPhySwitchCom, binary.LittleEndian.Uint32(m[8:])&0xffff)
		for chain := 0; chain < 2; chain++ {
			off := uint32(chain * 0x1000)
			p.write(arPhySwitchChain0+off, binary.LittleEndian.Uint32(m[4*chain:]))
			iCoeff, qCoeff := m[28+chain], m[30+chain]
			p.field(arPhyTimingCtrl4+off, arPhyTimingCtrl4IQCorrI, uint32(iCoeff))
			p.field(arPhyTimingCtrl4+off, arPhyTimingCtrl4IQCorrQ, uint32(qCoeff))
			p.field(arPhyGain2GHz+off, arPhyGainXatt1Margin, uint32(m[39+chain]))
			p.field(arPhyGain2GHz+off, arPhyGainXatt1DB, uint32(m[37+chain]))
			p.field(arPhyRXGain+off, ar9280RxGainAtten, uint32(m[15+chain]))
			p.field(arPhyRXGain+off, ar9280RxGainMargin, uint32(m[17+chain]))
		}
		p.field(arPhySettling, arPhySettlingSwitch, uint32(m[14]))
		p.field(arPhyDesiredSz, arPhyDesiredSzADC, uint32(m[19]))
		p.write(arPhyRFCTL4,
			packed(0xff000000, uint32(m[20]))|packed(arPhyRFCTL4XpaOff, uint32(m[20]))|
				packed(0x0000ff00, uint32(m[22]))|packed(arPhyRFCTL4FrameOn, uint32(m[22])))
		p.field(arPhyRFCTL3, arPhyRFCTL3A2RxOn, uint32(m[21]))
		p.field(arPhyCCA, arPhyCCAThresh62, uint32(m[23]))
		p.field(arPhyExtCCA0, arPhyExtCCA0Thresh62, uint32(m[23]))
		p.field(arPhyRFCTL2, arPhyRFCTL2DataStart, uint32(m[34]))
		p.field(arPhyRFCTL2, arPhyRFCTL2PaOn, uint32(m[35]))
		val := p.read(ar9287AnRF2G3Ch0) &^ (ar9287RF2G3DB1 | ar9287RF2G3DB2 | ar9287RF2G3OBCCK | ar9287RF2G3OBPSK | ar9287RF2G3OBQAM | ar9287RF2G3OBPal)
		val |= packed(ar9287RF2G3DB1, uint32(m[43])) | packed(ar9287RF2G3DB2, uint32(m[44])) |
			packed(ar9287RF2G3OBCCK, uint32(m[45])) | packed(ar9287RF2G3OBPSK, uint32(m[46])) |
			packed(ar9287RF2G3OBQAM, uint32(m[47])) | packed(ar9287RF2G3OBPal, uint32(m[48]))
		p.write(ar9287AnRF2G3Ch0, val)
		val = p.read(ar9287AnRF2G3Ch1) &^ (ar9287RF2G3DB1 | ar9287RF2G3DB2 | ar9287RF2G3OBCCK | ar9287RF2G3OBPSK | ar9287RF2G3OBQAM | ar9287RF2G3OBPal)
		val |= packed(ar9287RF2G3DB1, uint32(m[43])) | packed(ar9287RF2G3DB2, uint32(m[44])) |
			packed(ar9287RF2G3OBCCK, uint32(m[45])) | packed(ar9287RF2G3OBPSK, uint32(m[46])) |
			packed(ar9287RF2G3OBQAM, uint32(m[47])) | packed(ar9287RF2G3OBPal, uint32(m[48]))
		p.write(ar9287AnRF2G3Ch1, val)
		p.field(ar9287AnTop2, arAnTop2XpaBias, uint32(m[33]))
		return
	}
	modal := defModal5G
	if is2G {
		modal = defModal2G
	}
	if modal+defModalLen > len(p.board.eeprom) {
		return
	}
	m := p.board.eeprom[modal:]
	p.write(arPhySwitchCom, binary.LittleEndian.Uint32(m[12:])&0xffff)
	for chain := 0; chain < 2; chain++ {
		off := uint32(chain * 0x1000)
		p.write(arPhySwitchChain0+off, binary.LittleEndian.Uint32(m[4*chain:]))
		p.field(arPhyTimingCtrl4+off, arPhyTimingCtrl4IQCorrI, uint32(m[40+chain]))
		p.field(arPhyTimingCtrl4+off, arPhyTimingCtrl4IQCorrQ, uint32(m[43+chain]))
		p.field(arPhyGain2GHz+off, arPhyGainXatt1Margin, uint32(m[58+chain]))
		p.field(arPhyGain2GHz+off, arPhyGainXatt1DB, uint32(m[55+chain]))
		p.field(arPhyGain2GHz+off, arPhyGainXatt2Margin, uint32(m[65+chain]))
		p.field(arPhyGain2GHz+off, arPhyGainXatt2DB, uint32(m[62+chain]))
		p.field(arPhyRXGain+off, ar9280RxGainAtten, uint32(m[20+chain]))
		p.field(arPhyRXGain+off, ar9280RxGainMargin, uint32(m[23+chain]))
	}
	if is2G {
		p.field(arAnRF2G1Ch0, 0x03800000, uint32(m[47]))
		p.field(arAnRF2G1Ch0, 0x1c000000, uint32(m[48]))
		p.field(arAnRF2G1Ch1, 0x03800000, uint32(m[68]))
		p.field(arAnRF2G1Ch1, 0x1c000000, uint32(m[69]))
	} else {
		p.field(arAnRF5G1Ch0, 0x00070000, uint32(m[47]))
		p.field(arAnRF5G1Ch0, 0x00380000, uint32(m[48]))
		p.field(arAnRF5G1Ch1, 0x00070000, uint32(m[68]))
		p.field(arAnRF5G1Ch1, 0x00380000, uint32(m[69]))
	}
	p.field(arAnTop2, arAnTop2XpaBias, uint32(m[49]))
	p.field(arAnTop2, arAnTop2LocalBias, boolBit(m[70]&arLnaLocalBias != 0))
	p.field(arPhyXpaCfg, arPhyForceXpaCfg, boolBit(m[70]&arLnaForceXpa != 0))
	p.field(arPhySettling, arPhySettlingSwitch, uint32(m[19]))
	p.field(arPhyDesiredSz, arPhyDesiredSzADC, uint32(m[26]))
	p.write(arPhyRFCTL4,
		packed(0xff000000, uint32(m[31]))|packed(arPhyRFCTL4XpaOff, uint32(m[31]))|
			packed(0x0000ff00, uint32(m[33]))|packed(arPhyRFCTL4FrameOn, uint32(m[33])))
	p.field(arPhyRFCTL3, arPhyRFCTL3A2RxOn, uint32(m[32]))
	p.field(arPhyCCA, arPhyCCAThresh62, uint32(m[34]))
	p.field(arPhyExtCCA0, arPhyExtCCA0Thresh62, uint32(m[34]))
	p.field(arPhyRFCTL2, arPhyRFCTL2DataStart, uint32(m[52]))
	p.field(arPhyRFCTL2, arPhyRFCTL2PaOn, uint32(m[53]))
	if (p.board.EEPROMVersion & 0x0fff) >= 19 {
		p.field(arPhyCCKTx, arPhyCCKScalCCK, uint32(m[71]&3))
	}
}

func boolBit(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

func (p *phy) deltaSlope(freq int) {
	coef := uint32(0x64000000 / freq)
	man, exp := slope(coef)
	p.field(arPhyTiming3, 0xfffe0000, man)
	p.field(arPhyTiming3, 0x0001e000, exp)
	man, exp = slope(9 * coef / 10)
	p.field(arPhyHalfGI, 0x0007fff0, man)
	p.field(arPhyHalfGI, 0x0000000f, exp)
}

func slope(coef uint32) (uint32, uint32) {
	shift := bits.Len32(coef) - 15
	mantissa := (coef + (1 << (shift - 1))) >> shift
	return mantissa, uint32(24 - shift - 16)
}

func (p *phy) tuneSynth(channel int) error {
	freq := usr.ChannelFreq(channel)
	if freq == 0 {
		return fmt.Errorf("AR7010: invalid channel %d", channel)
	}
	control := p.read(arPhySynthControl) & 0xc0000000
	var bMode, fracMode, aModeRefSel, channelSel uint32
	if freq < 4800 {
		bMode, fracMode = 1, 1
		channelSel = uint32(freq * 0x10000 / 15)
		if p.is9287() {
			if freq == 2484 {
				p.applySettings(ar9287CCKFirJapan)
			} else {
				p.applySettings(ar9287CCKFirNormal)
			}
		} else {
			japan := uint32(0)
			if freq == 2484 {
				japan = arPhyCCKJapan
			}
			p.change(arPhyCCKTx, arPhyCCKJapan, japan)
		}
	} else {
		refDivA := uint32(24)
		switch p.board.FracN5G {
		case 0:
			if freq%20 == 0 {
				aModeRefSel = 3
			} else if freq%10 == 0 {
				aModeRefSel = 2
			}
			if aModeRefSel == 0 {
				fracMode, refDivA = 1, 1
				channelSel = uint32(freq * 0x8000 / 15)
				p.change(arAnSynth9, arAnSynth9RefDivA, refDivA<<arAnSynth9RefShift)
			}
		default:
			fracMode, refDivA = 1, 1
			channelSel = uint32(freq * 0x8000 / 15)
			p.change(arAnSynth9, arAnSynth9RefDivA, refDivA<<arAnSynth9RefShift)
		}
		if fracMode == 0 {
			ndiv := (uint32(freq) * (refDivA >> aModeRefSel)) / 60
			channelSel = ((ndiv & 0x1ff) << 17) | ((ndiv & 0xfffffe00) * 2)
		}
	}
	if p.err != nil {
		return p.err
	}
	val := control | bMode<<29 | fracMode<<28 | aModeRefSel<<26 | (channelSel & 0x03ffffff)
	if err := p.c.set(p.ctx, setting{arPhySynthControl, val}); err != nil {
		return err
	}
	got, err := p.c.reg(p.ctx, arPhySynthControl)
	if err != nil {
		return err
	}
	if got&0x3fffffff != val&0x3fffffff {
		return fmt.Errorf("AR7010: synthesizer readback %#x for channel %d", got, channel)
	}
	return nil
}

func (p *phy) initBB() {
	delay := p.read(arPhyRXDelay) & 0x3fff
	p.write(arPhyActive, arPhyActiveEn)
	if p.err != nil {
		return
	}
	us := 100 + int(delay)/10
	if us < 100 {
		us = 100
	}
	time.Sleep(time.Duration(us) * time.Microsecond)
}

func (p *phy) initializePHY(channel int) error {
	if !supportedChannel(p.board.family, channel) {
		return fmt.Errorf("AR7010: unsupported channel %d", channel)
	}
	is5G := channel > 14
	p.write(arPhyActive, arPhyActiveDis)
	if p.err != nil {
		return p.err
	}
	if err := p.c.macReset(p.ctx, arRTCRcMacWarm); err != nil {
		return err
	}
	p.initPLL(is5G)
	p.processIni(channel)
	p.channelRegs()
	p.initChainMasks()
	p.setRFMode(channel)
	p.boardValues(channel)
	if p.err != nil {
		return p.err
	}
	p.olcInit()
	p.applyTxPower(channel, p.board.olcState())
	if p.err != nil {
		return p.err
	}
	freq := usr.ChannelFreq(channel)
	p.deltaSlope(freq)
	p.mitigateSpur(channel)
	if p.err != nil {
		return p.err
	}
	if err := p.tuneSynth(channel); err != nil {
		return err
	}
	p.initBB()
	if p.err != nil {
		return p.err
	}
	return p.calibrate(channel)
}

func (p *phy) retune(channel int) error {
	if !supportedChannel(p.board.family, channel) {
		return fmt.Errorf("AR7010: unsupported channel %d", channel)
	}
	p.write(arPhyRFBusReq, 1)
	p.wait(arPhyRFBusGrant, 1, 1)
	p.write(arPhyActive, arPhyActiveDis)
	if p.err != nil {
		return p.err
	}
	p.channelRegs()
	p.setRFMode(channel)
	p.boardValues(channel)
	if p.err != nil {
		return p.err
	}
	p.applyTxPower(channel, p.board.olcState())
	if p.err != nil {
		return p.err
	}
	freq := usr.ChannelFreq(channel)
	p.deltaSlope(freq)
	p.mitigateSpur(channel)
	if p.err != nil {
		return p.err
	}
	if err := p.tuneSynth(channel); err != nil {
		return err
	}
	p.initBB()
	p.write(arPhyRFBusReq, 0)
	if p.err != nil {
		return p.err
	}
	return p.calibrate(channel)
}
