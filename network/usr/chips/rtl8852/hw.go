// SPDX-License-Identifier: BSD-3-Clause
// Power, eFuse and channel programming sequences follow Linux rtw89
// (mac.c, efuse.c, rtw8852a.c, rtw8852b.c, rtw8852b_common.c, phy.c).
package rtl8852

import (
	"bytes"
	"errors"
	"fmt"
	"math/bits"
	"time"
)

var errInvalidEFuse = errors.New("RTL8852: invalid eFuse content")

const phyCRBase = 0x10000

const (
	pwrCmdWrite = 0
	pwrCmdPoll  = 1
	pwrCmdEnd   = 3
	intfUsb     = 1 << 1
	intfAll     = 0x7
	cvAll       = 0xff
)

type pwrCfg struct {
	addr   uint32
	cvMask uint8
	intf   uint8
	cmd    byte
	mask   uint8
	val    uint8
}

var pwrOn8852A = []pwrCfg{
	{0x0005, cvAll, intfAll, pwrCmdWrite, 1<<4 | 1<<3, 0},
	{0x0005, cvAll, intfAll, pwrCmdWrite, 1 << 7, 0},
	{0x0005, cvAll, intfAll, pwrCmdWrite, 1 << 2, 0},
	{0x0006, cvAll, intfAll, pwrCmdPoll, 1 << 1, 1 << 1},
	{0x0006, cvAll, intfAll, pwrCmdWrite, 1 << 0, 1 << 0},
	{0x0005, cvAll, intfAll, pwrCmdWrite, 1 << 0, 1 << 0},
	{0x0005, cvAll, intfAll, pwrCmdPoll, 1 << 0, 0},
	{0x106d, 1<<1 | 1<<2, intfUsb, pwrCmdWrite, 1 << 6, 0},
	{0x0088, cvAll, intfAll, pwrCmdWrite, 1 << 0, 1 << 0},
	{0x0088, cvAll, intfAll, pwrCmdWrite, 1 << 0, 0},
	{0x0088, cvAll, intfAll, pwrCmdWrite, 1 << 0, 1 << 0},
	{0x0088, cvAll, intfAll, pwrCmdWrite, 1 << 0, 0},
	{0x0088, cvAll, intfAll, pwrCmdWrite, 1 << 0, 1 << 0},
	{0x0083, cvAll, intfAll, pwrCmdWrite, 1 << 6, 0},
	{0x0080, cvAll, intfAll, pwrCmdWrite, 1 << 5, 1 << 5},
	{0x0024, cvAll, intfAll, pwrCmdWrite, 0x1f, 0},
	{0x02a0, cvAll, intfAll, pwrCmdWrite, 1 << 1, 1 << 1},
	{0x02a2, cvAll, intfAll, pwrCmdWrite, 1<<7 | 1<<6 | 1<<5, 0},
	{0x02a0, 1 << 0, intfAll, pwrCmdWrite, 1<<7 | 1<<6, 0},
	{0, 0, 0, pwrCmdEnd, 0, 0},
}

func (r *registers) execPowerSeq(seq []pwrCfg, cut uint8) error {
	if cut > 6 {
		cut = 6
	}
	cv := uint8(1) << cut
	for _, cfg := range seq {
		if cfg.cmd == pwrCmdEnd {
			break
		}
		if cfg.intf&intfUsb == 0 || cfg.cvMask&cv == 0 {
			continue
		}
		switch cfg.cmd {
		case pwrCmdWrite:
			v := uint8(r.read(cfg.addr, 1))
			v = v&^cfg.mask | cfg.val&cfg.mask
			r.write(cfg.addr, 1, uint32(v))
		case pwrCmdPoll:
			if !r.wait(cfg.addr, 1, uint32(cfg.mask), uint32(cfg.val&cfg.mask), 100*time.Millisecond) {
				return r.err
			}
		}
		if r.err != nil {
			return r.err
		}
	}
	return r.err
}

func (r *registers) xtalWrite(offset, val, mask uint32) bool {
	v := offset&0xff | (val&0xff)<<8 | (mask&0xff)<<16 | bAxXtalSiCmdPoll
	r.write(rAxWlanXtalSiCtrl, 4, v)
	return r.wait(rAxWlanXtalSiCtrl, 4, bAxXtalSiCmdPoll, 0, 20*time.Millisecond)
}

