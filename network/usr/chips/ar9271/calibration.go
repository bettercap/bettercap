package ar9271

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func (p *phy) calibrate() error {
	delay := p.read(ar_phy_rx_delay) & ar_phy_rx_delay_delay
	p.write(ar_phy_active, ar_phy_active_en)
	// OFDM synth delay is reported in tenths of a microsecond.
	time.Sleep(time.Duration(100+delay/10) * time.Microsecond)
	p.change(ar_phy_cl_cal_ctl, 0, ar_phy_cl_cal_enable)
	p.change(ar_phy_adc_ctl, ar_phy_adc_ctl_off_pwdadc, 0)
	p.change(ar_phy_agc_control, 0, ar_phy_agc_control_fltr_cal)
	p.change(ar_phy_tpcrg1, 0, ar_phy_tpcrg1_pd_cal_enable)
	p.change(ar_phy_agc_control, 0, ar_phy_agc_control_cal)
	p.wait(ar_phy_agc_control, ar_phy_agc_control_cal, 0)
	p.change(ar_phy_adc_ctl, 0, ar_phy_adc_ctl_off_pwdadc)
	p.change(ar_phy_cl_cal_ctl, ar_phy_cl_cal_enable, 0)
	p.change(ar_phy_agc_control, ar_phy_agc_control_fltr_cal, 0)
	if p.err != nil {
		return fmt.Errorf("AR9271 offset calibration: %w", p.err)
	}
	if err := p.paOffset(); err != nil {
		return fmt.Errorf("AR9271 PA offset calibration: %w", err)
	}
	p.loadNoiseFloor()
	p.field(ar_phy_timing_ctrl4_0, ar_phy_timing_ctrl4_iqcal_log_count_max, per_max_log_count)
	p.write(ar_phy_calmode, ar_phy_calmode_iq)
	p.change(ar_phy_timing_ctrl4_0, 0, ar_phy_timing_ctrl4_do_cal)
	return p.err
}

// paOffset searches the six comparator bits on the actual radio. The analog
// gain and power gates must be restored even if a USB transfer fails mid-search.
func (p *phy) paOffset() (err error) {
	addrs := []uint32{ar9285_an_top3, ar9285_an_rxtxbb1, ar9285_an_rf2g1, ar9285_an_rf2g2, ar9285_an_top2, ar9285_an_rf2g8, ar9285_an_rf2g7, ar9285_an_rf2g3}
	saved, err := p.c.readRegs(p.ctx, addrs)
	if err != nil {
		return err
	}
	radio := p.read(ar9285_an_rf2g6)
	adc := p.read(ar_phy_base + 8)
	if p.err != nil {
		return p.err
	}
	defer func() {
		restore := make([]setting, 0, len(saved)+2)
		// Only retain the newly measured offset when the search finished.
		if err != nil {
			restore = append(restore, setting{ar9285_an_rf2g6, radio})
		}
		restore = append(restore, setting{ar_phy_base + 8, adc})
		for i, v := range saved {
			restore = append(restore, setting{addrs[i], v})
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(p.ctx), time.Second)
		defer cancel()
		err = errors.Join(err, p.c.set(ctx, restore...))
	}()
	p.change(ar9285_an_rf2g6, 1, 0)
	p.change(ar_phy_base+8, 0, 1<<27)
	p.change(ar9285_an_top3, 0, ar9285_an_top3_pwddac)
	p.change(ar9285_an_rxtxbb1, 0, ar9285_an_rxtxbb1_pdrxtxbb1|ar9285_an_rxtxbb1_pdv2i|ar9285_an_rxtxbb1_pddacif)
	p.change(ar9285_an_rf2g2, ar9285_an_rf2g2_offcal, 0)
	p.change(ar9285_an_rf2g7, ar9285_an_rf2g7_pwddb, 0)
	p.change(ar9285_an_rf2g1, ar9285_an_rf2g1_enpacal|ar9285_an_rf2g1_pdpadrv1, 0)
	p.write(ar9285_an_top2, 0xca0358a0)
	time.Sleep(30 * time.Microsecond)
	p.field(ar9285_an_rf2g6, ar9271_an_rf2g6_offs, 0)
	for i := 6; i > 0 && p.err == nil; i-- {
		bit := uint32(1) << (20 + i)
		base := p.read(ar9285_an_rf2g6) &^ bit
		p.write(ar9285_an_rf2g6, base|bit)
		time.Sleep(time.Microsecond)
		if p.read(ar9285_an_rf2g9)&ar9285_an_rxtxbb1_spare9 != 0 {
			base |= bit
		}
		p.write(ar9285_an_rf2g6, base)
	}
	p.change(ar9285_an_rf2g6, 0, 1)
	return p.err
}

func (p *phy) loadNoiseFloor() {
	const nf = ar_phy_agc_control_nf
	const enable = ar_phy_agc_control_enable_nf
	const noUpdate = ar_phy_agc_control_no_update_nf
	p.change(ar_phy_agc_control, nf, 0)
	p.change(ar_phy_cca, 0x1ff, (2*ar_phy_cca_nom_val_9271_2ghz)&0x1ff)
	p.change(ar_phy_agc_control, enable|noUpdate, nf)
	p.wait(ar_phy_agc_control, nf, 0)
	p.change(ar_phy_cca, 0x1ff, (-50*2)&0x1ff)
	p.change(ar_phy_agc_control, noUpdate, enable|nf)
}
