// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

func (r *registers) phyStatus(phy int, monitor bool) {
	r.set(phyAddress(R_PLCP_HISTOGRAM, phy), B_STS_DIS_TRIG_BY_FAIL|B_STS_DIS_TRIG_BY_BRK)
	for i := 0; i < RTW89_PHYSTS_BITMAP_NUM; i++ {
		if i == RTW89_RSVD_9 {
			continue
		}
		page := i
		if i > RTW89_RSVD_9 {
			page--
		}
		reg := uint32(R_PHY_STS_BITMAP_START + page*4)
		if i == RTW89_EHT_PKT {
			reg = R_PHY_STS_BITMAP_EHT
		}
		var clear, set uint32
		switch i {
		case RTW89_HE_MU, RTW89_VHT_MU:
			set = IE13_DL_MU_DEF
			if monitor {
				set |= IE09_FTR_0 | IE10_FTR_PLCP_EXT
			}
		case RTW89_TRIG_BASE_PPDU:
			set = IE13_DL_MU_DEF | IE01_CMN_OFDM
		default:
			if i >= RTW89_CCK_PKT {
				clear = IE04_07_EXT_PATH
			}
			if i == RTW89_CCK_PKT {
				set |= IE01_CMN_OFDM
			}
			if i >= RTW89_HT_PKT {
				set |= IE20_DBG_OFDM
			}
		}
		if monitor && (i == RTW89_HE_PKT || i == RTW89_VHT_PKT) {
			set |= IE09_FTR_0
		}
		r.update(phyAddress(reg, phy), 4, clear, set)
	}
}

func (r *registers) receiverDefaults(f *Factory) {
	r.clear(phyAddress(R_EN_SND_WO_NDP, 0), B_EN_SND_WO_NDP)
	r.clear(phyAddress(R_EN_SND_WO_NDP_C1, 0), B_EN_SND_WO_NDP)
	for phy := range 2 {
		r.clear(R_BE_PWR_BOOST+uint32(phy)*RTW89_MAC_BE_BAND_REG_OFFSET, B_BE_PWR_CTRL_SEL)
	}
	r.mlo(true)
	cap := f.CrystalCap & B_AX_XTAL_SC_MASK
	r.xtalWrite(XTAL_SI_XTAL_SC_XO, cap, XTAL_SC_MASK)
	r.xtalWrite(XTAL_SI_XTAL_SC_XI, cap, XTAL_SC_MASK)
	r.bbField(0, R_CHINFO_SEG, B_CHINFO_SEG_LEN, 0)
	r.bbField(0, R_CHINFO_SEG, B_CHINFO_SEG, 15)
	r.bbField(0, R_CHINFO_DATA, B_CHINFO_DATA_BITMAP, 1)
	for phy := range 2 {
		for _, v := range [...]phyField{{R_CCX, B_CCX_EN_MSK, 1}, {R_CCX, B_CCX_TRIG_OPT_MSK, 1}, {R_CCX, B_MEASUREMENT_TRIG_MSK, 1}, {R_CCX, B_CCX_EDCCA_OPT_MSK_V1, 0}} {
			r.bbField(phy, v.reg, v.mask, v.value)
		}
		for i, reg := range ifsRegs {
			r.bbField(phy, reg, B_IFS_T_TH_LOW, ifsLow[i])
			r.bbField(phy, reg, B_IFS_T_TH_HIGH, ifsHigh[i])
		}
		r.bbField(phy, R_IFS_COUNTER, B_IFS_COLLECT_EN, 1)
		for _, reg := range ifsRegs {
			r.bbField(phy, reg, B_IFS_T_EN, 1)
		}
		r.phyStatus(phy, false)
		for _, v := range [...]phyField{
			{R_SEG0R_PD_V2, B_SEG0R_PD_LOWER_BOUND, 0}, {R_SEG0R_PD_V2, B_SEG0R_PD_SR_EN, 0},
			{R_BMODE_PDTH_EN_V2, B_BMODE_PDTH_LIMIT_EN, 0}, {R_BMODE_PDTH_V2, B_BMODE_PDTH_LOWER_BOUND, 0x82},
			{R_DCFO_OPT_BE, B_DCFO_OPT_EN_BE, 1}, {R_DCFO_WEIGHT_BE, B_DCFO_WEIGHT_MSK_BE, 8},
			{R_TX_COLLISION_T2R_ST_BE, B_TX_COLLISION_T2R_ST_BE_M, 0x29},
			{R_CHINFO_ELM_SRC, B_CHINFO_ELM_BITMAP, 0x40303}, {R_CHINFO_ELM_SRC, B_CHINFO_SRC, 0},
			{R_CHINFO_TYPE_SCAL, B_CHINFO_TYPE, 3}, {R_CHINFO_TYPE_SCAL, B_CHINFO_SCAL, 0},
		} {
			r.bbField(phy, v.reg, v.mask, v.value)
		}
	}
}

func (r *registers) radioCalibrationClocks() {
	r.synthPower(0, true)
	r.coefficients()
	r.xtalWrite(XTAL_SI_PLL_1, r.xtalRead(XTAL_SI_PLL_1)|0xf8, 0xff)
	r.xtalWrite(XTAL_SI_APBT, r.xtalRead(XTAL_SI_APBT)&^0x60, 0xff)
	r.xtalWrite(XTAL_SI_XTAL_PLL, r.xtalRead(XTAL_SI_XTAL_PLL)|0x38, 0xff)
}