func (r *registers) powerOnB() error {
	r.write(rAxSpsAnaOnCtrl2, 2, rtl8852bDefaultSpsAna)
	r.update(rAxSysPwCtrl, 4, bAxAfsmWlsusEn|bAxAfsmPcieSusEn, 0)
	r.update(rAxSysPwCtrl, 4, 0, bAxDisWlbtPdnSusEn)
	r.update(rAxWllpsCtrl, 4, 0, bAxDisWlbtLpsenLopc)
	r.update(rAxSysPwCtrl, 4, bAxApdmHpdn, 0)
	r.update(rAxSysPwCtrl, 4, bAxApfmSwlps, 0)
	if !r.wait(rAxSysPwCtrl, 4, bAxRdySyspwr, bAxRdySyspwr, 100*time.Millisecond) {
		return r.err
	}
	r.update(rAxAfeLdoCtrl, 4, 0, bAxAonOffPcEn)
	if !r.wait(rAxAfeLdoCtrl, 4, bAxAonOffPcEn, bAxAonOffPcEn, 100*time.Millisecond) {
		return r.err
	}
	r.field(rAxSpsDigOffCtrl0, 4, bAxC1L1Mask, 1)
	r.field(rAxSpsDigOffCtrl0, 4, bAxC3L1Mask, 3)
	r.update(rAxSysPwCtrl, 4, 0, bAxEnWlon)
	r.update(rAxSysPwCtrl, 4, 0, bAxApfnOnmac)
	if !r.wait(rAxSysPwCtrl, 4, bAxApfnOnmac, 0, 100*time.Millisecond) {
		return r.err
	}
	r.update(rAxPlatformEnable, 1, 0, bAxPlatformEn)
	r.update(rAxPlatformEnable, 1, bAxPlatformEn, 0)
	r.update(rAxPlatformEnable, 1, 0, bAxPlatformEn)
	r.update(rAxPlatformEnable, 1, bAxPlatformEn, 0)
	r.update(rAxPlatformEnable, 1, 0, bAxPlatformEn)
	r.update(rAxSysAdiePadPwrCtrl, 4, 0, bAxSymPadpdnWlPta1p3)
	if !r.xtalWrite(xtalSiAnaparWl, xtalSiGndShdnWl, xtalSiGndShdnWl) {
		return r.err
	}
	r.update(rAxSysAdiePadPwrCtrl, 4, 0, bAxSymPadpdnWlRfc1p3)
	if !r.xtalWrite(xtalSiAnaparWl, xtalSiShdnWl, xtalSiShdnWl) ||
		!r.xtalWrite(xtalSiAnaparWl, xtalSiOffWei, xtalSiOffWei) ||
		!r.xtalWrite(xtalSiAnaparWl, xtalSiOffEi, xtalSiOffEi) ||
		!r.xtalWrite(xtalSiAnaparWl, 0, xtalSiRfc2Rf) ||
		!r.xtalWrite(xtalSiAnaparWl, xtalSiPonWei, xtalSiPonWei) ||
		!r.xtalWrite(xtalSiAnaparWl, xtalSiPonEi, xtalSiPonEi) ||
		!r.xtalWrite(xtalSiAnaparWl, 0, xtalSiSram2Rfc) ||
		!r.xtalWrite(xtalSiSramCtrl, 0, xtalSiSramDis) ||
		!r.xtalWrite(xtalSiXtalXmd2, 0, xtalSiLdoLps) ||
		!r.xtalWrite(xtalSiXtalXmd4, 0, xtalSiLpsCap) {
		return r.err
	}
	r.update(rAxPmcDbgCtrl2, 4, 0, bAxSysonDisPmcrWrmsk)
	r.update(rAxSysIsoCtrl, 4, 0, bAxIsoEb2core)
	r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB15, 0)
	time.Sleep(time.Millisecond)
	r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB14, 0)
	r.update(rAxPmcDbgCtrl2, 4, bAxSysonDisPmcrWrmsk, 0)
	r.field(rAxSpsDigOnCtrl0, 4, bAxVolL1Mask, 9)
	r.field(rAxSpsDigOnCtrl0, 4, bAxVrefpfmLMask, 0xa<<22)
	r.update(rAxSysPwCtrl, 4, 0, bAxEnWlon)
	// Enable MAC/CMAC blocks exactly as rtw8852b_pwr_on_func().
	r.update(0x8400, 4, 0, bAxDmacFuncEnAll)
	r.update(0xc000, 4, 0, bAxCmacFuncEnAll)
	r.field(rAxEecsEeskFuncSel, 4, bAxPinmuxEeskMask, bAxPinmuxEeskBtLog<<4)
	return r.err
}

