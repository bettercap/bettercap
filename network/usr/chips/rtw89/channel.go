// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"fmt"
	"slices"
	"time"
)

var channels = [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 36, 40, 44, 48, 149, 153, 157, 161, 165, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144}

type channel20 struct {
	number, frequency, index, rf18 uint32
	gainBand                       int
}

func channelFor(n int) (channel20, error) {
	if !slices.Contains(channels[:], n) {
		return channel20{}, fmt.Errorf("RTL8922AU unsupported 20 MHz channel %d", n)
	}
	ch := channel20{number: uint32(n), rf18: field(RR_CFGCH_CH, uint32(n))}
	if n <= 14 {
		ch.frequency = uint32(2407 + 5*n)
		if n == 14 {
			ch.frequency = 2484
		}
		ch.index = uint32(n)
		return ch, nil
	}
	ch.frequency = uint32(5000 + 5*n)
	ch.rf18 |= field(RR_CFGCH_BAND1, CFGCH_BAND1_5G) | field(RR_CFGCH_BAND0, CFGCH_BAND0_5G)
	ch.gainBand = 1
	if n >= 149 {
		ch.gainBand = 3
	} else if n >= 100 {
		ch.gainBand = 2
	}
	for i := RTW89_CH_BASE_IDX_5G_LAST; i >= RTW89_CH_BASE_IDX_5G_FIRST; i-- {
		base := channelBases[i]
		if ch.number >= base {
			ch.index = field(RTW89_CH_BASE_IDX_MASK, uint32(i)) | ((ch.number-base)>>1)&RTW89_CH_OFFSET_MASK
			break
		}
	}
	return ch, nil
}

func flag(on bool) uint32 {
	if on {
		return 1
	}
	return 0
}

func (r *registers) macChannel(phy int, ch channel20) {
	off := uint32(phy) * RTW89_MAC_BE_BAND_REG_OFFSET
	r.settings(R_BE_WMAC_RFMOD+off, 1, 0, 0, setting{B_BE_WMAC_RFMOD_MASK, BE_WMAC_RFMOD_20M})
	r.write(R_BE_TX_SUB_BAND_VALUE+off, 4, field(B_BE_PRI20_BITMAP_MASK, 1))
	mask := uint32(B_BE_BAND_MODE)
	if ch.gainBand != 0 {
		mask = B_BE_CHECK_CCK_EN | B_BE_RTS_LIMIT_IN_OFDM6
	}
	r.update(R_BE_TXRATE_CHK+off, 1, B_BE_BAND_MODE|B_BE_CHECK_CCK_EN|B_BE_RTS_LIMIT_IN_OFDM6, 0)
	r.update(R_BE_TXRATE_CHK+off, 1, 0, mask)
	r.settings(R_BE_PREBKF_CFG_1+off, 4, 0, 0, setting{B_BE_SIFS_MACTXEN_T1_MASK, 0x3f})
	r.settings(R_BE_MUEDCA_EN+off, 4, 0, 0, setting{B_BE_SIFS_MACTXEN_TB_T1_MASK, 0x3e})
}

func (r *registers) tssiReset(phy int, split bool) {
	for path, reg := range powerReset {
		if split && phy != path {
			continue
		}
		r.bbField(0, reg, B_TXPWR_RST, 0)
		r.bbField(0, reg, B_TXPWR_RST, 1)
	}
}

