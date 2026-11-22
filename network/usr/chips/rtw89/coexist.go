// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import "encoding/binary"

func words(data ...uint32) []byte {
	buf := make([]byte, 0, len(data)*4)
	for _, v := range data {
		buf = binary.LittleEndian.AppendUint32(buf, v)
	}
	return buf
}

func (s *radioState) coexistHardware() {
	r := s.commands.r
	shared := s.factory.RFE%2 != 0 || s.cut == CHIP_CAV
	for path := range 2 {
		r.rfWrite(path, RR_LUTWE, RFREG_MASK, B_LUTWEN)
		for _, p := range [...]regPair{{BTC_BT_SS_GROUP, BTC_TRX_MASK_SS}, {BTC_BT_RX_GROUP, BTC_TRX_MASK_RX}, {BTC_BT_TX_GROUP, BTC_TRX_MASK_TX}} {
			if p.addr == BTC_BT_TX_GROUP && shared && path == 1 {
				p.value = BTC_TRX_MASK_TX_BTG
			}
			r.rfWrite(path, RR_LUTWA, RFREG_MASK, p.addr)
			r.rfWrite(path, RR_LUTWD0, RFREG_MASK, p.value)
		}
		r.rfWrite(path, RR_LUTWE, RFREG_MASK, 0)
	}
	r.write(R_BTC_COEX_WL_REQ_BE, 4, B_BTC_RSP_ACK_HI|B_BTC_TX_BCN_HI|B_BTC_TX_TRI_HI|B_BTC_TX_NULL_HI)
	r.write(R_BE_BT_BREAK_TABLE, 4, BTC_BREAK_PARAM)
	r.write(R_BTC_ZB_COEX_TBL_0, 4, BTC_ZB_COEX_TBL_VAL)
	r.write(R_BTC_ZB_COEX_TBL_1, 4, BTC_ZB_COEX_TBL_VAL)
	r.write(R_BTC_ZB_BREAK_TBL, 4, BTC_ZB_BREAK_TBL_VAL)
}

func (s *radioState) scoreboard(bits uint32) {
	r := s.commands.r
	v := (r.read(R_BE_SCOREBOARD, 4) & B_MAC_AX_SB_FW_MASK) >> 24
	v = (v &^ B_MAC_AX_BTGS1_NOTIFY) | MAC_AX_NOTIFY_TP_MAJOR
	r.write(R_BE_SCOREBOARD, 4, B_AX_TOGGLE|bits&B_MAC_AX_SB_DRV_MASK|(v&0x7f)<<24)
}

func (h *firmwareCommands) btc(fn byte, ack bool, b []byte) {
	h.send(H2C_CAT_OUTSRC, H2C_CL_OUTSRC_BTC, fn, H2C_HDR_DONE_ACK*flag(ack), b)
}

func appendSlot(b []byte, duration, kind, mask uint32) []byte {
	b = binary.LittleEndian.AppendUint16(b, uint16(duration))
	b = binary.LittleEndian.AppendUint16(b, uint16(kind))
	return binary.LittleEndian.AppendUint32(b, mask)
}

