// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"encoding/binary"
	"time"
)

type setting struct{ mask, value uint32 }

func (r *registers) settings(reg uint32, width int, clear, set uint32, fs ...setting) {
	for _, f := range fs {
		clear |= f.mask
		set |= field(f.mask, f.value)
	}
	r.update(reg, width, clear, set)
}

func (r *registers) pageQuotas(wde, pleMin, pleMax []uint32) {
	quota := func(reg, lo, hi uint32) {
		r.write(reg, 4, field(B_BE_QTA_MIN_SIZE_MASK, lo)|field(B_BE_QTA_MAX_SIZE_MASK, hi))
	}
	for i, q := range wde {
		quota(R_BE_WDE_QTA0_CFG+uint32(4*i), q, q)
	}
	for i, min := range pleMin {
		quota(R_BE_PLE_QTA0_CFG+uint32(4*i), min, pleMax[i])
	}
}

func (r *registers) queueMemory(operating bool) {
	wde := [5]uint32{0, EXT_WDE_MIN_QT_WCPU, 0, 0, 0}
	min, max := downloadQuota[:], downloadQuota[:]
	wpages, wstart := uint32(WDE_SIZE3_LNK_PGE_NUM), uint32(WDE_SIZE3_SRT_OFST/DLE_BOUND_UNIT)
	ppages, pstart, psize := uint32(PLE_SIZE3_LNK_PGE_NUM), uint32(PLE_SIZE3_SRT_OFST/DLE_BOUND_UNIT), uint32(S_AX_PLE_PAGE_SEL_128)
	if operating {
		wde = [5]uint32{operatingWDE[0], operatingWDE[1], 0, operatingWDE[2], operatingWDE[3]}
		min, max = operatingPLEMin[:], operatingPLEMax[:]
		wpages, wstart = WDE_SIZE8_LNK_PGE_NUM, WDE_SIZE8_SRT_OFST/DLE_BOUND_UNIT
		ppages, pstart, psize = PLE_SIZE7_LNK_PGE_NUM, PLE_SIZE7_SRT_OFST/DLE_BOUND_UNIT, S_AX_PLE_PAGE_SEL_256
	}
	r.clear(R_BE_DMAC_FUNC_EN, B_BE_DLE_WDE_EN|B_BE_DLE_PLE_EN)
	r.set(R_BE_DMAC_CLK_EN, B_BE_DLE_WDE_CLK_EN|B_BE_DLE_PLE_CLK_EN)
	r.settings(R_BE_WDE_PKTBUF_CFG, 4, 0, 0,
		setting{B_BE_WDE_PAGE_SEL_MASK, S_AX_WDE_PAGE_SEL_64},
		setting{B_BE_WDE_START_BOUND_MASK, wstart},
		setting{B_BE_WDE_FREE_PAGE_NUM_MASK, wpages},
	)
	r.settings(R_BE_PLE_PKTBUF_CFG, 4, 0, 0,
		setting{B_BE_PLE_PAGE_SEL_MASK, psize},
		setting{B_BE_PLE_START_BOUND_MASK, pstart},
		setting{B_BE_PLE_FREE_PAGE_NUM_MASK, ppages},
	)
	r.pageQuotas(wde[:], min, max)
	r.set(R_BE_DMAC_FUNC_EN, B_BE_DLE_WDE_EN|B_BE_DLE_PLE_EN)
	r.poll(R_AX_WDE_INI_STATUS, 4, WDE_MGN_INI_RDY, WDE_MGN_INI_RDY, time.Microsecond, 2*time.Millisecond)
	r.poll(R_AX_PLE_INI_STATUS, 4, PLE_MGN_INI_RDY, PLE_MGN_INI_RDY, time.Microsecond, 2*time.Millisecond)
}