func (r *registers) receiverPaths(f *Factory) {
	if f.TrimValid {
		for path, v := range f.PATrim {
			r.rfWrite(path, RR_BIASA, RR_BIASA_TXG_V1, uint32(v&15))
			r.rfWrite(path, RR_BIASA, RR_BIASA_TXA_V1, uint32(v>>4))
		}
		for path, v := range f.PADTrim {
			r.rfWrite(path, RR_BIASA, RR_BIASD_TXG_V1, uint32(v&15))
			r.rfWrite(path, RR_BIASA, RR_BIASD_TXA_V1, uint32(v>>4))
		}
	}
	var saved [2]uint32
	for phy := range 2 {
		saved[phy] = r.receiverEnabled(phy, true, true, false, 0)
	}
	for phy := range 2 {
		off := uint32(phy) * RTW89_MAC_BE_BAND_REG_OFFSET
		r.bbField(phy, R_MAC_SEL, B_MAC_SEL, 0)
		for _, p := range commonPath {
			r.write(p[0]+off, 4, p[1])
		}
		r.bbField(phy, R_ANT_CHBW, B_ANT_RX_SG0, 0)
		r.bbField(phy, R_ANT_CHBW, B_ANT_RX_SG0, 3)
		r.bbField(phy, R_FC0INV_SBW, B_RX_1RCCA, 3)
		nss := uint32(f.RXNSS - 1)
		for _, v := range [...]phyField{{R_BRK_R, B_HTMCS_LMT, nss}, {R_BRK_R, B_VHTMCS_LMT, nss}, {R_BRK_HE, B_N_USR_MAX, HE_N_USER_MAX_8922A},
			{R_BRK_HE, B_NSS_MAX, nss}, {R_BRK_HE, B_TB_NSS_MAX, nss}, {R_BRK_EHT, B_RXEHT_NSS_MAX, nss},
			{R_BRK_RXEHT, B_RXEHTTB_NSS_MAX, nss}, {R_BRK_RXEHT, B_RXEHT_N_USER_MAX, HE_N_USER_MAX_8922A}} {
			r.bbField(phy, v.reg, v.mask, v.value)
		}
		r.tssiReset(phy, true)
	}
	for phy := range 2 {
		r.receiverEnabled(phy, true, true, true, saved[phy])
		off := uint32(phy) * RTW89_MAC_BE_BAND_REG_OFFSET
		r.ppdu(phy, true)
		r.settings(R_BE_RCR+off, 4, B_BE_HDR_CNV_SZ_MASK, 0, setting{B_BE_PHY_RPT_SZ_MASK, MAC_AX_PHY_RPT_SIZE_8})
		r.set(R_BE_DRV_INFO_OPTION+off, B_BE_DRV_INFO_PHYRPT_EN)
		r.settings(R_BE_AGG_LEN_HT_0+off, 2, 0, 0, setting{B_AX_RTS_TXTIME_TH_MASK, RTS_TXTIME_TH}, setting{B_AX_RTS_LEN_TH_MASK, RTS_LEN_TH})
	}
}

func (r *registers) monitorPort() {
	r.clear(R_BE_PORT_CFG_P0, B_AX_TXBCN_RPT_EN|B_AX_RXBCN_RPT_EN|B_AX_NET_TYPE_MASK|B_AX_TBTT_PROHIB_EN|
		B_AX_BRK_SETUP|B_AX_RX_BSSID_FIT_EN|B_AX_TSF_UDT_EN|B_AX_BCNTX_EN)
	r.settings(R_BE_BCN_SPACE_CFG_P0, 4, 0, 0, setting{B_AX_BCN_SPACE_MASK, BCN_INTERVAL})
	r.write(R_BE_P0MB_HGQ_WINDOW_CFG_0, 1, 0)
	r.update(R_BE_WMTX_MOREDATA_TSFT_STMP_CTL, 1, 0, B_AX_UPD_HGQMD|B_AX_UPD_TIMIE)
	r.update(R_BE_DTIM_CTRL_P0, 2, B_AX_DTIM_NUM_MASK, 0)
	r.clear(R_BE_MBSSID_DROP_0, field(B_AX_PORT_DROP_4_0_MASK, 1)|1)
	r.settings(R_BE_TBTT_PROHIB_P0, 4, 0, 0, setting{B_AX_TBTT_SETUP_MASK, BCN_SETUP_DEF}, setting{B_AX_TBTT_HOLD_MASK, BCN_HOLD_DEF})
	r.settings(R_BE_BCN_AREA_P0, 4, 0, 0, setting{B_AX_BCN_MSK_AREA_MASK, BCN_MASK_DEF})
	r.settings(R_BE_TBTTERLYINT_CFG_P0, 2, 0, 0, setting{B_AX_TBTTERLY_MASK, TBTT_ERLY_DEF})
	r.settings(R_BE_TBTT_AGG_P0, 2, 0, 0, setting{B_AX_TBTT_AGG_NUM_MASK, TBTT_AGG_DEF})
	r.clear(R_BE_PTCL_BSS_COLOR_0, B_AX_BSS_COLOR_PORT_0_MASK)
	r.clear(R_BE_MBSSID_CTRL, B_AX_P0MB_ALL_MASK)
	r.set(R_BE_PORT_CFG_P0, B_AX_PORT_FUNC_EN)
	r.settings(R_BE_BCNERLYINT_CFG_P0, 4, 0, 0, setting{B_AX_BCNERLY_MASK, BCN_ERLY_DEF})
	r.clear(R_BE_BCN_PSR_RPT_P0, B_AX_BCAID_P0_MASK)
}

func (r *registers) monitorFilters() {
	for phy := range 2 {
		reg := R_BE_RX_FLTR_OPT + uint32(phy)*RTW89_MAC_BE_BAND_REG_OFFSET
		r.update(reg, 4, B_BE_RX_FLTR_CFG_MASK, DEFAULT_MON_RX_FLTR&B_BE_RX_FLTR_CFG_MASK)
		r.phyStatus(phy, true)
	}
}