const (
	bAxDmacFuncEnAll = 0x7fff8000
	bAxCmacFuncEnAll = 0x7000803f
)

func (r *registers) powerOn(f family, cut uint8) error {
	if f == family8852B {
		return r.powerOnB()
	}
	if err := r.execPowerSeq(pwrOn8852A, cut); err != nil {
		return err
	}
	return r.err
}

func (r *registers) shutdown() error {
	// Notify firmware that the driver is leaving, then quiesce the CPU and MAC.
	r.write(rAxScoreboard+3, 1, 0x80)
	r.update(rAxPlatformEnable, 1, bAxWcpuEn, 0)
	r.update(rAxWcpuFwCtrl, 4, bAxWcpuFwdlEn|bAxH2cPathRdy|bAxFwdlPathRdy, 0)
	r.update(rAxSysClkCtrl, 4, bAxCpuClkEn, 0)
	return r.err
}

// eFuse layout offsets for the USB variants (computed from rtw8852a.h and
// rtw8852b_common.h); both structures place the MAC at the same physical
// logical-map base +0x438/+0x488 respectively.
const (
	efusePhySize   = 1216
	efuseSecCtrl   = 4
	efuseMAC8852A  = 1080
	efuseMAC8852B  = 1160
	efuseRfeOffset = 714
	efuseLogSizeA  = 1536
	efuseLogSizeB  = 2048
	phycapAddr     = 0x580
	phycapSize     = 128
)

func (r *registers) dumpEFuseRange(f family, start, size int) ([]byte, error) {
	if f == family8852B {
		r.update(rAxPmcDbgCtrl2, 4, 0, bAxSysonDisPmcrWrmsk)
		r.update(rAxSysIsoCtrl, 4, 0, bAxPwcEv2efB14)
		time.Sleep(time.Millisecond)
		r.update(rAxSysIsoCtrl, 4, 0, bAxPwcEv2efB15)
		r.update(rAxSysIsoCtrl, 4, bAxIsoEb2core, 0)
	}
	out := make([]byte, size)
	for i := range out {
		addr := start + i
		r.write(rAxEfuseCtrl, 4, uint32(addr)<<16)
		if !r.wait(rAxEfuseCtrl, 4, bAxEfRdy, bAxEfRdy, 100*time.Millisecond) {
			if f == family8852B {
				r.update(rAxSysIsoCtrl, 4, 0, bAxIsoEb2core)
				r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB15, 0)
				time.Sleep(time.Millisecond)
				r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB14, 0)
				r.update(rAxPmcDbgCtrl2, 4, bAxSysonDisPmcrWrmsk, 0)
			}
			return nil, r.err
		}
		out[i] = byte(r.read(rAxEfuseCtrl, 4) & 0xff)
	}
	if f == family8852B {
		r.update(rAxSysIsoCtrl, 4, 0, bAxIsoEb2core)
		r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB15, 0)
		time.Sleep(time.Millisecond)
		r.update(rAxSysIsoCtrl, 4, bAxPwcEv2efB14, 0)
		r.update(rAxPmcDbgCtrl2, 4, bAxSysonDisPmcrWrmsk, 0)
	}
	return out, r.err
}

func (r *registers) dumpPhysicalEFuse(f family) ([]byte, error) {
	return r.dumpEFuseRange(f, 0, efusePhySize)
}

func (r *registers) dumpPhycap(f family) ([]byte, error) {
	return r.dumpEFuseRange(f, phycapAddr, phycapSize)
}

func decodeLogicalEFuse(phy []byte, logSize int) ([]byte, error) {
	if len(phy) < efusePhySize {
		return nil, errors.New("RTL8852: short physical eFuse map")
	}
	logical := make([]byte, logSize)
	for i := range logical {
		logical[i] = 0xff
	}
	for phyIdx := efuseSecCtrl; phyIdx < len(phy)-efuseSecCtrl-1; {
		hdr1, hdr2 := phy[phyIdx], phy[phyIdx+1]
		if hdr1 == 0xff || hdr2 == 0xff {
			break
		}
		blk := int((hdr2&0xf0)>>4 | (hdr1&0x0f)<<4)
		wordEn := hdr2 & 0x0f
		phyIdx += 2
		for i := 0; i < 4; i++ {
			if wordEn&(1<<i) != 0 {
				continue
			}
			logIdx := (blk << 3) + (i << 1)
			if phyIdx+1 >= len(phy)-efuseSecCtrl || logIdx+1 >= len(logical) {
				return nil, fmt.Errorf("%w: malformed logical map", errInvalidEFuse)
			}
			logical[logIdx] = phy[phyIdx]
			logical[logIdx+1] = phy[phyIdx+1]
			phyIdx += 2
		}
	}
	return logical, nil
}