func (r *registers) operatingFlowControl() {
	r.clear(R_BE_HCI_FC_CTRL, B_BE_HCI_FC_EN|B_BE_HCI_FC_CH12_EN)
	for i, q := range hostChannels[:RTW89_DMA_H2C] {
		r.write(R_BE_CH0_PAGE_CTRL+uint32(4*i), 4, field(B_AX_MIN_PG_MASK, q[0])|field(B_AX_MAX_PG_MASK, q[1])|field(B_AX_GRP, q[2]))
	}
	r.write(R_BE_PUB_PAGE_CTRL1, 4, field(B_AX_PUBPG_G0_MASK, hostPages[0])|field(B_AX_PUBPG_G1_MASK, hostPages[1]))
	r.write(R_BE_WP_PAGE_CTRL2, 4, field(B_AX_WP_THRD_MASK, hostPages[3]))
	r.write(R_BE_CH_PAGE_CTRL, 4, field(B_BE_PREC_PAGE_CH011_V1_MASK, precedence[0])|field(B_BE_PREC_PAGE_CH12_V1_MASK, precedence[1]))
	r.write(R_BE_PUB_PAGE_CTRL2, 4, field(B_BE_PUBPG_ALL_MASK, hostPages[2]))
	r.write(R_BE_WP_PAGE_CTRL1, 4, field(B_BE_PREC_PAGE_WP_CH07_MASK, precedence[2])|field(B_BE_PREC_PAGE_WP_CH811_MASK, precedence[3]))
	r.settings(R_BE_HCI_FC_CTRL, 4, 0, 0,
		setting{B_BE_HCI_FC_MODE_MASK, RTW89_HCIFC_STF},
		setting{B_BE_HCI_FC_WD_FULL_COND_MASK, precedence[4]},
		setting{B_BE_HCI_FC_CH12_FULL_COND_MASK, precedence[5]},
		setting{B_BE_HCI_FC_WP_CH07_FULL_COND_MASK, precedence[6]},
		setting{B_BE_HCI_FC_WP_CH811_FULL_COND_MASK, precedence[7]},
	)
	r.set(R_BE_HCI_FC_CTRL, B_BE_HCI_FC_EN|B_BE_HCI_FC_CH12_EN)
	r.wait(10 * time.Microsecond)
}

