// SPDX-License-Identifier: BSD-3-Clause
// eFuse PHYCAP parsing, power trim, RCK and RX DCK calibration follow Linux
// rtw89 rtw8852a.c, rtw8852b_common.c, rtw8852a_rfk.c and rtw8852b_rfk.c.
package rtl8852

import "time"

const (
	rrModMask     = 0x000f0000
	rrModVRx      = 3
	rrRsv1        = 0x05
	rrRsv1Rst     = 1 << 0
	rrRckc        = 0x1b
	rrRckcCA      = 0x00007c00
	rrRcks        = 0x1c
	rrRcko        = 0x1d
	rrRckoOff     = 0x00003e00
	rrRfc         = 0xf0
	rrRfcCken     = 1 << 1
	rrDck         = 0x92
	rrDckFine     = 1 << 1
	rrDckLv       = 1 << 0
	rrDck1        = 0x93
	rrDck1Clr     = 0x0f
	rrDck1Sel     = 1 << 3
	rrDck2        = 0x94
	rrDck2Cycle   = 0xfc
	rrBiasA       = 0x60
	rrBiasATxg    = 0x0000f000
	rrBiasATxa    = 0x000f0000
	rrRckPollMask = 1 << 3
	rAnaparPw15   = 0x030c
	bAnaparPw15H  = 0x0f000000
	rAnapar       = 0x032c
	bAnaparAdcClk = 1 << 30
	bAnaparFltrst = 1 << 22
	bAnaparCrxbb  = 0x00070000
	rP0NrBw       = 0x12b8
	bP0NrBwDbg    = 1 << 30
	rP0RxCk       = 0x12a0
	bP0RxCkOn     = 1 << 19
	bP0RxCkVal    = 0x00070000
	rS0RxDc2      = 0x12d8
	bS0RxDc2Men   = 0x00000030
	bS0RxDc2Avg   = 0x000000c0
)

type powerTrimInfo struct {
	pgThermalTrim bool
	pgPABiasTrim  bool
	powerKValid   bool
	tssiTrim      [2][8]byte
	thermalTrim   [2]byte
	paBiasTrim    [2]byte
}

func parsePhycap(phycap []byte, f family) powerTrimInfo {
	var info powerTrimInfo
	at := func(addr int) byte {
		off := addr - phycapAddr
		if off < 0 || off >= len(phycap) {
			return 0xff
		}
		return phycap[off]
	}
	if f == family8852B && at(0x5e9) == 0xaa {
		info.powerKValid = true
	}
	tssiAddrs := [2]int{0x5d6, 0x5ab}
	pg := false
	for path := 0; path < 2; path++ {
		for j := 0; j < len(info.tssiTrim[path]); j++ {
			v := at(tssiAddrs[path] - j)
			info.tssiTrim[path][j] = v
			if v != 0xff {
				pg = true
			}
		}
	}
	if !pg {
		info.tssiTrim = [2][8]byte{}
	}
	thmAddrs := [2]int{0x5df, 0x5dc}
	pabiasAddrs := [2]int{0x5de, 0x5db}
	for path := 0; path < 2; path++ {
		info.thermalTrim[path] = at(thmAddrs[path])
		if info.thermalTrim[path] != 0xff {
			info.pgThermalTrim = true
		}
		info.paBiasTrim[path] = at(pabiasAddrs[path])
		if info.paBiasTrim[path] != 0xff {
			info.pgPABiasTrim = true
		}
	}
	return info
}

func (r *registers) applyPowerTrim(f family, info powerTrimInfo) error {
	if info.pgThermalTrim {
		for path := 0; path < 2; path++ {
			raw := info.thermalTrim[path]
			setting := ((raw & 1) << 3) | ((raw & 0x1f) >> 1)
			r.rfWrite(f, path, rrTm2, rrTm2Off, uint32(setting))
		}
	}
	if info.pgPABiasTrim {
		for path := 0; path < 2; path++ {
			raw := info.paBiasTrim[path]
			txg := uint32(raw & 0xf)
			txa := uint32((raw >> 4) & 0xf)
			r.rfWrite(f, path, rrBiasA, rrBiasATxg, txg)
			r.rfWrite(f, path, rrBiasA, rrBiasATxa, txa)
		}
	}
	return r.err
}