func (r *registers) readEFuse(f family) (mac []byte, rfe byte, valid bool, phy []byte, err error) {
	if f == family8852A {
		v := r.read(rAxWlEfuseCtrl, 2)
		if r.err != nil {
			return nil, 0, false, nil, r.err
		}
		valid = v&bAxAutoloadSus != 0
	} else {
		valid = true
	}
	phy, err = r.dumpPhysicalEFuse(f)
	if err != nil {
		return nil, 0, false, nil, err
	}
	logSize := efuseLogSizeA
	macOff := efuseMAC8852A
	if f == family8852B {
		logSize = efuseLogSizeB
		macOff = efuseMAC8852B
	}
	logical, err := decodeLogicalEFuse(phy, logSize)
	if err != nil {
		return nil, 0, false, phy, err
	}
	if macOff+6 > len(logical) {
		return nil, 0, false, phy, errors.New("RTL8852: eFuse MAC offset out of range")
	}
	mac = bytes.Clone(logical[macOff : macOff+6])
	if efuseRfeOffset < len(logical) {
		rfe = logical[efuseRfeOffset]
	}
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return nil, rfe, valid, phy, fmt.Errorf("%w: invalid factory MAC", errInvalidEFuse)
	}
	return mac, rfe, valid, phy, nil
}

// ---- RF access ----

func (r *registers) swsiIdle() bool {
	return r.wait(rSwsiV1, 4, bSwsiWBusyV1|bSwsiRBusyV1, 0, 20*time.Millisecond)
}

func (r *registers) rfDirectBase(f family, path int) uint32 {
	base := uint32(0xc000)
	if f == family8852B {
		base = 0xe000
	}
	return base + uint32(path)*0x1000
}

// rfWrite matches rtw89_write_rf: data is an unshifted field value.
func (r *registers) rfWrite(f family, path int, addr, mask, data uint32) {
	if mask&rfregMask == 0 {
		return
	}
	shift := bits.TrailingZeros32(mask & rfregMask)
	data = (data << shift) & mask & rfregMask
	if f == family8852B && addr&(1<<16) == 0 {
		if !r.swsiIdle() {
			return
		}
		var en uint32
		if mask&rfregMask != rfregMask {
			en = bSwsiDataBitMaskEnV1
			r.write(rSwsiBitMaskV1, 4, mask&rfregMask)
		}
		v := data | ((addr & 0xff) << 20) | uint32(path)<<28 | en
		r.write(rSwsiDataV1, 4, v)
		return
	}
	reg := r.rfDirectBase(f, path) + (addr&0xff)*4
	r.field(reg, 4, mask&rfregMask, data)
	time.Sleep(time.Microsecond)
}

// rfRead matches rtw89_read_rf: returns the field value shifted to bit 0.
func (r *registers) rfRead(f family, path int, addr, mask uint32) uint32 {
	mask &= rfregMask
	if mask == 0 {
		return 0
	}
	shift := bits.TrailingZeros32(mask)
	var raw uint32
	if f == family8852B && addr&(1<<16) == 0 {
		if !r.swsiIdle() {
			return 0
		}
		r.write(rSwsiReadAddrV1, 4, (addr&0xff)|uint32(path)<<8)
		time.Sleep(2 * time.Microsecond)
		if !r.wait(rSwsiV1, 4, bSwsiRDataDoneV1, bSwsiRDataDoneV1, 20*time.Millisecond) {
			return 0
		}
		raw = r.read(rSwsiV1, 4) & mask
		return raw >> shift
	}
	reg := r.rfDirectBase(f, path) + (addr&0xff)*4
	raw = r.read(reg, 4) & mask
	return raw >> shift
}