func (r *registers) initDMAC() {
	r.queueMemory(true)
	r.operatingFlowControl()
	r.update(R_BE_SS_CTRL, 1, 0, B_BE_SS_EN)
	r.poll(R_BE_SS_CTRL, 4, B_BE_SS_INIT_DONE, B_BE_SS_INIT_DONE, time.Microsecond, TRXCFG_WAIT_CNT*time.Microsecond)
	r.set(R_BE_SS_CTRL, B_BE_WARM_INIT)
	r.clear(R_BE_SS_CTRL, B_BE_BAND_TRIG_EN|B_BE_BAND1_TRIG_EN)
	r.set(R_BE_MPDU_PROC, B_BE_APPEND_FCS)
	r.write(R_BE_CUT_AMSDU_CTRL, 4, TRXCFG_MPDU_PROC_CUT_CTRL|B_BE_CA_CHK_ADDRCAM_EN)
	r.set(R_BE_HDR_SHCUT_SETTING, B_BE_TX_HW_SEQ_EN|B_BE_TX_HW_ACK_POLICY_EN|B_BE_TX_MAC_MPDU_PROC_EN)
	r.write(R_BE_RX_HDRTRNS, 4, TRXCFG_MPDU_PROC_RX_HDR_CONV|B_BE_HC_ADDR_HIT_EN)
	r.settings(R_BE_DISP_FWD_WLAN_0, 4, 0, 0,
		setting{B_BE_FWD_WLAN_CPU_TYPE_0_DATA_MASK, 1},
		setting{B_BE_FWD_WLAN_CPU_TYPE_0_MNG_MASK, 1},
		setting{B_BE_FWD_WLAN_CPU_TYPE_0_CTL_MASK, 1},
		setting{B_BE_FWD_WLAN_CPU_TYPE_1_MASK, 1},
	)
	r.set(R_BE_SEC_ENG_CTRL, B_BE_CLK_EN_CGCMP|B_BE_CLK_EN_WAPI|B_BE_CLK_EN_WEP_TKIP|B_BE_SEC_TX_ENC|B_BE_SEC_RX_DEC|
		B_BE_MC_DEC|B_BE_BC_DEC|B_BE_BMC_MGNT_DEC|B_BE_UC_MGNT_DEC|B_BE_SEC_PRE_ENQUE_TX)
	r.set(R_BE_SEC_MPDU_PROC, B_BE_APPEND_ICV|B_BE_APPEND_MIC)
	r.settings(R_BE_TXPKTCTL_MPDUINFO_CFG, 4, 0, B_BE_MPDUINFO_FEN,
		setting{B_BE_MPDUINFO_PKTID_MASK, PLE_SIZE7_LNK_PGE_NUM},
		setting{B_BE_MPDUINFO_B1_BADDR_MASK, MPDU_INFO_B1_OFST},
	)
	saved := r.read(R_BE_MLO_INIT_CTL, 4)
	r.write(R_BE_MLO_INIT_CTL, 4, saved|B_BE_MLO_TABLE_REINIT)
	r.write(R_BE_MLO_INIT_CTL, 4, saved&^B_BE_MLO_TABLE_REINIT)
	r.poll(R_BE_MLO_INIT_CTL, 4, B_BE_MLO_TABLE_INIT_DONE, B_BE_MLO_TABLE_INIT_DONE, time.Microsecond, time.Millisecond)
	r.set(R_BE_SS_CTRL, B_BE_MLO_HW_CHGLINK_EN)
	r.set(R_BE_CMAC_SHARE_ACQCHK_CFG_0, B_BE_R_MACID_ACQ_CHK_EN)
}

func (r *registers) receiverFilters(off uint32) {
	for _, reg := range [...]uint32{R_BE_MGNT_FLTR, R_BE_CTRL_FLTR, R_BE_DATA_FLTR} {
		r.write(reg+off, 4, RX_FLTR_FRAME_ACCEPT_BE)
	}
	r.write(R_BE_RX_FLTR_OPT+off, 4, B_BE_A_BC_CAM_MATCH|B_BE_A_UC_CAM_MATCH|B_BE_A_MC|B_BE_A_BC|B_BE_A_A1_MATCH|
		B_BE_SNIFFER_MODE|field(B_BE_UID_FILTER_MASK, 15))
	r.write(R_BE_PLCP_HDR_FLTR+off, 2, B_BE_HE_SIGB_CRC_CHK|B_BE_VHT_MU_SIGB_CRC_CHK|B_BE_VHT_SU_SIGB_CRC_CHK|
		B_BE_SIGA_CRC_CHK|B_BE_LSIG_PARITY_CHK_EN|B_BE_CCK_SIG_CHK|B_BE_CCK_CRC_CHK)
}