func (s *radioState) bbChannel(phy int, ch channel20, split bool) {
	r := s.commands.r
	cck := ch.gainBand == 0
	if cck && ch.number < 14 {
		r.bbField(phy, R_BK_FC0INV, B_BK_FC0INV, barkerThreshold[ch.number-1])
		r.bbField(phy, R_CCK_FC0INV, B_CCK_FC0INV, cckThreshold[ch.number-1])
	}
	for path := range 2 {
		r.signalGain(phy, path, ch.gainBand, &s.gain[ch.gainBand][path])
	}
	for _, reg := range bandSelect {
		r.bbField(phy, reg, 1<<26, flag(cck))
	}
	for path := range 2 {
		r.gainOffset(&s.factory, path, ch.gainBand)
	}
	r.bbField(phy, R_FC0, B_FC0, ch.frequency)
	r.bbField(phy, R_FC0INV_SBW, B_FC0_INV, ((1<<18)+ch.frequency/2)/ch.frequency)
	if cck {
		coeff := cckOther[:]
		if ch.number == 14 {
			coeff = cck14[:]
		}
		for i, v := range coeff {
			r.bbField(phy, R_PCOEFF01+uint32(i)*4, B_PCOEFF, v)
		}
	}
	r.bbField(phy, R_MAC_PIN_SEL, B_CH_IDX_SEG0, ch.index)
	for _, f := range [...]phyField{{R_ANT_CHBW, B_CHBW_BW, 0}, {R_FC0INV_SBW, B_SMALLBW, 0}, {R_ANT_CHBW, B_CHBW_PRICH, 0},
		{R_DAC_CLK, B_DAC_CLK, 1}, {R_GAIN_MAP0, B_GAIN_MAP0_EN, 0}, {R_GAIN_MAP1, B_GAIN_MAP1_EN, 0}, {R_FC0, B_BW40_2XFFT, 0},
		{R_RXCCA_BE1, B_RXCCA_BE1_DIS, flag(!cck)}, {R_UPD_CLK_ADC, B_ENABLE_CCK, flag(cck)}, {R_PD_ARBITER_OFF, B_PD_ARBITER_OFF, flag(!cck)},
		{R_S0S1_CSI_WGT, B_S0S1_CSI_WGT_EN, 0},
	} {
		r.bbField(phy, f.reg, f.mask, f.value)
	}
	for _, path := range notches {
		for _, reg := range path {
			r.bbField(phy, reg, B_NBI_NOTCH_EN, 0)
		}
	}
	r.bbField(phy, R_RSTB_ASYNC, B_RSTB_ASYNC_ALL, 1)
	r.tssiReset(phy, split)
}

func (r *registers) synthPower(phy int, split bool) {
	for path := range 2 {
		power := uint32(0)
		if split || phy == path {
			power = 0xf
		}
		r.rfWrite(path, RR_POW, RR_POW_SYN_V1, power)
	}
}

const channelMask = RR_CFGCH_BAND1 | RR_CFGCH_BAND0 | RR_CFGCH_BW_V2 | RR_CFGCH_CH

func (r *registers) rfChannel(phy int, ch channel20, split bool) {
	for path := range 2 {
		if split && phy != path {
			continue
		}
		for _, reg := range [...]uint32{RR_CFGCH, RR_CFGCH_V1} {
			r.rfWrite(path, reg, channelMask, ch.rf18) // channelMask includes bit zero
		}
	}
}

func (r *registers) synthReadback(ch channel20) {
	for path := range 2 {
		for _, reg := range [...]uint32{RR_CFGCH, RR_CFGCH_V1} {
			value := r.rfRead(path, reg)
			if r.err == nil && value&channelMask != ch.rf18 {
				r.err = fmt.Errorf("RTL8922AU channel %d: RF path %d register %#x reads %#x (want %#x)", ch.number, path, reg, value&channelMask, ch.rf18)
				return
			}
		}
	}
}

func (r *registers) coefficients() {
	for i, coef := range [...]uint32{R_COEF_SEL, R_COEF_SEL_C1} {
		cfir := [...]uint32{R_CFIR_LUT, R_CFIR_LUT_C1}[i]
		r.bbField(0, coef, B_COEF_SEL_EN, 1)
		r.bbField(0, coef, B_COEF_SEL_IQC_V1, 0)
		r.bbField(0, coef, B_COEF_SEL_MDPD_V1, 0)
		r.rfWrite(i, RR_MODOPT, RR_TXG_SEL, 4)
		sel := r.read(phyAddress(coef, 0), 4)
		r.bbField(0, cfir, B_CFIR_LUT_G3, sel&1)
		r.bbField(0, cfir, B_CFIR_LUT_G5, (sel>>1)&1)
	}
}

func (r *registers) mlo(split bool) {
	r.bbField(0, R_DBCC, B_DBCC_EN, flag(split))
	r.bbField(0, R_DBCC_FA, B_DBCC_FA, flag(!split))
	for path := range uint32(2) {
		r.bbField(0, R_AFEDAC0+0x100*path, B_AFEDAC0, 0xe)
		r.bbField(0, R_AFEDAC1+0x100*path, B_AFEDAC1, 7)
	}
	params := []uint32{0x6180, 0xbbab, 0xaba9, 0xeba9, 0xeaa9}
	if split {
		params = []uint32{0x6180, 0x7bab, 0x3bab, 0x3aab}
	}
	for _, v := range params {
		r.bbField(0, R_EMLSR, B_EMLSR_PARM, v)
	}
}

