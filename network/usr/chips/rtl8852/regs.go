// SPDX-License-Identifier: BSD-3-Clause
// RTL8852 USB register access follows Linux rtw89/usb.c and the AX register map
// in rtw89/reg.h.
package rtl8852

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	rtw89VendorReq = 0x05

	// System / power / controller registers.
	rAxSysIsoCtrl         = 0x0000
	bAxIsoEb2core         = 1 << 8
	bAxPwcEv2efB14        = 1 << 14
	bAxPwcEv2efB15        = 1 << 15
	rAxSysFuncEn          = 0x0002
	bAxFenBbrstb          = 1 << 0
	bAxFenBbGlbRstn       = 1 << 1
	rAxSysPwCtrl          = 0x0004
	bAxApfnOnmac          = 1 << 8
	bAxApfmOffmac         = 1 << 9
	bAxApfmSwlps          = 1 << 10
	bAxAfsmWlsusEn        = 1 << 11
	bAxAfsmPcieSusEn      = 1 << 12
	bAxApdmHpdn           = 1 << 15
	bAxEnWlon             = 1 << 16
	bAxRdySyspwr          = 1 << 17
	bAxDisWlbtPdnSusEn    = 1 << 18
	bAxSopEdswr           = 1 << 28
	rAxSysClkCtrl         = 0x0008
	bAxCpuClkEn           = 1 << 14
	rAxSysSwrCtrl1        = 0x0010
	bAxSymCtrlSpsPwmfreq  = 1 << 10
	rAxSysAdiePadPwrCtrl  = 0x0018
	bAxSymPadpdnWlRfc1p3  = 1 << 5
	bAxSymPadpdnWlPta1p3  = 1 << 6
	rAxAfeLdoCtrl         = 0x0020
	bAxAonOffPcEn         = 1 << 23
	rAxEfuseCtrl          = 0x0030
	rAxEfuseCtrl1         = 0x0038
	rAxEfuseCtrl1V1       = 0x0038
	bAxEfRdy              = 1 << 29
	bAxEfAddrMask         = 0x07ff0000
	bAxEfBurst            = 1 << 19
	rAxSpsAnaOnCtrl2      = 0x0228
	rAxSpsDigOnCtrl0      = 0x0200
	bAxVrefpfmLMask       = 0x03c00000
	bAxVolL1Mask          = 0x0000000f
	rAxSpsDigOffCtrl0     = 0x0400
	bAxC1L1Mask           = 0x00000003
	bAxC3L1Mask           = 0x00000030
	rAxHciLdoCtrl         = 0x007a
	bAxRAxVadjMask        = 0x0000000f
	rAxPlatformEnable     = 0x0088
	bAxPlatformEn         = 1 << 0
	bAxWcpuEn             = 1 << 1
	rAxPmcDbgCtrl2        = 0x00cc
	bAxSysonDisPmcrWrmsk  = 1 << 2
	rAxWllpsCtrl          = 0x0090
	bAxDisWlbtLpsenLopc   = 1 << 1
	rAxScoreboard         = 0x00ac
	rAxScorboard          = rAxScoreboard // legacy spelling kept for tests
	rAxHaltH2cCtrl        = 0x0160
	rAxHaltC2hCtrl        = 0x0164
	rAxHaltH2c            = 0x0168
	rAxHaltC2h            = 0x016c
	rAxWcpuFwCtrl         = 0x01e0
	bAxWcpuFwdlEn         = 1 << 0
	bAxH2cPathRdy         = 1 << 1
	bAxFwdlPathRdy        = 1 << 2
	bAxWcpuFwdlStsMask    = 0xe0
	rAxBootReason         = 0x01e6
	bAxBootReasonMask     = 0x00000007
	rAxUdm1               = 0x01f4
	rAxUdm2               = 0x01f8
	rAxSecCtrl            = 0x0c00
	bAxSecIdmemSizeMask   = 0x00030000
	rAxEecsEeskFuncSel    = 0x02d8
	bAxPinmuxEeskMask     = 0x000000f0
	bAxPinmuxEeskBtLog    = 0x00000001
	rAxWlanXtalSiCtrl     = 0x0270
	bAxXtalSiCmdPoll      = 1 << 31
	bAxXtalSiModeMask     = 0x03000000
	bAxXtalSiBitmaskMask  = 0x00ff0000
	bAxXtalSiDataMask     = 0x0000ff00
	bAxXtalSiAddrMask     = 0x000000ff
	rAxWlrfCtrl           = 0x02f0
	bAxAfcAfedig          = 1 << 17
	bAxWlrf1Ctrl7         = 1 << 15
	bAxWlrf1Ctrl1         = 1 << 9
	bAxWlrfCtrl7          = 1 << 7
	bAxWlrfCtrl1          = 1 << 1
	rAxPhyregSet          = 0x8040
	phyregSetAllCycle     = 0x08
	rAxSysCfg1            = 0x00f0
	bAxChipVerMask        = 0xf000
	rAxWlEfuseCtrl        = 0x000a
	bAxAutoloadSus        = 1 << 5
	bAxPwrCutEn           = rAxSysIsoCtrl
	rAxEfuseCtrl1V1Legacy = 0x0038

	// AX uniform MAC/BB channel registers.
	rAxWmacRfmod         = 0xc010
	bAxWmacRfmodMask     = 0x00000003
	rAxTxSubCarrierValue = 0xc088
	rAxTxrateChk         = 0xc628
	bAxBandMode          = 1 << 4
	bAxCheckCckEn        = 1 << 0
	bAxRtsLimitInOfdm6   = 1 << 1
	rMacPinSel           = 0x0734
	bChIdxSeg0           = 0x00ff0000
	rRstbAsync           = 0x0704
	bRstbAsyncAll        = 1 << 1
	rP0TxPwRstb          = 0x58dc
	bP0TxPwRstbManon     = 1 << 30
	rP1TxPwRstb          = 0x78dc
	bP1TxPwRstbManon     = 1 << 30
	rP0TssiTrk           = 0x5818
	bP0TssiTrkEn         = 1 << 30
	rP1TssiTrk           = 0x7818
	bP1TssiTrkEn         = 1 << 30
	rAdcFifo             = 0x20fc
	bAdcFifoRst          = 0xff000000
	rPktCtrl             = 0x47d4
	bPktPopEn            = 1 << 8
	rUpdClkAdc           = 0x0700
	bEnableCck           = 1 << 5
	rRxcca               = 0x2344
	bRxccaDis            = 1 << 31
	rPdCtrl              = 0x0c3c
	bPdHitDis            = 1 << 9
	rS0HwSiDis           = 0x1200
	bS0HwSiDisWRTrig     = 0x70000000
	rS1HwSiDis           = 0x3200
	bS1HwSiDisWRTrig     = 0x70000000
	rPath0TiaErrG1       = 0x4644
	bPath0TiaErrG1Sel    = 0xc0000000
	rP1Mode              = 0x4718
	bP1ModeSel           = 0xc0000000
	r2P4gBand            = 0x4970
	b2P4gBandSel         = 1 << 1
	rBandedged           = 0x4498
	bBandedgeEn          = 1 << 30
	rTxFir0              = 0x2300
	bTxFirMask           = 0x00ffffff
	rRxscoBC             = 0x23b0
	bRxscoBCTh           = 0x0007ffff
	rRxscoCCK            = 0x23b4
	bRxscoCCKTh          = 0x0007ffff
	rFc0Bw               = 0x4974
	bFc0BwSet            = 0xc0000000
	bFc0BwInv            = 0x0000007f
	rFc0BwV1             = 0x49c0
	rChbwMod             = 0x4978
	bChbwModSbw          = 0x00003000
	bChbwModPrich        = 0x00000f00
	bBtShare             = 1 << 14
	rChbwModV1           = 0x49c4
	bAntRxSeg0           = 0x0000000f
	rRxsc                = 0x237c
	bRxscEn              = 1 << 0
	rPath0BandSelV1      = 0x4738
	bPath0BandSelMaskV1  = 1 << 17
	rPath1BandSelV1      = 0x4aa4
	bPath1BandSelMaskV1  = 1 << 17
	rP0RfmodeOriRx       = 0x12ac
	bP0RfmodeOriRxAll    = 0x00fff000
	rP1RfmodeOriRx       = 0x32ac
	bP1RfmodeOriRxAll    = 0x00fff000
	rGntBtWgtEn          = 0x0c6c
	bGntBtWgtEn          = 1 << 21
	rBtDynDcEstEnV1      = 0x4420
	bBtDynDcEstEnMsk     = 1 << 31
	rAssignSbdOptV1      = 0x4440
	bAssignSbdOptEnV1    = 1 << 31
	rPath05mDetV1        = 0x46f8
	bPath05mDetEn        = 1 << 12
	bPath05mDetSb2       = 1 << 8
	bPath05mDetSb0       = 1 << 6
	bPath05mDetTh        = 0x3f
	rPath15mDetV1        = 0x47b8
	bPath15mDetEn        = 1 << 12
	bPath15mDetSb2       = 1 << 8
	bPath15mDetSb0       = 1 << 6
	bPath15mDetTh        = 0x3f
	rPath0BtShareV1      = 0x4738
	bPath0BtShareV1      = 1 << 19
	bPath0BtgPathV1      = 1 << 22
	rPath1BtShareV1      = 0x4aa4
	bPath1BtShareV1      = 1 << 19
	bPath1BtgPathV1      = 1 << 22

	// RF SWSI access used by RTL8852B.
	rSwsiDataV1           = 0x0370
	bSwsiDataValV1        = 0x000fffff
	bSwsiDataAddrV1       = 0x0ff00000
	bSwsiDataPathV1       = 0x70000000
	bSwsiDataBitMaskEnV1  = 1 << 31
	rSwsiBitMaskV1        = 0x0374
	rSwsiReadAddrV1       = 0x0378
	rSwsiV1               = 0x174c
	bSwsiWBusyV1          = 1 << 24
	bSwsiRBusyV1          = 1 << 25
	bSwsiRDataDoneV1      = 1 << 26
	rfregMask             = 0x000fffff
	rrCfgCh               = 0x18
	rrCfgChV1             = 0x10018
	rrCfgChBand1          = 0x00030000
	rrCfgChBand0          = 0x00000300
	rrCfgChPowLck         = 1 << 15
	rrCfgChTrxAh          = 1 << 14
	rrCfgChBcn            = 1 << 13
	rrCfgChBw2            = 1 << 12
	rrCfgChBw             = 0x00000c00
	rrCfgChCh             = 0x000000ff
	rrLdo                 = 0xb1
	rrLdoSel              = 0x000001c0
	rrLpf                 = 0xb7
	rrLpfBusy             = 1 << 8
	rrLckSt               = 0xcf
	rrLckStBin            = 1 << 0
	rrLutWe2              = 0xee
	rrLutWe2RtxBw         = 1 << 2
	rrLutWa               = 0x33
	rrLutWaM2             = 0x1f
	rrLutWd0              = 0x3f
	rrLutWd0Lb            = 0x3f
	rrTm2                 = 0x43
	rrTm2Off              = 0x000f0000
	cfgChBw20M            = 3
	cfgChBw40M            = 2
	cfgChBw80M            = 1
	rtl8852bDefaultSpsAna = 0x4f42
)