// phyField writes a pre-shifted BB/PHY register field (existing callers use
// values already aligned to the mask).
func (r *registers) phyField(addr uint32, mask, packed uint32) {
	r.field(addr+phyCRBase, 4, mask, packed)
}

// phyWriteMask/phyReadMask/phyWidth/phySetClr follow the rtw89 PHY wrappers:
// writes take unshifted field values, reads return shifted field values.
func (r *registers) phyWriteMask(addr, mask, data uint32) {
	if mask == 0 {
		return
	}
	shift := bits.TrailingZeros32(mask)
	r.update(addr+phyCRBase, 4, mask, (data<<shift)&mask)
}

func (r *registers) phyWriteSet(addr, bitsMask uint32) {
	r.update(addr+phyCRBase, 4, 0, bitsMask)
}

func (r *registers) phyWriteClr(addr, bitsMask uint32) {
	r.update(addr+phyCRBase, 4, bitsMask, 0)
}

func (r *registers) phyReadMask(addr, mask uint32) uint32 {
	v := r.read(addr+phyCRBase, 4)
	if mask == 0 {
		return v
	}
	return (v & mask) >> bits.TrailingZeros32(mask)
}

// ---- Channel tuning ----

func scoMapping(ch int) uint32 {
	switch {
	case ch == 1:
		return 109
	case ch >= 2 && ch <= 6:
		return 108
	case ch >= 7 && ch <= 10:
		return 107
	case ch >= 11 && ch <= 14:
		return 106
	case ch == 36 || ch == 38:
		return 51
	case ch >= 40 && ch <= 58:
		return 50
	case ch >= 60 && ch <= 64:
		return 49
	case ch == 100 || ch == 102:
		return 48
	case ch >= 104 && ch <= 126:
		return 47
	case ch >= 128 && ch <= 151:
		return 46
	case ch >= 153 && ch <= 177:
		return 45
	default:
		return 0
	}
}

var scoBarkerThreshold = []uint32{0x1cfea, 0x1d0e1, 0x1d1d7, 0x1d2cd, 0x1d3c3, 0x1d4b9, 0x1d5b0, 0x1d6a6, 0x1d79c, 0x1d892, 0x1d988, 0x1da7f, 0x1db75, 0x1ddc4}
var scoCCKThreshold = []uint32{0x27de3, 0x27f35, 0x28088, 0x281da, 0x2832d, 0x2847f, 0x285d2, 0x28724, 0x28877, 0x289c9, 0x28b1c, 0x28c6e, 0x28dc1, 0x290ed}

func (r *registers) setSCOCCK(ch int) {
	if ch < 1 || ch > 14 {
		return
	}
	i := ch - 1
	r.phyField(rRxscoBC, bRxscoBCTh, scoBarkerThreshold[i])
	r.phyField(rRxscoCCK, bRxscoCCKTh, scoCCKThreshold[i])
}

func (r *registers) writeTXFIR(ch int) {
	values := []uint32{0x3d23ff, 0x29b354, 0x0fc1c8, 0xfdb053, 0xf86f9a, 0xfaef92, 0xfe5fcc, 0xffdff5}
	if ch == 14 {
		values = []uint32{0x3b13ff, 0x1c42de, 0xfdb0ad, 0xf60f6e, 0xfd8f92, 0x2d011, 0x1c02c, 0xfff00a}
	}
	for i, v := range values {
		r.phyField(uint32(rTxFir0)+uint32(i*4), bTxFirMask, v)
	}
}

func encodeChanIdx(ch int) uint32 {
	if ch >= 1 && ch <= 14 {
		return uint32(ch & 0xf)
	}
	// Base channel indexes from Linux rtw89_ch_base_table: 36, 100, 132, 149
	// map to nibble values 2..5; the offset is in 2-channel steps.
	idx, base := 2, 36
	for i, b := range []int{36, 100, 132, 149} {
		if ch >= b {
			idx, base = 2+i, b
		}
	}
	return uint32(idx<<4) | uint32(((ch-base)>>1)&0xf)
}

