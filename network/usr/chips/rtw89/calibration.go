// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"fmt"
	"time"
)

func (s *radioState) notifyCalibration(rx *stream, phy int, ch channel20, split bool) {
	mode := uint32(MLO_2_PLUS_0_1RF)
	if split {
		mode = MLO_1_PLUS_1_1RF
	}
	band := flag(ch.gainBand != 0)
	var settings [21]uint32
	for _, i := range [...]int{0, 3, 13, 14} {
		settings[i] = ch.number
	}
	for _, i := range [...]int{6, 9, 15, 16} {
		settings[i] = band
	}
	settings[12], settings[17], settings[18] = mode, uint32(phy), flag(split)
	rx.await(&s.commands, H2C_FUNC_RFK_PRE_NOTIFY, words(settings[:]...), 20*time.Millisecond)
	s.commands.send(H2C_CAT_OUTSRC, H2C_CL_OUTSRC_RF_FW_NOTIFY, H2C_FUNC_OUTSRC_RF_MCC_INFO, 0,
		words(ch.rf18, ch.rf18, 0, 0, 0, 0, ch.rf18, ch.rf18, mode))
}

func (s *radioState) coldCalibration(rx *stream) {
	for phy := range 2 {
		s.notifyCalibration(rx, phy, channel20{}, true)
		rx.await(&s.commands, H2C_FUNC_RFK_DACK_OFFLOAD, []byte{3, byte(phy), 0}, 232*time.Millisecond)
		rx.await(&s.commands, H2C_FUNC_RFK_RXDCK_OFFLOAD, []byte{9, byte(phy), 0, 3, 0, 0, 0, 0, 0}, 512*time.Millisecond)
	}
}

func (s *radioState) calibrateChannel(rx *stream, ch channel20, split bool) {
	r := s.commands.r
	if r.err != nil {
		return
	}
	// The shared RF front end must be available before starting IQ calibration.
	r.poll(R_BE_SCOREBOARD, 4, BTC_BSCB_RFK_RUN|BTC_BSCB_RFK_REQ, 0, 40*time.Microsecond, 100*time.Millisecond)
	s.scoreboard(BTC_WSCB_INIT | BTC_WSCB_WLRFK)
	saved := r.read(R_BE_CTN_DRV_TXEN, 4)
	r.clear(R_BE_CTN_DRV_TXEN, B_BE_CTN_TXEN_ALL_MASK)
	for path := range 2 {
		deadline := time.Now().Add(5 * time.Millisecond)
		for r.err == nil && unpack(RR_MOD_MASK, r.rfRead(path, RR_MOD)) == 2 {
			if time.Now().After(deadline) {
				r.err = fmt.Errorf("RTL8922AU RF path %d stayed busy", path)
				break
			}
			r.wait(2 * time.Microsecond)
		}
	}
	s.notifyCalibration(rx, 0, ch, split)
	band := byte(flag(ch.gainBand != 0))
	paths := byte(RF_AB)
	if split {
		paths = 1
	}
	rx.await(&s.commands, H2C_FUNC_RFK_IQK_OFFLOAD, []byte{8, 0, 0, paths, band, 0, byte(ch.number), s.cut}, 336*time.Millisecond)
	rx.await(&s.commands, H2C_FUNC_RFK_RXDCK_OFFLOAD, []byte{9, 0, 0, 3, band, 0, byte(ch.number), 0, 1}, 128*time.Millisecond)
	r.update(R_BE_CTN_DRV_TXEN, 4, B_BE_CTN_TXEN_ALL_MASK, saved&B_BE_CTN_TXEN_ALL_MASK)
	s.scoreboard(BTC_WSCB_INIT)
}

func (s *radioState) tune(rx *stream, ch channel20, last *channel20, scan bool) error {
	r := s.commands.r
	full := !scan || last == nil || (last.gainBand == 0) != (ch.gainBand == 0)
	if full {
		s.commands.btc(BTF_SET_CX_POLICY, true, []byte{0, 7, 8, 0, 0, 0, 0, 0, 0, 0, 0})
		s.tunePHY(ch, 0, false)
		s.calibrateChannel(rx, ch, false)
		s.tunePHY(ch, 1, false)
	}
	s.tunePHY(ch, 0, true)
	if full {
		s.calibrateChannel(rx, ch, true)
	}
	s.tunePHY(ch, 1, true)
	r.synthReadback(ch)
	return r.err
}

// The C2H mailbox has a fixed PHY capability reply for each part. Read the
// reports before the first power-down so later startup sees the same board.
func (r *registers) phyCapability(part byte) [4]uint32 {
	var reply [4]uint32
	r.clear(R_BE_WL_BT_PWR_CTRL, B_BE_BT_DISN_EN)
	r.poll(R_BE_IC_PWR_STATE, 4, B_BE_WHOLE_SYS_PWR_STE_MASK, field(B_BE_WHOLE_SYS_PWR_STE_MASK, MAC_AX_SYS_ACT), 50*time.Microsecond, 5*time.Millisecond)
	r.poll(R_BE_H2CREG_CTRL, 1, 0xff, 0, time.Millisecond, 5*time.Millisecond)
	request := field(RTW89_H2CREG_HDR_FUNC_MASK, RTW89_FWCMD_H2CREG_FUNC_GET_FEATURE) | field(RTW89_H2CREG_HDR_LEN_MASK, 1) | field(RTW89_H2CREG_GET_FEATURE_PART_NUM, uint32(part))
	r.write(R_BE_H2CREG_DATA0, 4, request)
	for i := uint32(1); i < 4; i++ {
		r.write(R_BE_H2CREG_DATA0+i*4, 4, 0)
	}
	count := uint32(part + 1)
	r.update(R_BE_MAILBOX_COUNTER, 1, B_MAILBOX_H2C_CNT_MASK, field(B_MAILBOX_H2C_CNT_MASK, count))
	r.write(R_BE_H2CREG_CTRL, 1, B_BE_H2CREG_TRIGGER)
	r.poll(R_BE_C2HREG_CTRL, 1, 1, 1, time.Microsecond, RTW89_C2H_TIMEOUT_USB*time.Microsecond)
	for i := range reply {
		reply[i] = r.read(R_BE_C2HREG_DATA0+uint32(i)*4, 4)
	}
	r.write(R_BE_C2HREG_CTRL, 1, 0)
	r.update(R_BE_MAILBOX_COUNTER, 1, B_MAILBOX_C2H_CNT_MASK, field(B_MAILBOX_C2H_CNT_MASK, count))
	r.set(R_BE_WL_BT_PWR_CTRL, B_BE_BT_DISN_EN)
	want := uint32(RTW89_FWCMD_C2HREG_FUNC_PHY_CAP)
	if part != 0 {
		want = RTW89_FWCMD_C2HREG_FUNC_PHY_CAP_PART1
	}
	if v := reply[0] & RTW89_C2HREG_HDR_FUNC_MASK; r.err == nil && v != want {
		r.err = fmt.Errorf("RTL8922AU PHY capability %d: reply %#x, want %#x", part, v, want)
	}
	return reply
}