const (
	xtalSiAnaparWl = 0x90
	xtalSiSramCtrl = 0xa1
	xtalSiXtalXmd2 = 0x24
	xtalSiXtalXmd4 = 0x26
	xtalSiWlRfcS0  = 0x80
	xtalSiWlRfcS1  = 0x81
	xtalSiCv       = 0x41
	ralSiAcvMask   = 0x0f

	xtalSiSram2Rfc  = 1 << 7
	xtalSiGndShdnWl = 1 << 6
	xtalSiShdnWl    = 1 << 5
	xtalSiRfc2Rf    = 1 << 4
	xtalSiOffEi     = 1 << 3
	xtalSiOffWei    = 1 << 2
	xtalSiPonEi     = 1 << 1
	xtalSiPonWei    = 1 << 0
	xtalSiSramDis   = 1 << 1
	xtalSiLdoLps    = 0x70
	xtalSiLpsCap    = 0x0f
	xtalSiRf00      = 1 << 0
	xtalSiRf10      = 1 << 0
)

type family byte

const (
	family8852A family = iota
	family8852B
)

func (f family) String() string {
	if f == family8852B {
		return "RTL8852BU"
	}
	return "RTL8852AU"
}

func (f family) firmware() string {
	if f == family8852B {
		return "rtw8852b_fw-1.bin"
	}
	return "rtw8852a_fw.bin"
}

