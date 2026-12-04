// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"fmt"
	"math/bits"
	"time"
)

func field(mask, value uint32) uint32  { return value << bits.TrailingZeros32(mask) & mask }
func unpack(mask, value uint32) uint32 { return (value & mask) >> bits.TrailingZeros32(mask) }

func (r *registers) wait(d time.Duration) {
	if r.err != nil {
		return
	}
	select {
	case <-r.ctx.Done():
		r.err = r.ctx.Err()
	case <-time.After(d):
	}
}
func (r *registers) set(reg, mask uint32)   { r.update(reg, 4, 0, mask) }
func (r *registers) clear(reg, mask uint32) { r.update(reg, 4, mask, 0) }

func (r *registers) xtalWrite(addr, value, mask byte) {
	cmd := B_AX_WL_XTAL_SI_CMD_POLL | uint32(addr) | uint32(value)<<8 | uint32(mask)<<16
	r.write(R_AX_WLAN_XTAL_SI_CTRL, 4, cmd)
	r.poll(R_AX_WLAN_XTAL_SI_CTRL, 4, B_AX_WL_XTAL_SI_CMD_POLL, 0, 50*time.Microsecond, 50*time.Millisecond)
}

func (r *registers) bootHandoff() {
	if r.read(R_AX_GPIO_MUXCFG, 4)&B_AX_BOOT_MODE == 0 {
		return
	}
	r.clear(R_AX_SYS_PW_CTRL, B_AX_APFN_ONMAC)
	r.clear(R_AX_SYS_STATUS1, B_AX_AUTO_WLPON)
	r.clear(R_AX_GPIO_MUXCFG, B_AX_BOOT_MODE)
	r.clear(R_AX_RSV_CTRL, B_AX_R_DIS_PRST)
}

func (r *registers) resetPower() {
	r.update(R_BE_SYSON_FSM_MON, 4, ^uint32(WLAN_FSM_MASK), WLAN_FSM_SET)
	r.poll(R_BE_SYSON_FSM_MON, 4, WLAN_FSM_STATE_MASK, WLAN_FSM_IDLE, time.Millisecond, 2*time.Second)
	state := unpack(B_BE_WLMAC_PWR_STE_MASK, r.read(R_BE_IC_PWR_STATE, 4))
	if r.err != nil {
		return
	}
	if state > MAC_AX_MAC_LPS {
		r.err = fmt.Errorf("RTL8922AU unexpected WLAN power state %d", state)
		return
	}
	r.clear(R_BE_HCI_OPT_CTRL, B_BE_HAXIDMA_IO_EN)
	r.poll(R_BE_HCI_OPT_CTRL, 4, B_BE_HAXIDMA_IO_ST|B_BE_HAXIDMA_BACKUP_RESTORE_ST, 0, time.Millisecond, 2*time.Second)
	r.clear(R_BE_HCI_OPT_CTRL, B_BE_HCI_WLAN_IO_EN)
	r.poll(R_BE_HCI_OPT_CTRL, 4, B_BE_HCI_WLAN_IO_ST, 0, time.Millisecond, 2*time.Second)
	if state == MAC_AX_MAC_LPS {
		r.set(R_BE_WLLPS_CTRL, B_BE_FORCE_LEAVE_LPS)
		r.poll(R_BE_IC_PWR_STATE, 4, B_BE_WLMAC_PWR_STE_MASK, field(B_BE_WLMAC_PWR_STE_MASK, MAC_AX_MAC_ON), time.Millisecond, 2*time.Second)
	}
	if state != MAC_AX_MAC_OFF {
		r.set(R_BE_SYS_PW_CTRL, B_BE_EN_WLON)
		r.set(R_BE_SYS_PW_CTRL, B_BE_APFM_OFFMAC)
		r.poll(R_BE_SYS_PW_CTRL, 4, B_BE_APFM_OFFMAC, 0, time.Millisecond, 2*time.Second)
	}
	if state == MAC_AX_MAC_LPS {
		r.clear(R_BE_WLLPS_CTRL, B_BE_FORCE_LEAVE_LPS)
	}
	r.clear(R_BE_SYS_PW_CTRL, B_BE_EN_WLON)
	r.clear(R_BE_SYS_PW_CTRL, B_BE_APFM_SWLPS)
}