func (s *radioState) coexistInit() {
	h := &s.commands
	r := h.r
	s.coexistHardware()
	r.clear(R_BE_PWR_RATE_CTRL, B_BE_FORCE_PWR_BY_RATE_EN|B_BE_FORCE_PWR_BY_RATE_VAL)
	r.clear(R_BE_PWR_REG_CTRL, B_BE_PWR_BT_EN)
	r.clear(R_BE_PWR_COEX_CTRL, B_BE_PWR_BT_VAL)
	regs := []byte{2, 7, byte(len(coexRegisters))}
	for _, reg := range coexRegisters {
		regs = appendSlot(regs, reg[0], reg[1], reg[2])
	}
	h.btc(BTF_SET_MREG_TABLE, true, regs)
	h.btc(BTF_SET_REPORT_EN, true, []byte{0, 8, 4, 4, 0, 0, 0})
	slots := []byte{1, 7, byte(len(coexSlots))}
	for _, v := range coexSlots {
		slots = appendSlot(slots, v[0], v[2], v[1])
	}
	h.btc(BTF_SET_SLOT_TABLE, true, slots)
	// Version 7 describes both the module and the physical WLAN/BT antenna sharing.
	init := []byte{0, 7, 24, 6, 0, 1, 0, 0, 0, 0, 0, s.factory.RFE, s.cut, 0, 1, 0, 0, 0, 0, 0, 2, 10, 0, 0, 1, 0, 0}
	if s.cut <= 1 {
		init[16] = 1 << 2 // BTC_WA_HFP_ZB, early silicon Bluetooth arbitration workaround.
	}
	if s.cut != CHIP_CAV && s.factory.RFE%2 == 0 {
		init[14], init[19], init[20] = 0, 1, 3
	}
	h.btc(BTF_SET_DRV_INFO, false, init)
	h.btc(BTF_SET_DRV_INFO, false, []byte{6, 7, 4, 0, 1, 0, 0})
	r.write(R_BE_BT_PLT, 2, B_BE_TX_PLT_GNT_WL|B_BE_RX_PLT_GNT_WL|B_BE_PLT_EN)
	h.btc(BTF_SET_CX_POLICY, true, appendSlot([]byte{1, 7, 9, 0}, 100, 0, 0xe5555555))
	h.btc(BTF_SET_DRV_INFO, false, append([]byte{1, 8, 164}, make([]byte, 164)...))
	s.scoreboard(BTC_WSCB_INIT)
	h.btc(BTF_SET_DRV_INFO, false, []byte{7, 1, 20, 0, 0, 0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 1, 1, 1, 1, 0, 0, 0, 0})
}

func (s *radioState) monitorRole() {
	r, h := s.commands.r, &s.commands
	s.coexistHardware()
	h.send(H2C_CAT_MAC, 0, 0, 0, words(0x204, 0, 0))
	r.monitorPort()
	var pause [64]uint32
	pause[4], pause[12] = 1, 1
	h.send(H2C_CAT_MAC, H2C_CL_MAC_FW_OFLD, H2C_FUNC_MAC_MACID_PAUSE_SLEEP, H2C_HDR_REC_ACK, words(pause[:]...))
	h.send(H2C_CAT_MAC, H2C_CL_MAC_MEDIA_RPT, H2C_FUNC_MAC_FWROLE_MAINTAIN, H2C_HDR_DONE_ACK, words(0xe000))
	h.send(H2C_CAT_MAC, H2C_CL_MAC_MEDIA_RPT, H2C_FUNC_MAC_JOININFO, H2C_HDR_DONE_ACK, words(0x1c000100, 0x2c1000, 0))
	// No-link monitor role. All station addresses are zero and the BSSID mask accepts every BSSID.
	var cam [15]uint32
	cam[1], cam[2], cam[9], cam[12], cam[13] = 0x200000, 1, 0x20000, 0x80000, 0xfd
	h.send(H2C_CAT_MAC, H2C_CL_MAC_ADDR_CAM_UPDATE, H2C_FUNC_MAC_ADDR_CAM_UPD, H2C_HDR_DONE_ACK, words(cam[:]...))
	h.send(H2C_CAT_MAC, H2C_CL_MAC_FR_EXCHG, H2C_FUNC_MAC_CCTLINFO_UD_G7, H2C_HDR_DONE_ACK, words(monitorCMAC[:]...))
	h.send(H2C_CAT_MAC, H2C_CL_MAC_FR_EXCHG, H2C_FUNC_MAC_DCTLINFO_UD_V2, 0, words(monitorDMAC[:]...))
	// Replace the off-slot entry and publish all slot assignments as version-7 TLVs.
	policy := []byte{0, 7, 8, 0, 0, 0, 0, 0, 0, 0, 1, 1, 7, 9}
	for i, slot := range coexSlots {
		if i == 0 {
			slot[1] = 0xe5555555
		}
		policy = appendSlot(append(policy, byte(i)), slot[0], slot[2], slot[1])
	}
	h.btc(BTF_SET_CX_POLICY, true, policy)
	s.scoreboard(BTC_WSCB_INIT)
	r.monitorFilters()
}
