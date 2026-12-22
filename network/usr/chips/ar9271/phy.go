package ar9271

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// A PHY program is a sequence of ordered register operations. A failed step
// stops subsequent I/O and preserves the original USB or hardware error.
type phy struct {
	c     *control
	ctx   context.Context
	board *Board
	err   error
}

func (p *phy) read(reg uint32) uint32 {
	if p.err != nil {
		return 0
	}
	var val uint32
	val, p.err = p.c.reg(p.ctx, reg)
	return val
}

func (p *phy) writes(regs ...setting) {
	if p.err != nil {
		return
	}
	p.err = p.c.set(p.ctx, regs...)
}

func (p *phy) write(reg, val uint32) { p.writes(setting{reg, val}) }

func (p *phy) change(reg, clear, set uint32) {
	if p.err != nil {
		return
	}
	if p.board.FirmwareMinor < 4 {
		p.write(reg, p.read(reg)&^clear|set)
		return
	}
	var b [12]byte
	be.PutUint32(b[:], reg)
	be.PutUint32(b[4:], set)
	be.PutUint32(b[8:], clear)
	_, p.err = p.c.command(p.ctx, wmi_reg_rmw_cmdid, b[:])
}

func packed(mask, value uint32) uint32       { return (value << bits.TrailingZeros32(mask)) & mask }
func (p *phy) field(reg, mask, value uint32) { p.change(reg, mask, packed(mask, value)) }

func (p *phy) wait(reg, mask, value uint32) {
	if p.err == nil {
		_, p.err = p.c.waitReg(p.ctx, reg, mask, value)
	}
}

func (p *phy) pll() {
	p.write(ar_rtc_pll_control, packed(ar_rtc_9160_pll_refdiv, 5)|packed(ar_rtc_9160_pll_div, 0x2c))
	time.Sleep(500 * time.Microsecond)
	p.write(ar9271_core_clock, ar9271_core_clock_val)
	time.Sleep(100 * time.Microsecond)
	p.write(ar_rtc_sleep_clk, ar_rtc_force_derived_clk)
}

func (p *phy) checkRadioRevision() {
	p.write(ar_phy_base, 7)
	probe := []setting{{ar_phy_base + 0x36*4, 0x7058}}
	for range 8 {
		probe = append(probe, setting{ar_phy_base + 0x20*4, 0x10000})
	}
	p.writes(probe...)
	nib := bits.Reverse8(byte(p.read(ar_phy_base+256*4) >> 24))
	rev := nib<<4 | nib>>4
	switch rev & ar_radio_srev_major {
	case 0, ar_rad5133_srev_major, ar_rad5122_srev_major, ar_rad2133_srev_major, ar_rad2122_srev_major:
	default:
		if p.err == nil {
			p.err = fmt.Errorf("AR9271 unknown radio revision %#02x", rev)
		}
	}
}

func (p *phy) initTables() {
	p.writes(setting{ar_phy_base, 7}, setting{ar_phy_adc_serial_ctl, ar_phy_sel_external_radio}, setting{ar_phy_adc_serial_ctl, ar_phy_sel_internal_addac})
	p.writes(mode20[:]...)
	if p.board.GainType == ar5416_eep_txgain_high_power {
		p.writes(highGain[:]...)
	} else {
		p.writes(normalGain[:]...)
	}
	p.writes(commonInit[:]...)
	p.change(ar_diag_sw, 0, ar_diag_rx_dis|ar_diag_rx_abort)
	p.change(ar_pcu_misc_mode2, ar_adhoc_mcast_keyid_enable, ar_pcu_misc_mode2_cfp_ignore)
	turbo := p.read(ar_phy_turbo) & ar_phy_fc_enable_dac_fifo
	p.writes(setting{ar_phy_turbo, turbo | ar_phy_fc_ht_en | ar_phy_fc_short_gi_40 | ar_phy_fc_single_ht_ltf1 | ar_phy_fc_walsh},
		setting{ar_2040_mode, 0}, setting{ar_gtxto, 25 << ar_gtxto_timeout_limit_s}, setting{ar_cst, 15 << ar_cst_timeout_limit_s},
		setting{ar_phy_rx_chainmask, uint32(p.board.RXMask)}, setting{ar_phy_cal_chainmask, uint32(p.board.RXMask)},
		setting{ar_selfgen_mask, uint32(p.board.TXMask)}, setting{ar_phy_mode, ar_phy_mode_dynamic})
}