func (r *registers) rfPoll(f family, path int, addr, mask uint32, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if r.err != nil {
			return false
		}
		if r.rfRead(f, path, addr, mask) != 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
}

func (r *registers) rckOne(f family, path int) {
	rf5 := r.rfRead(f, path, rrRsv1, rfregMask)
	r.rfWrite(f, path, rrRsv1, rrRsv1Rst, 0)
	r.rfWrite(f, path, 0x00, rrModMask, rrModVRx)
	r.rfWrite(f, path, rrRckc, rfregMask, 0x00240)
	r.rfPoll(f, path, rrRcks, rrRckPollMask, 20*time.Millisecond)
	rckVal := r.rfRead(f, path, rrRckc, rrRckcCA)
	if f == family8852A {
		r.rfWrite(f, path, rrRckc, rfregMask, rckVal)
		r.rfWrite(f, path, rrRcko, rrRckoOff, 4)
		r.rfWrite(f, path, rrRfc, rrRfcCken, 1)
		r.rfWrite(f, path, rrRfc, rrRfcCken, 0)
	} else {
		r.rfWrite(f, path, rrRckc, rfregMask, rckVal)
	}
	r.rfWrite(f, path, rrRsv1, rfregMask, rf5)
}

func (r *registers) setRxDckA(path int, isAFE bool) {
	base := uint32(path << 13)
	ori := r.phyReadMask(rP0RxCk+base, 0xffffffff)
	if isAFE {
		r.phyWriteSet(rP0NrBw+base, bP0NrBwDbg)
		r.phyWriteSet(rP0RxCk+base, bP0RxCkOn)
		r.phyWriteMask(rP0RxCk+base, bP0RxCkVal, 3)
		r.phyWriteSet(rS0RxDc2+base, bS0RxDc2Men)
		r.phyWriteMask(rS0RxDc2+base, bS0RxDc2Avg, 3)
		r.phyWriteMask(rAnaparPw15, bAnaparPw15H, 3)
		r.phyWriteClr(rAnapar, bAnaparAdcClk)
		r.phyWriteClr(rAnapar, bAnaparFltrst)
		r.phyWriteSet(rAnapar, bAnaparFltrst)
		r.phyWriteMask(rAnapar, bAnaparCrxbb, 1)
	}
	r.rfWrite(family8852A, path, rrDck2, rrDck2Cycle, 0x3f)
	sel := uint32(0)
	if isAFE {
		sel = 1
	}
	r.rfWrite(family8852A, path, rrDck1, rrDck1Sel, sel)
	r.rfWrite(family8852A, path, rrDck, rrDckLv, 0)
	r.rfWrite(family8852A, path, rrDck, rrDckLv, 1)
	time.Sleep(600 * time.Microsecond)
	r.rfWrite(family8852A, path, rrDck, rrDckLv, 0)
	if isAFE {
		r.phyWriteClr(rP0NrBw+base, bP0NrBwDbg)
		r.phyWriteMask(rP0RxCk+base, 0xffffffff, ori)
	}
}

func (r *registers) rxDck(f family) {
	for path := 0; path < 2; path++ {
		rf5 := r.rfRead(f, path, rrRsv1, rfregMask)
		dckTune := r.rfRead(f, path, rrDck, rrDckFine)
		r.rfWrite(f, path, rrRsv1, rrRsv1Rst, 0)
		r.rfWrite(f, path, rrDck, rrDckFine, 0)
		r.rfWrite(f, path, 0x00, rrModMask, rrModVRx)
		if f == family8852A {
			r.setRxDckA(path, true)
		} else {
			r.rfWrite(f, path, rrDck1, rrDck1Clr, 0)
			r.rfWrite(f, path, rrDck, rrDckLv, 0)
			r.rfWrite(f, path, rrDck, rrDckLv, 1)
			time.Sleep(time.Millisecond)
		}
		r.rfWrite(f, path, rrDck, rrDckFine, dckTune)
		r.rfWrite(f, path, rrRsv1, rfregMask, rf5)
	}
}

func (r *registers) calibrateInit(f family) error {
	for path := 0; path < 2; path++ {
		r.rckOne(f, path)
	}
	r.rxDck(f)
	return r.err
}

func (r *registers) calibrateChannel(f family) error {
	r.rxDck(f)
	return r.err
}