func (r *registers) powerOn(cut byte) {
	r.bootHandoff()
	r.resetPower()
	r.clear(R_BE_SYS_PW_CTRL, B_BE_AFSM_WLSUS_EN|B_BE_AFSM_PCIE_SUS_EN)
	r.set(R_BE_SYS_PW_CTRL, B_BE_DIS_WLBT_PDNSUSEN_SOPC)
	r.set(R_BE_WLLPS_CTRL, B_BE_DIS_WLBT_LPSEN_LOPC)
	r.clear(R_BE_SYS_PW_CTRL, B_BE_APDM_HPDN)
	r.clear(R_BE_SYS_PW_CTRL, B_BE_APFM_SWLPS)
	r.poll(R_BE_SYS_PW_CTRL, 4, B_BE_RDY_SYSPWR, B_BE_RDY_SYSPWR, time.Millisecond, 3*time.Second)
	r.set(R_BE_SYS_PW_CTRL, B_BE_EN_WLON)
	r.set(R_BE_WLRESUME_CTRL, B_BE_LPSROP_CMAC0|B_BE_LPSROP_CMAC1)
	r.set(R_BE_SYS_PW_CTRL, B_BE_APFN_ONMAC)
	r.poll(R_BE_SYS_PW_CTRL, 4, B_BE_APFN_ONMAC, 0, time.Millisecond, 3*time.Second)
	r.clear(R_BE_AFE_ON_CTRL1, B_BE_REG_CK_MON_CK960M_EN)
	r.update(R_BE_ANAPAR_POW_MAC, 1, 0, B_BE_POW_PC_LDO_PORT0|B_BE_POW_PC_LDO_PORT1)
	r.clear(R_BE_FEN_RST_ENABLE, B_BE_R_SYM_ISO_ADDA_P02PP|B_BE_R_SYM_ISO_ADDA_P12PP)
	r.update(R_BE_PLATFORM_ENABLE, 1, 0, B_BE_PLATFORM_EN)
	r.set(R_BE_HCI_OPT_CTRL, B_BE_HCI_WLAN_IO_EN)
	r.poll(R_BE_HCI_OPT_CTRL, 4, B_BE_HCI_WLAN_IO_ST, B_BE_HCI_WLAN_IO_ST, time.Millisecond, 3*time.Second)

	r.xtalWrite(XTAL_SI_PLL, 2, 2)
	r.xtalWrite(XTAL_SI_PLL, 1, 1)
	r.set(R_BE_SYS_ADIE_PAD_PWR_CTRL, B_BE_SYM_PADPDN_WL_RFC1_1P3)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0x40, 0x40)
	r.set(R_BE_SYS_ADIE_PAD_PWR_CTRL, B_BE_SYM_PADPDN_WL_RFC0_1P3)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0x20, 0x20)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 4, 4)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 8, 8)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 0x10)
	r.xtalWrite(XTAL_SI_WL_RFC_S0, 0xeb, 0xff)
	r.xtalWrite(XTAL_SI_WL_RFC_S1, 0xeb, 0xff)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 1, 1)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 2, 2)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 0x80)
	r.xtalWrite(XTAL_SI_XREF_RF1, 0, 0x40)
	r.xtalWrite(XTAL_SI_XREF_RF2, 0, 0x40)
	r.xtalWrite(XTAL_SI_PLL_1, 0x40, 0x60)
	r.xtalWrite(XTAL_SI_SRAM_CTRL, 0, XTAL_SI_SRAM_DIS)

	if cut != CHIP_CAV {
		r.set(R_BE_PMC_DBG_CTRL2, B_BE_SYSON_DIS_PMCR_BE_WRMSK)
		r.set(R_BE_SYS_ISO_CTRL, B_BE_ISO_EB2CORE)
		r.clear(R_BE_SYS_ISO_CTRL, B_BE_PWC_EV2EF_B)
		r.wait(time.Millisecond)
		r.clear(R_BE_SYS_ISO_CTRL, B_BE_PWC_EV2EF_S)
		r.clear(R_BE_PMC_DBG_CTRL2, B_BE_SYSON_DIS_PMCR_BE_WRMSK)
	}
	r.set(R_BE_DMAC_FUNC_EN, B_BE_MAC_FUNC_EN|B_BE_DMAC_FUNC_EN|B_BE_MPDU_PROC_EN|B_BE_WD_RLS_EN|
		B_BE_DLE_WDE_EN|B_BE_TXPKT_CTRL_EN|B_BE_STA_SCH_EN|B_BE_DLE_PLE_EN|B_BE_PKT_BUF_EN|
		B_BE_DMAC_TBL_EN|B_BE_PKT_IN_EN|B_BE_DLE_CPUIO_EN|B_BE_DISPATCHER_EN|B_BE_BBRPT_EN|
		B_BE_MAC_SEC_EN|B_BE_H_AXIDMA_EN|B_BE_DMAC_MLO_EN|B_BE_PLRLS_EN|B_BE_P_AXIDMA_EN|B_BE_DLE_DATACPUIO_EN)
	r.set(R_BE_CMAC_SHARE_FUNC_EN, B_BE_CMAC_SHARE_EN|B_BE_RESPBA_EN|B_BE_ADDRSRCH_EN|B_BE_BTCOEX_EN)
	r.set(R_BE_CMAC_FUNC_EN, B_BE_CMAC_FUNC_EN_SET&^B_BE_CMAC_CRPRT)
	r.set(R_BE_FEN_RST_ENABLE, B_BE_FEN_BB_IP_RSTN|B_BE_FEN_BBPLAT_RSTB)
}