func synthControl(freq int) uint32 { return 0x30000000 | uint32(freq*65536/chansel_div) }

func (p *phy) tune(freq int) {
	control := p.read(ar_phy_synth_control)
	japan := uint32(0)
	if freq == 2484 {
		japan = ar_phy_cck_tx_ctrl_japan
	}
	p.change(ar_phy_cck_tx_ctrl, ar_phy_cck_tx_ctrl_japan, japan)
	p.write(ar_phy_synth_control, control&0xc0000000|synthControl(freq))
}

// The coefficient representation has a 15-bit mantissa and a signed 4-bit exponent.
func slope(coef uint32) (uint32, uint32) {
	shift := bits.Len32(coef) - 15
	mantissa := (coef + (1 << (shift - 1))) >> shift
	return mantissa, uint32(coef_scale_s - shift - 16)
}

func (p *phy) deltaSlope(freq int) {
	coef := uint32(0x64000000 / freq)
	man, exp := slope(coef)
	p.change(ar_phy_timing3, ar_phy_timing3_dsc_man|ar_phy_timing3_dsc_exp, packed(ar_phy_timing3_dsc_man, man)|packed(ar_phy_timing3_dsc_exp, exp))
	man, exp = slope(9 * coef / 10)
	p.change(ar_phy_halfgi, ar_phy_halfgi_dsc_man|ar_phy_halfgi_dsc_exp, packed(ar_phy_halfgi_dsc_man, man)|packed(ar_phy_halfgi_dsc_exp, exp))
}