func (r *registers) tuneA(ch int) {
	// MAC receive/transmit rate checks.
	r.field(rAxWmacRfmod, 1, bAxWmacRfmodMask, 0)
	r.write(rAxTxSubCarrierValue, 4, 0)
	if ch > 14 {
		r.update(rAxTxrateChk, 1, bAxBandMode, 0)
		r.update(rAxTxrateChk, 1, 0, bAxCheckCckEn|bAxRtsLimitInOfdm6)
	} else {
		r.update(rAxTxrateChk, 1, bAxCheckCckEn|bAxRtsLimitInOfdm6, 0)
		r.update(rAxTxrateChk, 1, 0, bAxBandMode)
	}

	is2g := ch <= 14
	if is2g {
		r.setSCOCCK(ch)
	}
	// RF synthesizer channel and bandwidth for both paths.
	for path := 0; path < 2; path++ {
		v := r.rfRead(family8852A, path, rrCfgCh, rfregMask)
		v &^= 0x303ff
		v |= uint32(ch)
		if !is2g {
			v |= 1<<16 | 1<<8
		}
		r.rfWrite(family8852A, path, rrCfgCh, rfregMask, v)
	}
	if is2g {
		r.phyField(rPath0TiaErrG1, bPath0TiaErrG1Sel, 1<<30)
		r.phyField(rP1Mode, bP1ModeSel, 1<<30)
	} else {
		r.phyField(rPath0TiaErrG1, bPath0TiaErrG1Sel, 0)
		r.phyField(rP1Mode, bP1ModeSel, 0)
	}
	r.phyField(rFc0Bw, bFc0BwInv, scoMapping(ch))
	if is2g {
		r.phyField(rBandedged, bBandedgeEn, bBandedgeEn)
	} else {
		r.phyField(rBandedged, bBandedgeEn, 0)
	}
	r.writeTXFIR(ch)
	// 20 MHz baseband/RF bandwidth.
	r.phyField(rFc0Bw, bFc0BwSet, 0)
	r.phyField(rChbwMod, bChbwModSbw, 0)
	r.phyField(rChbwMod, bChbwModPrich, 0)
	for _, path := range []int{0, 1} {
		adc := []uint32{0x12d0, 0x32d0}[path]
		wbadc := []uint32{0x12ec, 0x32ec}[path]
		r.phyField(adc, 0x6000, 0)
		r.phyField(wbadc, 0x30, 2<<4)
		v := r.rfRead(family8852A, path, rrCfgCh, rfregMask)
		v &^= 1<<11 | 1<<10
		v |= 1<<11 | 1<<10
		r.rfWrite(family8852A, path, rrCfgCh, rfregMask, v)
	}
	if is2g {
		r.phyField(rRxcca, bRxccaDis, 0)
	} else {
		r.phyField(rRxcca, bRxccaDis, bRxccaDis)
		// Short baseband reset before RF retune.
		r.phyField(rFc0Bw, bFc0BwSet, 0)
	}
	r.phyField(rMacPinSel, bChIdxSeg0, encodeChanIdx(ch)<<16)
	r.phyField(rRstbAsync, bRstbAsyncAll, bRstbAsyncAll)
	r.phyField(rRstbAsync, bRstbAsyncAll, 0)
	r.phyField(rRstbAsync, bRstbAsyncAll, bRstbAsyncAll)
}