func (r *registers) initCMAC(band uint32, cut byte) {
	off := band * RTW89_MAC_BE_BAND_REG_OFFSET
	r.write(R_BE_HE_CTN_CHK_CCA_NAV+off, 4, B_BE_HE_CTN_CHK_CCA_P20|B_BE_HE_CTN_CHK_EDCCA_P20|B_BE_HE_CTN_CHK_CCA_BITMAP|
		B_BE_HE_CTN_CHK_EDCCA_BITMAP|B_BE_HE_CTN_CHK_NO_GNT_WL|B_BE_HE_CTN_CHK_BASIC_NAV|B_BE_HE_CTN_CHK_INTRA_NAV|
		B_BE_HE_CTN_CHK_TX_NAV)
	r.write(R_BE_HE_SIFS_CHK_CCA_NAV+off, 4, B_BE_HE_SIFS_CHK_EDCCA_P20|B_BE_HE_SIFS_CHK_EDCCA_BITMAP|B_BE_HE_SIFS_CHK_NO_GNT_WL)
	r.write(R_BE_TB_CHK_CCA_NAV+off, 4, B_BE_TB_CHK_EDCCA_BITMAP|B_BE_TB_CHK_NO_GNT_WL|B_BE_TB_CHK_BASIC_NAV)
	r.clear(R_BE_CCA_CFG_0+off, B_BE_NO_GNT_WL_EN)
	r.settings(R_BE_EDCA_BCNQ_PARAM+off, 4, 0, 0, setting{B_BE_BCNQ_CW_MASK, 0x32}, setting{B_BE_BCNQ_AIFS_MASK, BCN_IFS_25US})
	cam := uint32(B_BE_ADDR_CAM_EN)
	if band == 0 {
		cam |= B_BE_ADDR_CAM_CLR
	}
	r.settings(R_BE_ADDR_CAM_CTRL+off, 4, 0, cam, setting{B_BE_ADDR_CAM_RANGE_MASK, ADDR_CAM_SERCH_RANGE})
	r.poll(R_BE_ADDR_CAM_CTRL+off, 2, B_BE_ADDR_CAM_CLR, 0, time.Microsecond, TRXCFG_WAIT_CNT*time.Microsecond)
	r.receiverFilters(off)
	r.settings(R_BE_WMAC_NAV_CTL+off, 4, B_BE_WMAC_PLCP_UP_NAV_EN, B_BE_WMAC_TF_UP_NAV_EN|B_BE_WMAC_NAV_UPPER_EN,
		setting{B_BE_WMAC_NAV_UPPER_MASK, NAV_25MS},
	)
	r.clear(R_BE_SPECIAL_TX_SETTING+off, B_BE_BMC_NAV_PROTECT)
	r.set(R_BE_TRXPTCL_RESP_0+off, B_BE_WMAC_MBA_DUR_FORCE)
	r.update(R_BE_RX_SR_CTRL+off, 1, B_BE_SR_EN|B_BE_SR_CTRL_PLCP_EN, 0)
	r.update(R_BE_BSSID_SRC_CTRL+off, 1, 0, B_BE_PLCP_SRC_EN)
	r.clear(R_BE_TB_PPDU_CTRL+off, B_BE_QOSNULL_UPD_MUEDCA_EN)
	r.settings(R_BE_WMTX_TCR_BE_4+off, 4, 0, 0,
		setting{B_BE_EHT_HE_PPDU_4XLTF_ZLD_USTIMER_MASK, 18},
		setting{B_BE_EHT_HE_PPDU_2XLTF_ZLD_USTIMER_MASK, 14},
	)
	r.settings(R_BE_MAC_LOOPBACK+off, 4, B_BE_MACLBK_EN, 0, setting{B_BE_MACLBK_PLCP_DLY_MASK, S_BE_MACLBK_PLCP_DLY_DEF})
	r.set(R_BE_CMAC_FUNC_EN+off, B_BE_PHYINTF_EN)
	r.settings(R_BE_TRXPTCL_RESP_0+off, 4, 0, 0,
		setting{B_BE_WMAC_SPEC_SIFS_CCK_MASK, WMAC_SPEC_SIFS_CCK},
		setting{B_BE_WMAC_SPEC_SIFS_OFDM_MASK, WMAC_SPEC_SIFS_OFDM_1115E},
	)
	r.clear(R_BE_WMAC_ACK_BA_RESP_LEGACY+off, B_BE_ACK_BA_RESP_LEGACY_CHK_EDCCA)
	r.clear(R_BE_WMAC_ACK_BA_RESP_HE+off, B_BE_ACK_BA_RESP_HE_CHK_EDCCA)
	r.clear(R_BE_WMAC_ACK_BA_RESP_EHT_LEG_PUNC+off, B_BE_ACK_BA_EHT_LEG_PUNC_CHK_EDCCA)
	r.set(R_BE_RXTRIG_TEST_USER_2+off, B_BE_RXTRIG_FCSCHK_EN)
	r.clear(R_BE_TRXPTCL_RESP_1+off, ^uint32(B_BE_FTM_RRSR_RATE_EN_MASK|B_BE_WMAC_RESP_DOPPLEB_BE_EN|B_BE_WMAC_RESP_DCM_EN|
		B_BE_WMAC_RESP_REF_RATE_MASK)|B_BE_WMAC_RESP_REF_RATE_SEL)
	r.clear(R_BE_PTCL_RRSR1+off, ^uint32(B_BE_RRSR_RATE_EN_MASK|B_BE_RRSR_CCK_MASK|B_BE_RSC_MASK))
	r.clear(R_BE_PTCL_RRSR0+off, ^uint32(B_BE_RRSR_OFDM_MASK|B_BE_RRSR_HT_MASK|B_BE_RRSR_VHT_MASK|B_BE_RRSR_HE_MASK))
	if cut == CHIP_CAV {
		r.settings(R_BE_PTCL_RRSR1+off, 4, 0, 0, setting{B_BE_RSC_MASK, 1})
	}
	if band == 0 {
		r.settings(R_BE_RESPBA_CAM_CTRL, 4, 0, 0, setting{B_BE_BACAM_RST_MASK, S_BE_BACAM_RST_ALL})
		r.poll(R_BE_RESPBA_CAM_CTRL, 4, B_BE_BACAM_RST_MASK, field(B_BE_BACAM_RST_MASK, S_BE_BACAM_RST_DONE), time.Microsecond, time.Millisecond)
	}
	r.settings(R_BE_DLK_PROTECT_CTL+off, 2, 0, B_BE_RX_DLK_RST_EN,
		setting{B_BE_RX_DLK_DATA_TIME_MASK, TRXCFG_RMAC_DATA_TO},
		setting{B_BE_RX_DLK_CCA_TIME_MASK, TRXCFG_RMAC_CCA_TO},
	)
	maxLen := min(min(operatingPLEMin[6], PLD_RLS_MAX_PG)*RTW89_PLE_PG_256, RX_SPEC_MAX_LEN) / RX_MAX_LEN_UNIT
	r.settings(R_BE_RX_FLTR_OPT+off, 4, 0, 0, setting{B_BE_RX_MPDU_MAX_LEN_MASK, maxLen})
	r.update(R_BE_PLCP_HDR_FLTR+off, 1, B_BE_VHT_SU_SIGB_CRC_CHK, 0)
	r.update(R_BE_RCR+off, 2, 0, B_BE_BUSY_CHKSN)
	r.update(R_BE_RX_PLCP_EXT_OPTION_1+off, 2, 0, B_BE_PLCP_SU_PSDU_LEN_SRC)
	start := uint32(PLE_SIZE7_LNK_PGE_NUM) + reservedPages[0]
	if band == 1 {
		start += reservedPages[1]
	}
	r.settings(R_BE_RESP_CSI_RESERVED_PAGE+off, 4, 0, 0,
		setting{B_BE_CSI_RESERVED_START_PAGE_MASK, start},
		setting{B_BE_CSI_RESERVED_PAGE_NUM_MASK, reservedPages[1+band] + 1},
	)
	subbands := [2][4]uint32{{S_BE_TXSB_20M_8, S_BE_TXSB_40M_4, S_BE_TXSB_80M_2, S_BE_TXSB_160M_1}, {S_BE_TXSB_20M_2, S_BE_TXSB_40M_1, S_BE_TXSB_80M_0, S_BE_TXSB_160M_0}}
	row := subbands[band]
	r.settings(R_BE_TX_SUB_BAND_VALUE+off, 4, 0, 0,
		setting{B_BE_TXSB_20M_MASK, row[0]},
		setting{B_BE_TXSB_40M_MASK, row[1]},
		setting{B_BE_TXSB_80M_MASK, row[2]},
		setting{B_BE_TXSB_160M_MASK, row[3]},
	)
	r.update(R_BE_PTCL_COMMON_SETTING_0+off, 1, B_BE_PTCL_TRIGGER_SS_EN_0|B_BE_PTCL_TRIGGER_SS_EN_1|
		B_BE_PTCL_TRIGGER_SS_EN_UL, B_BE_CMAC_TX_MODE_0|B_BE_CMAC_TX_MODE_1)
	r.settings(R_BE_AMPDU_AGG_LIMIT+off, 4, 0, 0, setting{B_BE_AMPDU_MAX_TIME_MASK, AMPDU_MAX_TIME})
	r.settings(R_BE_RX_CTRL_1+off, 4, 0, 0,
		setting{B_BE_RXDMA_TXRPT_QUEUE_ID_SW_MASK, WLCPU_RXCH2_QID},
		setting{B_BE_RXDMA_F2PCMDRPT_QUEUE_ID_SW_MASK, WLCPU_RXCH2_QID},
	)
}