func (r *registers) preChannel(phy int, split bool) {
	r.bbField(0, R_DBCC, B_DBCC_EN, 0)
	params := []uint32{0x6180, 0xbbab, 0xaba9, 0xeba9, 0xeaa9}
	if phy == 1 {
		params = []uint32{0xbbab, 0xafff, 0xefff, 0xeeff}
	}
	for _, v := range params {
		r.bbField(0, R_EMLSR, B_EMLSR_PARM, v)
	}
	r.synthPower(phy, split)
}

func (r *registers) postChannel(phy int, ch channel20, split bool) {
	for path, base := range [...]uint32{R_BE_LTPC_T0_PATH0, R_BE_LTPC_T0_PATH1} {
		if split && phy != path {
			continue
		}
		coeff := &comp5G
		if ch.gainBand == 0 {
			coeff = &comp2GA
			if path == 1 {
				coeff = &comp2GB
			}
		}
		row := 1 - int(flag(split))
		for i, v := range coeff[row] {
			r.write(CR_BASE_BE+base+uint32(i*4), 4, v)
		}
	}
	r.mlo(split)
	r.synthPower(0, split)
	r.coefficients()
}

func (r *registers) ppdu(phy int, on bool) {
	addr := R_BE_PPDU_STAT + uint32(phy)*RTW89_MAC_BE_BAND_REG_OFFSET
	if !on {
		r.clear(addr, B_BE_PPDU_STAT_RPT_EN)
		return
	}
	r.settings(R_BE_HW_PPDU_STATUS, 4, 0, 0, setting{B_BE_FWD_PPDU_STAT_MASK, 3})
	r.write(addr, 4, PPDU_STAT_RPT_VAL)
}

// Pause both the host scheduler and the ADC while the channel registers change.
func (r *registers) receiverEnabled(phy int, split, cck, on bool, saved uint32) uint32 {
	sched := R_BE_CTN_DRV_TXEN + uint32(phy)*RTW89_MAC_BE_BAND_REG_OFFSET
	if !on {
		saved = r.read(sched, 4)
		r.clear(sched, B_BE_CTN_TXEN_ALL_MASK)
	}
	r.ppdu(phy, on)
	adc := func() {
		for path := range 2 {
			if split && phy != path {
				continue
			}
			m := uint32(1<<path) << 24
			r.update(phyAddress(R_ADC_FIFO_V1, 0), 4, m, m*flag(!on))
		}
	}
	if on {
		adc()
	}
	for _, off := range [...]uint32{0, 0x100} {
		r.bbField(phy, R_DFS_EN+off, B_DFS_EN, flag(on))
	}
	for path, reg := range tssiPower {
		if split && phy != path {
			continue
		}
		r.bbField(0, reg, B_TSSI_CONT_EN, flag(!on))
	}
	if on {
		r.bbField(phy, R_RSTB_ASYNC, B_RSTB_ASYNC_ALL, 1)
		if cck {
			r.bbField(phy, R_RXCCA_BE1, B_RXCCA_BE1_DIS, 0)
		}
		r.bbField(phy, R_PD_CTRL, B_PD_HIT_DIS, 0)
		r.update(sched, 4, B_BE_CTN_TXEN_ALL_MASK, saved&B_BE_CTN_TXEN_ALL_MASK)
	} else {
		adc()
		r.bbField(phy, R_RXCCA_BE1, B_RXCCA_BE1_DIS, 1)
		r.bbField(phy, R_PD_CTRL, B_PD_HIT_DIS, 1)
		r.wait(time.Microsecond)
		r.bbField(phy, R_RSTB_ASYNC, B_RSTB_ASYNC_ALL, 0)
	}
	return saved
}

func (s *radioState) tunePHY(ch channel20, phy int, split bool) {
	r := s.commands.r
	r.preChannel(phy, split)
	saved := r.receiverEnabled(phy, split, ch.gainBand == 0, false, 0)
	r.macChannel(phy, ch)
	s.bbChannel(phy, ch, split)
	r.rfChannel(phy, ch, split)
	r.receiverEnabled(phy, split, ch.gainBand == 0, true, saved)
	r.postChannel(phy, ch, split)
}