type registers struct {
	ctx context.Context
	u   *usr.USB
	err error
}

func (r *registers) transfer(addr uint32, width int, value uint32, read bool) uint32 {
	if r.err != nil {
		return 0
	}
	if r.ctx != nil {
		if r.err = r.ctx.Err(); r.err != nil {
			return 0
		}
	}
	var raw [4]byte
	if read {
		r.err = r.u.ControlIn(rtw89VendorReq, uint16(addr), uint16(addr>>16), raw[:width])
	} else {
		binary.LittleEndian.PutUint32(raw[:], value)
		r.err = r.u.ControlOut(rtw89VendorReq, uint16(addr), uint16(addr>>16), raw[:width])
	}
	if r.err != nil {
		r.err = fmt.Errorf("RTL8852 register %#06x: %w", addr, r.err)
		return 0
	}
	var out [4]byte
	copy(out[:], raw[:width])
	return binary.LittleEndian.Uint32(out[:])
}

func (r *registers) read(addr uint32, width int) uint32 { return r.transfer(addr, width, 0, true) }
func (r *registers) write(addr uint32, width int, v uint32) {
	r.transfer(addr, width, v, false)
}
func (r *registers) update(addr uint32, width int, clear, set uint32) {
	r.write(addr, width, r.read(addr, width)&^clear|set)
}
func (r *registers) field(addr uint32, width int, mask, value uint32) {
	r.update(addr, width, mask, value&mask)
}