func (r *registers) bandOne(cut byte) {
	r.poll(R_BE_PTCL_TX_CTN_SEL, 1, B_BE_PTCL_BUSY, 0, 30*time.Microsecond, 66*time.Millisecond)
	wde := [...]uint32{operatingWDE[0], operatingWDE[1], 0, operatingWDE[2], operatingWDE[3]}
	r.pageQuotas(wde[:], operatingPLEMin[:], operatingPLEMax[:])
	for _, id := range [...]uint32{PLE_QTAID_B0_TXPL, PLE_QTAID_CMAC0_RX} {
		r.settings(R_BE_PLE_BUFMGN_CTL, 4, 0, 0, setting{B_BE_PLE_AVAL_UPD_QTAID_MASK, id})
		r.set(R_BE_PLE_BUFMGN_CTL, B_BE_PLE_AVAL_UPD_REQ)
		r.poll(R_BE_PLE_BUFMGN_CTL, 4, B_BE_PLE_AVAL_UPD_REQ, 0, time.Microsecond, 2*time.Millisecond)
	}
	r.settings(R_BE_TXPKTCTL_B1_PRELD_CFG1, 4, 0, 0,
		setting{B_BE_B0_PRELD_NXT_TXENDWIN_MASK, PRELD_NEXT_WND},
		setting{B_BE_B0_PRELD_NXT_RSVMINSZ_MASK, PRELD_NEXT_MIN_SIZE},
	)
	r.settings(R_BE_TXPKTCTL_B1_PRELD_CFG0, 4, 0, B_BE_B0_PRELD_FEN,
		setting{B_BE_B0_PRELD_CAM_G0ENTNUM_MASK, PRELD_B1_ACQ_ENT_NUM_8922A},
		setting{B_BE_B0_PRELD_CAM_G1ENTNUM_MASK, PRELD_MISCQ_ENT_NUM_8922A},
		setting{B_BE_B0_PRELD_USEMAXSZ_MASK, PRELD_B1_ENT_NUM * PRELD_AMSDU_SIZE},
	)
	r.set(R_BE_CK_EN+RTW89_MAC_BE_BAND_REG_OFFSET, B_BE_CK_EN_SET)
	r.set(R_BE_CMAC_FUNC_EN+RTW89_MAC_BE_BAND_REG_OFFSET, B_BE_CMAC_FUNC_EN_SET)
	r.initCMAC(1, cut)
	r.set(R_BE_FEN_RST_ENABLE, B_BE_FEN_BB1PLAT_RSTB|B_BE_FEN_BB1_IP_RSTN)
	r.interruptMasks(RTW89_MAC_BE_BAND_REG_OFFSET, cmacInterrupts[:])
}