func (r *registers) tuneB(ch int) {
	is2g := ch <= 14
	r.field(rAxWmacRfmod, 1, bAxWmacRfmodMask, 0)
	r.write(rAxTxSubCarrierValue, 4, 0)
	if !is2g {
		r.update(rAxTxrateChk, 1, bAxBandMode, 0)
		r.update(rAxTxrateChk, 1, 0, bAxCheckCckEn|bAxRtsLimitInOfdm6)
	} else {
		r.update(rAxTxrateChk, 1, bAxCheckCckEn|bAxRtsLimitInOfdm6, 0)
		r.update(rAxTxrateChk, 1, 0, bAxBandMode)
	}
	if is2g {
		r.setSCOCCK(ch)
	}
	if is2g {
		r.phyField(rPath0BandSelV1, bPath0BandSelMaskV1, bPath0BandSelMaskV1)
		r.phyField(rPath1BandSelV1, bPath1BandSelMaskV1, bPath1BandSelMaskV1)
	} else {
		r.phyField(rPath0BandSelV1, bPath0BandSelMaskV1, 0)
		r.phyField(rPath1BandSelV1, bPath1BandSelMaskV1, 0)
	}
	r.phyField(rFc0BwV1, bFc0BwInv, scoMapping(ch))
	r.writeTXFIR(ch)
	// 20 MHz configuration.
	r.phyField(rFc0BwV1, bFc0BwSet, 0)
	r.phyField(rChbwModV1, bChbwModSbw, 0)
	r.phyField(rChbwModV1, bChbwModPrich, 0)
	r.phyField(rP0RfmodeOriRx, bP0RfmodeOriRxAll, 0x333<<12)
	r.phyField(rP1RfmodeOriRx, bP1RfmodeOriRxAll, 0x333<<12)
	for path := 0; path < 2; path++ {
		adc := []uint32{0xc0ec, 0xc1ec}[path]
		wbadc := []uint32{0xc0e4, 0xc1e4}[path]
		r.phyField(adc, 0x6000, 0)
		r.phyField(wbadc, 0x30, 2<<4)
	}
	if is2g {
		r.phyField(rUpdClkAdc, bEnableCck, bEnableCck)
		r.phyField(rRxcca, bRxccaDis, 0)
	} else {
		r.phyField(rUpdClkAdc, bEnableCck, 0)
		r.phyField(rRxcca, bRxccaDis, bRxccaDis)
		r.phyField(rPath0BtShareV1, bPath0BtShareV1|bPath0BtgPathV1, 0)
		r.phyField(rPath1BtShareV1, bPath1BtShareV1|bPath1BtgPathV1, 0)
		r.phyField(rChbwModV1, bBtShare, 0)
		r.phyField(rFc0BwV1, 0x03c00000, 0) // B_ANT_RX_BT_SEG0
		r.phyField(rBtDynDcEstEnV1, bBtDynDcEstEnMsk, 0)
		r.phyField(rGntBtWgtEn, bGntBtWgtEn, 0)
	}
	r.phyField(rMacPinSel, bChIdxSeg0, encodeChanIdx(ch)<<16)
	// 20 MHz 5m mask disabled.
	r.phyField(rPath05mDetV1, bPath05mDetEn, 0)
	r.phyField(rPath15mDetV1, bPath15mDetEn, 0)
	r.phyField(rAssignSbdOptV1, bAssignSbdOptEnV1, 0)
	// Monitor mode drops packet-popularity adaptation.
	r.phyField(rPktCtrl, bPktPopEn, 0)
	// Baseband reset sequence.
	r.phyField(rS0HwSiDis, bS0HwSiDisWRTrig, 7<<28)
	r.phyField(rS1HwSiDis, bS1HwSiDisWRTrig, 7<<28)
	time.Sleep(time.Microsecond)
	r.phyField(rRstbAsync, bRstbAsyncAll, bRstbAsyncAll)
	r.phyField(rRstbAsync, bRstbAsyncAll, 0)
	r.phyField(rS0HwSiDis, bS0HwSiDisWRTrig, 0)
	r.phyField(rS1HwSiDis, bS1HwSiDisWRTrig, 0)
	r.phyField(rRstbAsync, bRstbAsyncAll, bRstbAsyncAll)

	// RF channel and bandwidth programming (both SWSI and direct RF paths).
	for path := 0; path < 2; path++ {
		for _, addr := range []uint32{rrCfgCh, rrCfgChV1} {
			v := r.rfRead(family8852B, path, addr, rfregMask)
			v &^= rrCfgChBand1 | rrCfgChBand0 | rrCfgChCh | rrCfgChPowLck | rrCfgChTrxAh | rrCfgChBcn
			v |= uint32(ch) & rrCfgChCh
			if !is2g {
				v |= 1<<16 | 1<<8
			}
			v &^= rrCfgChPowLck | rrCfgChTrxAh | rrCfgChBcn | rrCfgChBw2
			v |= rrCfgChBw2
			v &^= rrCfgChBw
			v |= cfgChBw20M << 10
			r.rfWrite(family8852B, path, addr, rfregMask, v)
		}
		r.rfWrite(family8852B, path, rrLutWe2, rrLutWe2RtxBw, 1)
		r.rfWrite(family8852B, path, rrLutWa, rrLutWaM2, 0x12)
		r.rfWrite(family8852B, path, rrLutWd0, rrLutWd0Lb, 0x1b)
		r.rfWrite(family8852B, path, rrLutWe2, rrLutWe2RtxBw, 0)
	}
}

func (r *registers) tune(f family, ch int) error {
	if ch < 1 || ch > 165 || (ch > 14 && ch < 36) {
		return fmt.Errorf("RTL8852: unsupported channel %d", ch)
	}
	if f == family8852B {
		r.tuneB(ch)
	} else {
		r.tuneA(ch)
	}
	return r.err
}