func (r *registers) wait(addr uint32, width int, mask, want uint32, timeout time.Duration) bool {
	if r.err != nil {
		return false
	}
	deadline := time.Now().Add(timeout)
	for {
		v := r.read(addr, width)
		if r.err != nil {
			return false
		}
		if v&mask == want {
			return true
		}
		if time.Now().After(deadline) {
			r.err = fmt.Errorf("RTL8852 register %#06x timeout (value %#x, want %#x/%#x)", addr, v, want, mask)
			return false
		}
		time.Sleep(50 * time.Microsecond)
	}
}

type bulkRead func(context.Context, []byte) (int, error)
type bulkWrite func(context.Context, []byte) (int, error)

func openPipes(u *usr.USB) (read bulkRead, tx, fw bulkWrite, err error) {
	if u == nil || u.Dev == nil || u.Intf == nil || u.In == nil || u.Out == nil {
		return nil, nil, nil, errors.New("RTL8852: claim WLAN interface first")
	}
	in, out, err := u.BulkEndpoints()
	if err != nil {
		return nil, nil, nil, err
	}
	if len(in) == 0 || len(out) < 3 {
		return nil, nil, nil, fmt.Errorf("RTL8852: found %d IN and %d OUT bulk endpoints", len(in), len(out))
	}
	iep, err := u.In(in[0])
	if err != nil || iep == nil {
		return nil, nil, nil, fmt.Errorf("RTL8852: open bulk IN: %w", err)
	}
	tep, err := u.Out(out[0])
	if err != nil || tep == nil {
		return nil, nil, nil, fmt.Errorf("RTL8852: open TX bulk OUT: %w", err)
	}
	fep, err := u.Out(out[2])
	if err != nil || fep == nil {
		return nil, nil, nil, fmt.Errorf("RTL8852: open FW bulk OUT: %w", err)
	}
	return iep.ReadContext, tep.WriteContext, fep.WriteContext, nil
}

func (r *registers) inspect() (cut uint8, err error) {
	cfg := r.read(rAxSysCfg1, 4)
	if r.err != nil {
		return 0, r.err
	}
	if cfg == 0xffffffff || cfg == 0xdeadbeef {
		return 0, errors.New("RTL8852: unreadable system configuration")
	}
	return uint8((cfg & bAxChipVerMask) >> 12), nil
}
