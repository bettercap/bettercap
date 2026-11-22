package ar9271

import "encoding/binary"

// The factory map stores up to five spur offsets in tenths of a MHz above 2300 MHz.
func (p *phy) mitigateSpur(freq int) {
	p.change(ar_phy_force_clken_cck, ar_phy_force_clken_cck_mrc_mux, 0)
	for i := 0; i < 5; i++ {
		raw := binary.LittleEndian.Uint16(p.board.eeprom[100+4*i:])
		if raw == ar_no_spur {
			return
		}
		delta := int(raw)/10 + ar_base_freq_2ghz - freq
		if delta <= -ar_spur_feeq_bound_ht20 || delta >= ar_spur_feeq_bound_ht20 {
			continue
		}
		p.change(ar_phy_timing_ctrl4_0, 0, ar_phy_timing_ctrl4_enable_spur_rssi|ar_phy_timing_ctrl4_enable_spur_filter|
			ar_phy_timing_ctrl4_enable_chan_mask|ar_phy_timing_ctrl4_enable_pilot_mask)
		p.write(ar_phy_spur_reg, ar_phy_spur_reg_mask_rate_cntl|ar_phy_spur_reg_enable_mask_ppm|
			ar_phy_spur_reg_mask_rate_select|ar_phy_spur_reg_enable_vit_spur_rssi|
			packed(ar_phy_spur_reg_spur_rssi_thresh, spur_rssi_thresh))
		p.write(ar_phy_timing11, ar_phy_timing11_use_spur_in_agc|
			packed(ar_phy_timing11_spur_freq_sd, uint32(delta*2048/44))|
			packed(ar_phy_timing11_spur_delta_phase, uint32(delta*524288/10)))
		p.write(ar_phy_sfcorr_ext, 0)
		p.spurMasks(delta * 320)
		return
	}
}

func (p *phy) spurMasks(bin int) {
	pilot := [...]uint32{ar_phy_timing7, ar_phy_timing8, ar_phy_pilot_mask_01_30, ar_phy_pilot_mask_31_60}
	channel := [...]uint32{ar_phy_timing9, ar_phy_timing10, ar_phy_channel_mask_01_30, ar_phy_channel_mask_31_60}
	subcarrier := -6000
	var regs []setting
	for i, reg := range pilot {
		var mask uint32
		for bit := 0; bit < 30; bit++ {
			if subcarrier > bin-100 && subcarrier < bin+100 {
				mask |= 1 << bit
			}
			subcarrier += 100
		}
		if i == 1 {
			subcarrier += 100
		} // skip the DC carrier
		regs = append(regs, setting{reg, mask}, setting{channel[i], mask})
	}
	// The negative Viterbi mask has an irregular hardware bit mapping.
	masks := [...]struct {
		reg, mirror uint32
		indices     []int
	}{
		{ar_phy_bin_mask_1, ar_phy_vit_mask2_m_46_61, []int{-46, -47, -48, -49, -50, -51, -52, -53, -54, -55, -56, -57, -58, -59, -60, -61}},
		{ar_phy_bin_mask_2, ar_phy_mask2_m_31_45, []int{-31, -32, -33, -34, -35, -36, -37, -48, -39, -40, -41, -42, -43, -44, -45}},
		{ar_phy_bin_mask_3, ar_phy_mask2_m_16_30, []int{-16, -16, -18, -18, -20, -20, -22, -22, -24, -24, -25, -26, -27, -28, -29, -30}},
		{ar_phy_mask_ctl, ar_phy_mask2_m_00_15, []int{0, -1, -2, -3, -4, -5, -6, -7, -8, -9, -10, -11, -12, -13, -14, -15}},
		{ar_phy_bin_mask2_1, ar_phy_mask2_p_15_01, []int{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}},
		{ar_phy_bin_mask2_2, ar_phy_mask2_p_30_16, []int{30, 29, 28, 27, 26, 25, 24, 23, 22, 21, 20, 19, 18, 17, 16}},
		{ar_phy_bin_mask2_3, ar_phy_mask2_p_45_31, []int{45, 44, 43, 42, 41, 40, 39, 38, 37, 36, 35, 34, 33, 32, 31}},
		{ar_phy_bin_mask2_4, ar_phy_mask2_p_61_45, []int{61, 60, 59, 58, 57, 56, 55, 54, 53, 52, 51, 50, 49, 48, 47, 46}},
	}
	for _, m := range masks {
		var mask uint32
		for _, idx := range m.indices {
			mask <<= 2
			// The target mask routes DC into the positive bank, which starts at one.
			if idx != 0 && idx*100 > bin-75 && idx*100 < bin+75 {
				mask |= 1
			}
		}
		regs = append(regs, setting{m.reg, mask}, setting{m.mirror, mask})
	}
	p.writes(regs...)
}