func (r *registers) interruptMasks(offset uint32, entries [][3]uint32) {
	for _, q := range entries {
		r.update(q[0]+offset, 4, q[1], q[2])
	}
}

func (h *firmwareCommands) initMAC(cut byte) {
	r := h.r
	r.update(R_BE_FEN_RST_ENABLE, 1, 0, B_BE_FEN_BBPLAT_RSTB|B_BE_FEN_BB_IP_RSTN)
	r.write(R_BE_DMAC_SYS_CR32B, 4, 0x7ff97ff9)
	r.set(R_BE_CK_EN, B_BE_CK_EN_SET)
	r.set(R_BE_CMAC_FUNC_EN, B_BE_CMAC_FUNC_EN_SET)
	r.initDMAC()
	r.initCMAC(0, cut)
	r.bandOne(cut)
	h.send(H2C_CAT_MAC, H2C_CL_MAC_MEDIA_RPT, H2C_FUNC_NOTIFY_DBCC, H2C_HDR_DONE_ACK, binary.LittleEndian.AppendUint32(nil, RTW89_H2C_NOTIFY_DBCC_EN))
	r.interruptMasks(0, dmacInterrupts[:])
	r.interruptMasks(0, cmacInterrupts[:])
	r.write(R_BE_DMAC_ERR_IMR, 4, DMAC_ERR_IMR_EN&^B_BE_DMAC_NOTX_ERR_INT_EN)
	r.write(R_BE_CMAC_ERR_IMR, 4, CMAC0_ERR_IMR_EN)
	r.write(R_BE_CMAC_ERR_IMR_C1, 4, CMAC1_ERR_IMR_EN)
	r.settings(R_BE_WDRLS_CFG, 4, 0, 0, setting{B_BE_WDRLS_MODE_MASK, RTW89_RPR_MODE_STF})
	r.settings(R_BE_RLSRPT0_CFG0, 4, 0, 0, setting{B_BE_RLSRPT0_QID_MASK, WDRLS_DEST_QID_STF})
	r.settings(R_BE_RLSRPT0_CFG1, 4, 0, 0,
		setting{B_BE_RLSRPT0_FLTR_MAP_MASK, S_BE_WDRLS_FLTR_TXOK | S_BE_WDRLS_FLTR_RTYLMT | S_BE_WDRLS_FLTR_LIFTIM | S_BE_WDRLS_FLTR_MACID},
		setting{B_BE_RLSRPT0_AGGNUM_MASK, 30},
		setting{B_BE_RLSRPT0_TO_MASK, 255},
	)
	r.clear(R_BE_RSP_CHK_SIG, B_BE_RSP_STATIC_RTS_CHK_SERV_BW_EN)
	for band := range uint32(2) {
		val := field(RTW89_H2C_BA_CAM_INIT_USERS_MASK, 1) |
			field(RTW89_H2C_BA_CAM_INIT_OFFSET_MASK, band*BACAM_1024BMP_OCC_ENTRY) | field(RTW89_H2C_BA_CAM_INIT_BAND_SEL, band)
		h.send(H2C_CAT_MAC, H2C_CL_BA_CAM, H2C_FUNC_MAC_BA_CAM_INIT, H2C_HDR_DONE_ACK, binary.LittleEndian.AppendUint32(nil, val))
	}
	r.write(R_BE_RXAGG_0_V1, 4, B_BE_RXAGG_0_EN|field(B_BE_RXAGG_0_NUM_TH, 255)|field(B_BE_RXAGG_0_TIME_32US_TH, 32)|field(B_BE_RXAGG_0_BUF_SZ_1K, 20))
	r.write(R_BE_RXAGG_1_V1, 4, 0x1f)
	h.send(H2C_CAT_MAC, H2C_CL_MAC_FW_OFLD, H2C_FUNC_OFLD_CFG, H2C_HDR_DONE_ACK, []byte{9, 0, 0, 0, 0x5e, 0, 0, 0})
}