func (r *registers) powerOff() {
	r.bootHandoff()
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0x10, 0x10)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 8)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 4)
	r.xtalWrite(XTAL_SI_WL_RFC_S0, 0xc6, 0xff)
	r.xtalWrite(XTAL_SI_WL_RFC_S1, 0xc6, 0xff)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0x80, 0x80)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 2)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 1)
	r.xtalWrite(XTAL_SI_PLL, 2, 0xff)
	r.xtalWrite(XTAL_SI_PLL, 0, 0xff)
	r.set(R_BE_FEN_RST_ENABLE, B_BE_R_SYM_ISO_ADDA_P02PP|B_BE_R_SYM_ISO_ADDA_P12PP)
	r.update(R_BE_ANAPAR_POW_MAC, 1, B_BE_POW_PC_LDO_PORT0|B_BE_POW_PC_LDO_PORT1, 0)
	r.set(R_BE_SYS_PW_CTRL, B_BE_EN_WLON)
	r.update(R_BE_FEN_RST_ENABLE, 1, B_BE_FEN_BB_IP_RSTN|B_BE_FEN_BBPLAT_RSTB, 0)
	r.clear(R_BE_SYS_ADIE_PAD_PWR_CTRL, B_BE_SYM_PADPDN_WL_RFC0_1P3)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 0x20)
	r.clear(R_BE_SYS_ADIE_PAD_PWR_CTRL, B_BE_SYM_PADPDN_WL_RFC1_1P3)
	r.xtalWrite(XTAL_SI_ANAPAR_WL, 0, 0x40)
	r.clear(R_BE_HCI_OPT_CTRL, B_BE_HCI_WLAN_IO_EN)
	r.poll(R_BE_HCI_OPT_CTRL, 4, B_BE_HCI_WLAN_IO_ST, 0, time.Millisecond, 3*time.Second)
	r.set(R_BE_SYS_PW_CTRL, B_BE_APFM_OFFMAC)
	r.poll(R_BE_SYS_PW_CTRL, 4, B_BE_APFM_OFFMAC, 0, time.Millisecond, 3*time.Second)
	r.clear(R_BE_SYS_PW_CTRL, B_BE_SOP_EASWR)
	r.clear(R_BE_SYS_PW_CTRL, B_BE_XTAL_OFF_A_DIE)
	r.update(R_BE_SYS_PW_CTRL, 4, B_BE_AFSM_PCIE_SUS_EN, B_BE_AFSM_WLSUS_EN)
	r.write(R_BE_UDM1, 4, 0)
	r.write(R_BE_SCOREBOARD+3, 1, MAC_AX_NOTIFY_PWR_MAJOR)
}