func (p *phy) boardValues() {
	// A 4k modal header follows the 32-byte base header and 20 bytes of customer data.
	m := p.board.eeprom[52:120]
	modalVersion := m[37]
	p.write(ar_phy_switch_com, binary.LittleEndian.Uint32(m[4:]))
	p.change(ar_phy_switch_chain_0, 0, binary.LittleEndian.Uint32(m))
	p.change(ar_phy_timing_ctrl4_0, ar_phy_timing_ctrl4_iqcorr_q_i_coff|ar_phy_timing_ctrl4_iqcorr_q_q_coff,
		packed(ar_phy_timing_ctrl4_iqcorr_q_i_coff, uint32(m[22]))|packed(ar_phy_timing_ctrl4_iqcorr_q_q_coff, uint32(m[23])))
	rev := p.board.EEPROMVersion & ar5416_eep_ver_minor_mask
	for _, offset := range [...]uint32{0, chain_block1_offset} {
		atten := uint32(23)
		if rev >= 3 {
			atten = uint32(m[10])
			const fields = ar_phy_gain_2ghz_xatten1_margin | ar_phy_gain_2ghz_xatten1_db | ar_phy_gain_2ghz_xatten2_margin | ar_phy_gain_2ghz_xatten2_db
			p.change(ar_phy_gain_2ghz+offset, fields,
				packed(ar_phy_gain_2ghz_xatten1_margin, uint32(m[32]))|
					packed(ar_phy_gain_2ghz_xatten1_db, uint32(m[31]))|
					packed(ar_phy_gain_2ghz_xatten2_margin, uint32(m[35]))|
					packed(ar_phy_gain_2ghz_xatten2_db, uint32(m[34])))
		}
		p.change(ar_phy_rxgain+offset, ar9280_phy_rxgain_txrx_atten|ar9280_phy_rxgain_txrx_margin,
			packed(ar9280_phy_rxgain_txrx_atten, atten)|
				packed(ar9280_phy_rxgain_txrx_margin, uint32(m[11])))
	}
	if modalVersion >= 3 {
		a, b := uint32(m[39]>>4), uint32(m[41]>>4)
		p.change(ar_phy_multichain_gain_ctl, ar_phy_9285_ant_div_ctl_all,
			packed(ar_phy_9285_ant_div_ctl, a)|
				packed(ar_phy_9285_ant_div_alt_lnaconf, b)|
				packed(ar_phy_9285_ant_div_main_lnaconf, b>>2)|
				packed(ar_phy_9285_ant_div_alt_gaintb, a>>1)|
				packed(ar_phy_9285_ant_div_main_gaintb, a>>2))
		p.read(ar_phy_multichain_gain_ctl)
		p.field(ar_phy_cck_detect, ar_phy_cck_detect_bb_enable_ant_fast_div, a>>3)
		p.read(ar_phy_cck_detect)
	}
	cck, psk, qam := uint32(m[25]&15), uint32(m[25]>>4), uint32(m[38]&15)
	db1, db2 := uint32(m[26]&15), uint32(m[36]&15)
	switch modalVersion {
	case 0:
		psk, qam, db2 = cck, cck, db1
	case 1:
		qam = psk
	}
	p.change(ar9285_an_rf2g3, ar9271_an_rf2g3_ob_cck|ar9271_an_rf2g3_ob_psk|ar9271_an_rf2g3_ob_qam|ar9271_an_rf2g3_db_1,
		packed(ar9271_an_rf2g3_ob_cck, cck)|
			packed(ar9271_an_rf2g3_ob_psk, psk)|
			packed(ar9271_an_rf2g3_ob_qam, qam)|
			packed(ar9271_an_rf2g3_db_1, db1))
	p.field(ar9285_an_rf2g4, ar9271_an_rf2g4_db_2, db2)
	p.field(ar_phy_settling, ar_phy_settling_switch, uint32(m[9]))
	p.field(ar_phy_desired_sz, ar_phy_desired_sz_adc, uint32(m[12]))
	p.change(ar_phy_rf_ctl4, 0, 0x01010000*uint32(m[15])|0x0101*uint32(m[17]))
	p.field(ar_phy_rf_ctl3, ar_phy_tx_end_to_a2_rx_on, uint32(m[16]))
	p.field(ar_phy_cca, ar9280_phy_cca_thresh62, uint32(m[18]))
	p.field(ar_phy_ext_cca0, ar_phy_ext_cca0_thresh62, uint32(m[18]))
	if rev >= 2 {
		p.field(ar_phy_rf_ctl2, ar_phy_tx_end_data_start, uint32(m[28]))
		p.field(ar_phy_rf_ctl2, ar_phy_tx_end_pa_on, uint32(m[29]))
	}
}

// initializePHY prepares the RF and baseband for a stopped, firmware-backed MAC.
func (p *phy) initializePHY(channel int, firstReset bool) error {
	if channel < 1 || channel > 14 {
		return fmt.Errorf("AR9271 channel %d outside 1–14", channel)
	}
	if binary.LittleEndian.Uint16(p.board.eeprom[:]) < 120 {
		return errors.New("AR9271 EEPROM lacks a complete modal header")
	}
	freq := usr.ChannelFreq(channel)
	if firstReset {
		p.checkRadioRevision()
	}
	p.write(ar_phy_active, ar_phy_active_dis)
	if firstReset {
		p.write(ar9271_reset_power_down_control, ar9271_radio_rf_rst)
		time.Sleep(50 * time.Microsecond)
	}
	if p.err != nil {
		return p.err
	}
	if err := p.c.macReset(p.ctx, ar_rtc_rc_mac_warm|ar_rtc_rc_mac_cold); err != nil {
		return err
	}
	p.pll()
	if firstReset {
		p.write(ar9271_reset_power_down_control, ar9271_gate_mac_ctl)
		time.Sleep(50 * time.Microsecond)
	}
	p.change(ar_gpio_input_en_val, 0, ar_gpio_jtag_disable)
	p.initTables()
	p.deltaSlope(freq)
	p.mitigateSpur(freq)
	p.boardValues()
	p.tune(freq)
	if p.err != nil {
		return p.err
	}
	if val := p.read(ar_phy_synth_control); p.err == nil && val&0x3fffffff != synthControl(freq) {
		return fmt.Errorf("AR9271 synthesizer readback %#x for channel %d", val, channel)
	}
	return p.err
}
