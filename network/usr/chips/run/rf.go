package run

import (
	"fmt"
	"time"
)

// Indirect BBP and RF register access. Both are "write a command, poll until
// the chip clears the kick bit" sequences, ported from run_bbp_read/write,
// run_rt3070_rf_read/write and run_mcu_cmd.

func (d *Driver) bbpRead(reg uint8) (uint8, error) {
	// wait until the previous command completed
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(RT2860_BBP_CSR_CFG)
		if err != nil {
			return 0, err
		}
		if tmp&RT2860_BBP_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return 0, fmt.Errorf("run: timeout waiting for BBP")
	}

	cmd := uint32(RT2860_BBP_CSR_READ) | RT2860_BBP_CSR_KICK | uint32(reg)<<8
	if err := d.write(RT2860_BBP_CSR_CFG, cmd); err != nil {
		return 0, err
	}

	for i := 0; i < 10; i++ {
		tmp, err := d.read(RT2860_BBP_CSR_CFG)
		if err != nil {
			return 0, err
		}
		if tmp&RT2860_BBP_CSR_KICK == 0 {
			return uint8(tmp & 0xff), nil
		}
	}

	return 0, fmt.Errorf("run: timeout reading BBP %d", reg)
}

func (d *Driver) bbpWrite(reg, val uint8) error {
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(RT2860_BBP_CSR_CFG)
		if err != nil {
			return err
		}
		if tmp&RT2860_BBP_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return fmt.Errorf("run: timeout waiting for BBP")
	}

	cmd := uint32(RT2860_BBP_CSR_KICK) | uint32(reg)<<8 | uint32(val)
	return d.write(RT2860_BBP_CSR_CFG, cmd)
}

func (d *Driver) rfRead(reg uint8) (uint8, error) {
	for i := 0; i < 100; i++ {
		tmp, err := d.read(RT3070_RF_CSR_CFG)
		if err != nil {
			return 0, err
		}
		if tmp&RT3070_RF_KICK == 0 {
			break
		}
	}

	tmp := uint32(RT3070_RF_KICK) | uint32(reg)<<8
	if err := d.write(RT3070_RF_CSR_CFG, tmp); err != nil {
		return 0, err
	}

	for i := 0; i < 100; i++ {
		tmp, err := d.read(RT3070_RF_CSR_CFG)
		if err != nil {
			return 0, err
		}
		if tmp&RT3070_RF_KICK == 0 {
			return uint8(tmp & 0xff), nil
		}
	}

	return 0, fmt.Errorf("run: timeout reading RF %d", reg)
}

func (d *Driver) rfWrite(reg, val uint8) error {
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(RT3070_RF_CSR_CFG)
		if err != nil {
			return err
		}
		if tmp&RT3070_RF_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return fmt.Errorf("run: timeout waiting for RF")
	}

	tmp := uint32(RT3070_RF_WRITE) | RT3070_RF_KICK | uint32(reg)<<8 | uint32(val)
	return d.write(RT3070_RF_CSR_CFG, tmp)
}

// mcuCmd ports run_mcu_cmd(): talk to the on-chip 8051.
func (d *Driver) mcuCmd(cmd uint8, arg uint16) error {
	ready := false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(RT2860_H2M_MAILBOX)
		if err != nil {
			return err
		}
		if tmp&RT2860_H2M_BUSY == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return fmt.Errorf("run: timeout waiting for MCU mailbox")
	}

	tmp := uint32(RT2860_H2M_BUSY) | uint32(RT2860_TOKEN_NO_INTR)<<16 | uint32(arg)
	if err := d.write(RT2860_H2M_MAILBOX, tmp); err != nil {
		return err
	}

	return d.write(RT2860_HOST_CMD, uint32(cmd))
}

// setAGC ports run_set_agc().
func (d *Driver) setAGC(agc uint8) error {
	bbp, err := d.bbpRead(66)
	if err != nil {
		return err
	}
	return d.bbpWrite(66, (bbp&^0x7f)|(agc&0x7f))
}

// selectChanGroup ports run_select_chan_group() for the RT3070 path.
func (d *Driver) selectChanGroup(group int) error {
	lna := d.lna[group&3]

	for _, reg := range []uint8{62, 63, 64} {
		if err := d.bbpWrite(reg, 0x37-lna); err != nil {
			return err
		}
	}

	// if_run.c: mac_ver < 0x3572 -> BBP86 = 0.
	if d.macVer < 0x3572 {
		if err := d.bbpWrite(86, 0x00); err != nil {
			return err
		}
	}

	if group == 0 {
		if d.ext2ghzLNA {
			if err := d.bbpWrite(82, 0x62); err != nil {
				return err
			}
			if err := d.bbpWrite(75, 0x46); err != nil {
				return err
			}
		} else {
			if err := d.bbpWrite(82, 0x84); err != nil {
				return err
			}
			if err := d.bbpWrite(75, 0x50); err != nil {
				return err
			}
		}
	} else {
		fiveGHzBBP82 := uint8(0xf2)
		if d.macVer == 0x3572 {
			fiveGHzBBP82 = 0x94
		}
		if err := d.bbpWrite(82, fiveGHzBBP82); err != nil {
			return err
		}
		if d.ext2ghzLNA {
			if err := d.bbpWrite(75, 0x46); err != nil {
				return err
			}
		} else if err := d.bbpWrite(75, 0x50); err != nil {
			return err
		}
	}

	tmp, err := d.read(RT2860_TX_BAND_CFG)
	if err != nil {
		return err
	}
	tmp &^= RT2860_5G_BAND_SEL_N | RT2860_5G_BAND_SEL_P
	if group == 0 {
		tmp |= RT2860_5G_BAND_SEL_N
	} else {
		tmp |= RT2860_5G_BAND_SEL_P
	}
	if err := d.write(RT2860_TX_BAND_CFG, tmp); err != nil {
		return err
	}

	// Enable the right PAs and LNAs.
	tmp = RT2860_RFTR_EN | RT2860_TRSW_EN | lnaPE0En
	if d.nrxchains > 1 {
		tmp |= lnaPE1En
	}
	if group == 0 {
		tmp |= RT2860_PA_PE_G0_EN
		if d.ntxchains > 1 {
			tmp |= RT2860_PA_PE_G1_EN
		}
	} else {
		tmp |= RT2860_PA_PE_A0_EN
		if d.ntxchains > 1 {
			tmp |= RT2860_PA_PE_A1_EN
		}
	}

	if d.macVer == 0x3572 {
		// The reference driver toggles RF R8 around the pin configuration
		// on this chip.
		if err := d.rfWrite(8, 0x00); err != nil {
			return err
		}
		if err := d.write(RT2860_TX_PIN_CFG, tmp); err != nil {
			return err
		}
		if err := d.rfWrite(8, 0x80); err != nil {
			return err
		}
	} else if err := d.write(RT2860_TX_PIN_CFG, tmp); err != nil {
		return err
	}

	var agc uint8
	if group == 0 {
		agc = uint8(0x1c + int(lna)*2)
	} else if d.macVer == 0x3572 {
		agc = uint8(0x22 + (int(lna)*5)/3)
	} else {
		agc = uint8(0x32 + (int(lna)*5)/3)
	}

	return d.setAGC(agc)
}

// setRxAntenna ports run_set_rx_antenna() for the non-5370 path.
func (d *Driver) setRxAntenna(aux bool) error {
	sel := uint16(1)
	if aux {
		sel = 0
	}

	if err := d.mcuCmd(RT2860_MCU_CMD_ANTSEL, sel); err != nil {
		return err
	}

	tmp, err := d.read(RT2860_GPIO_CTRL)
	if err != nil {
		return err
	}

	if aux {
		tmp = (tmp &^ 0x0808) | 0x08
	} else {
		tmp &^= 0x0808
	}

	return d.write(RT2860_GPIO_CTRL, tmp)
}

// setChannel ports run_set_chan(): tune the RF for the channel, then select
// the channel group (band dependent PA/LNA/AGC setup).
func (d *Driver) tuningTableSize() int {
	return min(len(rf2850), len(rf3052), len(d.txpow1), len(d.txpow2))
}

func (d *Driver) setChannel(channel int) error {
	idx := -1
	for i := range d.tuningTableSize() {
		if int(rf2850[i].channel) == channel {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("run: channel %d is not in the RF table", channel)
	}

	if d.macVer == 0x3572 {
		if err := d.tune3572(idx); err != nil {
			return err
		}
	} else if err := d.tune3070(idx); err != nil {
		return err
	}

	group := 0
	switch {
	case channel <= 14:
		group = 0
	case channel <= 64:
		group = 1
	case channel <= 128:
		group = 2
	default:
		group = 3
	}

	if err := d.selectChanGroup(group); err != nil {
		return err
	}

	time.Sleep(10 * time.Millisecond)
	d.channel.Store(int32(channel))
	return nil
}

// tune3070 ports run_rt3070_set_chan().
func (d *Driver) tune3070(idx int) error {
	if err := d.rfWrite(2, rf3052[idx].n); err != nil {
		return err
	}

	rf, err := d.rfRead(3)
	if err != nil {
		return err
	}
	if err := d.rfWrite(3, (rf&^0x0f)|rf3052[idx].k); err != nil {
		return err
	}

	if rf, err = d.rfRead(6); err != nil {
		return err
	}
	if err := d.rfWrite(6, (rf&^0x03)|rf3052[idx].r); err != nil {
		return err
	}

	// Per-chain TX power from the ROM.
	if rf, err = d.rfRead(12); err != nil {
		return err
	}
	if err := d.rfWrite(12, (rf&^0x1f)|uint8(d.txpow1[idx])); err != nil {
		return err
	}

	if rf, err = d.rfRead(13); err != nil {
		return err
	}
	if err := d.rfWrite(13, (rf&^0x1f)|uint8(d.txpow2[idx])); err != nil {
		return err
	}

	if err := d.setStreams(); err != nil {
		return err
	}

	// RF frequency offset from the ROM.
	if rf, err = d.rfRead(23); err != nil {
		return err
	}
	if err := d.rfWrite(23, (rf&^0x7f)|d.freq); err != nil {
		return err
	}

	// Calibrated 20MHz filter.
	if rf, err = d.rfRead(24); err != nil {
		return err
	}
	if err := d.rfWrite(24, (rf&^0x3f)|d.rf24); err != nil {
		return err
	}
	if rf, err = d.rfRead(31); err != nil {
		return err
	}
	if err := d.rfWrite(31, (rf&^0x3f)|d.rf24); err != nil {
		return err
	}

	// Enable RF tuning.
	if rf, err = d.rfRead(7); err != nil {
		return err
	}
	return d.rfWrite(7, rf|0x01)
}

// setStreams disables the TX/RX chains the chip does not have (RF R1).
func (d *Driver) setStreams() error {
	rf, err := d.rfRead(1)
	if err != nil {
		return err
	}

	rf &^= 0xfc
	if d.ntxchains == 1 {
		rf |= 1<<7 | 1<<5
	} else if d.ntxchains == 2 {
		rf |= 1 << 7
	}
	if d.nrxchains == 1 {
		rf |= 1<<6 | 1<<4
	} else if d.nrxchains == 2 {
		rf |= 1 << 6
	}

	return d.rfWrite(1, rf)
}

// tune3572 ports run_rt3572_set_chan().
func (d *Driver) tune3572(idx int) error {
	channel := int(rf2850[idx].channel)
	txpow1 := d.txpow1[idx]
	txpow2 := d.txpow2[idx]

	if channel <= 14 {
		if err := d.bbpWrite(25, d.bbp25); err != nil {
			return err
		}
		if err := d.bbpWrite(26, d.bbp26); err != nil {
			return err
		}
	} else {
		// Enable IQ phase correction.
		if err := d.bbpWrite(25, 0x09); err != nil {
			return err
		}
		if err := d.bbpWrite(26, 0xff); err != nil {
			return err
		}
	}

	if err := d.rfWrite(2, rf3052[idx].n); err != nil {
		return err
	}
	if err := d.rfWrite(3, rf3052[idx].k); err != nil {
		return err
	}

	rf, err := d.rfRead(6)
	if err != nil {
		return err
	}
	rf = (rf &^ 0x0f) | rf3052[idx].r
	if channel <= 14 {
		rf |= 0x08
	} else {
		rf |= 0x04
	}
	if err := d.rfWrite(6, rf); err != nil {
		return err
	}

	// PLL mode.
	if rf, err = d.rfRead(5); err != nil {
		return err
	}
	rf &^= 0x08 | 0x04
	if channel <= 14 {
		rf |= 0x04
	} else {
		rf |= 0x08
	}
	if err := d.rfWrite(5, rf); err != nil {
		return err
	}

	// Per chain TX power.
	if channel <= 14 {
		if err := d.rfWrite(12, 0x60|uint8(txpow1)); err != nil {
			return err
		}
		if err := d.rfWrite(13, 0x60|uint8(txpow2)); err != nil {
			return err
		}
	} else {
		if err := d.rfWrite(12, 0xe0|uint8(txpow1&0xc)<<1|uint8(txpow1&0x3)); err != nil {
			return err
		}
		if err := d.rfWrite(13, 0xe0|uint8(txpow2&0xc)<<1|uint8(txpow2&0x3)); err != nil {
			return err
		}
	}

	if err := d.setStreams(); err != nil {
		return err
	}

	// RF offset.
	if rf, err = d.rfRead(23); err != nil {
		return err
	}
	if err := d.rfWrite(23, (rf&^0x7f)|d.freq); err != nil {
		return err
	}

	// Filter.
	if err := d.rfWrite(24, d.rf24); err != nil {
		return err
	}
	if err := d.rfWrite(31, d.rf24); err != nil {
		return err
	}

	// Enable RF tuning.
	if rf, err = d.rfRead(7); err != nil {
		return err
	}
	if channel <= 14 {
		rf = 0xd8
	} else {
		rf = (rf &^ 0xc8) | 0x14
	}
	if err := d.rfWrite(7, rf); err != nil {
		return err
	}

	if err := d.rfWrite(9, ternaryByte(channel <= 14, 0xc3, 0xc0)); err != nil {
		return err
	}
	if err := d.rfWrite(10, 0xf1); err != nil {
		return err
	}
	if err := d.rfWrite(11, ternaryByte(channel <= 14, 0xb9, 0x00)); err != nil {
		return err
	}
	if err := d.rfWrite(15, ternaryByte(channel <= 14, 0x53, 0x43)); err != nil {
		return err
	}

	// tx_mx1_ic: mixer gain from the ROM, per band.
	if channel <= 14 {
		rf = 0x48 | d.txmixgain
	} else {
		rf = 0x78 | d.txmixgain5
	}
	if err := d.rfWrite(16, rf); err != nil {
		return err
	}

	if err := d.rfWrite(17, 0x23); err != nil {
		return err
	}

	switch {
	case channel <= 14:
		rf = 0x93
	case channel <= 64:
		rf = 0xb7
	case channel <= 128:
		rf = 0x74
	default:
		rf = 0x72
	}
	if err := d.rfWrite(19, rf); err != nil {
		return err
	}

	switch {
	case channel <= 14:
		rf = 0xb3
	case channel <= 64:
		rf = 0xf6
	case channel <= 128:
		rf = 0xf4
	default:
		rf = 0xf3
	}
	if err := d.rfWrite(20, rf); err != nil {
		return err
	}

	switch {
	case channel <= 14:
		rf = 0x15
	case channel <= 64:
		rf = 0x3d
	default:
		rf = 0x01
	}
	if err := d.rfWrite(25, rf); err != nil {
		return err
	}

	if err := d.rfWrite(26, ternaryByte(channel <= 14, 0x85, 0x87)); err != nil {
		return err
	}
	if err := d.rfWrite(27, ternaryByte(channel <= 14, 0x00, 0x01)); err != nil {
		return err
	}
	if err := d.rfWrite(29, ternaryByte(channel <= 14, 0x9b, 0x9f)); err != nil {
		return err
	}

	// Antenna switch.
	tmp, err := d.read(RT2860_GPIO_CTRL)
	if err != nil {
		return err
	}
	tmp &^= 0x8080
	if channel <= 14 {
		tmp |= 0x80
	}
	if err := d.write(RT2860_GPIO_CTRL, tmp); err != nil {
		return err
	}

	// Enable RF tuning.
	if rf, err = d.rfRead(7); err != nil {
		return err
	}
	if err := d.rfWrite(7, rf|0x01); err != nil {
		return err
	}

	time.Sleep(2 * time.Millisecond)
	return nil
}

func ternaryByte(cond bool, a, b uint8) uint8 {
	if cond {
		return a
	}
	return b
}

// rfInit3070 ports run_rt3070_rf_init().
func (d *Driver) rfInit3070() error {
	rf, err := d.rfRead(30)
	if err != nil {
		return err
	}
	// Toggle RF R30 bit 7.
	if err := d.rfWrite(30, rf|0x80); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	if err := d.rfWrite(30, rf&^0x80); err != nil {
		return err
	}

	// Default RF registers.
	for _, e := range defRF3070 {
		if err := d.rfWrite(e.reg, e.val); err != nil {
			return err
		}
	}

	if d.macVer == 0x3070 && d.macRev < 0x0201 {
		// Change LDO voltage from 1.2V to 1.35V on early RT3070.
		tmp, err := d.read(RT3070_LDO_CFG0)
		if err != nil {
			return err
		}
		tmp = (tmp &^ 0x0f000000) | 0x0d000000
		if err := d.write(RT3070_LDO_CFG0, tmp); err != nil {
			return err
		}
	} else if d.macVer == 0x3572 {
		if rf, err = d.rfRead(6); err != nil {
			return err
		}
		if err := d.rfWrite(6, rf|0x40); err != nil {
			return err
		}

		// Raise the LDO voltage to 1.35V, then drop it back to 1.2V on
		// parts that do not need the DAC patch.
		tmp, err := d.read(RT3070_LDO_CFG0)
		if err != nil {
			return err
		}
		tmp = (tmp &^ 0x1f000000) | 0x0d000000
		if err := d.write(RT3070_LDO_CFG0, tmp); err != nil {
			return err
		}

		if d.macRev < 0x0211 || !d.patchDAC {
			time.Sleep(time.Millisecond)
			tmp = (tmp &^ 0x1f000000) | 0x01000000
			if err := d.write(RT3070_LDO_CFG0, tmp); err != nil {
				return err
			}
		}
	} else if d.macVer == 0x3071 {
		if rf, err = d.rfRead(6); err != nil {
			return err
		}
		if err := d.rfWrite(6, rf|0x40); err != nil {
			return err
		}
		if err := d.rfWrite(31, 0x14); err != nil {
			return err
		}

		tmp, err := d.read(RT3070_LDO_CFG0)
		if err != nil {
			return err
		}
		tmp &^= 0x1f000000
		if d.macRev < 0x0211 {
			tmp |= 0x0d000000
		} else {
			tmp |= 0x01000000
		}
		if err := d.write(RT3070_LDO_CFG0, tmp); err != nil {
			return err
		}

		if tmp, err = d.read(RT3070_GPIO_SWITCH); err != nil {
			return err
		}
		if err := d.write(RT3070_GPIO_SWITCH, tmp&^0x20); err != nil {
			return err
		}
	}

	// Select 20MHz bandwidth.
	if rf, err = d.rfRead(31); err != nil {
		return err
	}
	if err := d.rfWrite(31, rf&^0x20); err != nil {
		return err
	}

	// Calibrate the filter for 20MHz.
	d.rf24 = 0x1f
	target := uint8(0x16)
	if d.macVer >= 0x3071 {
		target = 0x13
	}
	if err := d.filterCalib(0x07, target); err != nil {
		return err
	}

	// Calibrate for 40MHz, then go back to 20MHz: the reference driver
	// always does both, the 40MHz value is used by nothing here.
	bbp4, err := d.bbpRead(4)
	if err != nil {
		return err
	}
	if err := d.bbpWrite(4, (bbp4&^0x18)|0x10); err != nil {
		return err
	}
	if rf, err = d.rfRead(31); err != nil {
		return err
	}
	if err := d.rfWrite(31, rf|0x20); err != nil {
		return err
	}
	target = 0x19
	if d.macVer >= 0x3071 {
		target = 0x15
	}
	if err := d.filterCalib(0x27, target); err != nil {
		return err
	}
	if bbp4, err = d.bbpRead(4); err != nil {
		return err
	}
	if err := d.bbpWrite(4, bbp4&^0x18); err != nil {
		return err
	}

	if d.macVer == 0x3572 {
		// Save the default BBP 25/26 values, restored when tuning a
		// 2.4GHz channel.
		if d.bbp25, err = d.bbpRead(25); err != nil {
			return err
		}
		if d.bbp26, err = d.bbpRead(26); err != nil {
			return err
		}
	} else if d.macRev < 0x0201 || d.macRev < 0x0211 {
		if err := d.rfWrite(27, 0x03); err != nil {
			return err
		}
	}

	tmp, err := d.read(RT3070_OPT_14)
	if err != nil {
		return err
	}
	if err := d.write(RT3070_OPT_14, tmp|1); err != nil {
		return err
	}

	if d.macVer == 0x3070 || d.macVer == 0x3071 {
		if rf, err = d.rfRead(17); err != nil {
			return err
		}
		rf &^= RT3070_TX_LO1
		if (d.macVer == 0x3070 || (d.macVer == 0x3071 && d.macRev >= 0x0211)) && !d.ext2ghzLNA {
			rf |= 0x20
		}
		mingain := uint8(1)
		if d.macVer == 0x3071 {
			mingain = 2
		}
		if d.txmixgain >= mingain {
			rf = (rf &^ 0x7) | d.txmixgain
		}
		if err := d.rfWrite(17, rf); err != nil {
			return err
		}
	}

	if d.macVer == 0x3071 {
		if rf, err = d.rfRead(1); err != nil {
			return err
		}
		rf &^= RT3070_RX0_PD | RT3070_TX0_PD
		rf |= RT3070_RF_BLOCK | RT3070_RX1_PD | RT3070_TX1_PD
		if err := d.rfWrite(1, rf); err != nil {
			return err
		}

		if rf, err = d.rfRead(15); err != nil {
			return err
		}
		if err := d.rfWrite(15, rf&^RT3070_TX_LO2); err != nil {
			return err
		}
		if rf, err = d.rfRead(20); err != nil {
			return err
		}
		if err := d.rfWrite(20, rf&^RT3070_RX_LO1); err != nil {
			return err
		}
		if rf, err = d.rfRead(21); err != nil {
			return err
		}
		if err := d.rfWrite(21, rf&^RT3070_RX_LO2); err != nil {
			return err
		}
	}

	if d.macVer == 0x3070 || d.macVer == 0x3071 {
		if rf, err = d.rfRead(27); err != nil {
			return err
		}
		rf &^= 0x77
		if d.macRev < 0x0211 {
			rf |= 0x03
		}
		if err := d.rfWrite(27, rf); err != nil {
			return err
		}
	}

	return nil
}

// filterCalib ports run_rt3070_filter_calib().
func (d *Driver) filterCalib(init, target uint8) error {
	// Program the filter.
	rf24, err := d.rfRead(24)
	if err != nil {
		return err
	}
	rf24 = (rf24 & 0xc0) | init
	if err := d.rfWrite(24, rf24); err != nil {
		return err
	}

	// Baseband loopback on.
	rf22, err := d.rfRead(22)
	if err != nil {
		return err
	}
	if err := d.rfWrite(22, rf22|0x01); err != nil {
		return err
	}

	// Passband test tone.
	if err := d.bbpWrite(24, 0x00); err != nil {
		return err
	}

	var pb, sb uint8
	ok := false
	for i := 0; i < 100; i++ {
		if err := d.bbpWrite(25, 0x90); err != nil {
			return err
		}
		time.Sleep(10 * time.Millisecond)
		if pb, err = d.bbpRead(55); err != nil {
			return err
		}
		if pb != 0 {
			ok = true
			break
		}
	}
	if !ok {
		return fmt.Errorf("run: filter calibration timeout (passband)")
	}

	// Stopband test tone.
	if err := d.bbpWrite(24, 0x06); err != nil {
		return err
	}
	for i := 0; i < 100; i++ {
		if err := d.bbpWrite(25, 0x90); err != nil {
			return err
		}
		time.Sleep(10 * time.Millisecond)
		if sb, err = d.bbpRead(55); err != nil {
			return err
		}
		if pb-sb > target {
			if rf24 != init {
				rf24-- // backtrack
			}
			d.rf24 = rf24
			if err := d.rfWrite(24, rf24); err != nil {
				return err
			}
			break
		}
		rf24++
		if err := d.rfWrite(24, rf24); err != nil {
			return err
		}
	}

	// Restore initial state.
	if err := d.bbpWrite(24, 0x00); err != nil {
		return err
	}
	if rf22, err = d.rfRead(22); err != nil {
		return err
	}
	return d.rfWrite(22, rf22&^0x01)
}

// rfSetup3070 ports run_rt3070_rf_setup().
func (d *Driver) rfSetup3070() error {
	var bbp uint8
	var err error

	if d.macVer == 0x3572 {
		if d.macRev >= 0x0201 {
			// Enable the DC filter.
			if err := d.bbpWrite(103, 0xc0); err != nil {
				return err
			}
		}

		if bbp, err = d.bbpRead(138); err != nil {
			return err
		}
		if d.ntxchains == 1 {
			bbp |= 0x20 // turn off DAC1
		}
		if d.nrxchains == 1 {
			bbp &^= 0x02 // turn off ADC1
		}
		if err := d.bbpWrite(138, bbp); err != nil {
			return err
		}

		if d.macRev >= 0x0211 {
			if bbp, err = d.bbpRead(31); err != nil {
				return err
			}
			if err := d.bbpWrite(31, bbp&^0x03); err != nil {
				return err
			}
		}

		rf, err := d.rfRead(16)
		if err != nil {
			return err
		}
		if err := d.rfWrite(16, (rf&^0x07)|d.txmixgain); err != nil {
			return err
		}
	} else if d.macVer == 0x3071 {
		if d.macRev >= 0x0211 {
			if err := d.bbpWrite(103, 0xc0); err != nil {
				return err
			}
			if bbp, err = d.bbpRead(31); err != nil {
				return err
			}
			if err := d.bbpWrite(31, bbp&^0x03); err != nil {
				return err
			}
		}

		if bbp, err = d.bbpRead(138); err != nil {
			return err
		}
		if d.ntxchains == 1 {
			bbp |= 0x20
		}
		if d.nrxchains == 1 {
			bbp &^= 0x02
		}
		if err := d.bbpWrite(138, bbp); err != nil {
			return err
		}

		if err := d.write(RT2860_TX_SW_CFG1, 0); err != nil {
			return err
		}
		if d.macRev < 0x0211 {
			val := uint32(0x0f)
			if d.patchDAC {
				val = 0x2c
			}
			if err := d.write(RT2860_TX_SW_CFG2, val); err != nil {
				return err
			}
		} else if err := d.write(RT2860_TX_SW_CFG2, 0); err != nil {
			return err
		}
	} else if d.macVer == 0x3070 {
		if d.macRev >= 0x0201 {
			if err := d.bbpWrite(103, 0xc0); err != nil {
				return err
			}
			if bbp, err = d.bbpRead(31); err != nil {
				return err
			}
			if err := d.bbpWrite(31, bbp&^0x03); err != nil {
				return err
			}
		}

		if d.macRev < 0x0201 {
			if err := d.write(RT2860_TX_SW_CFG1, 0); err != nil {
				return err
			}
			if err := d.write(RT2860_TX_SW_CFG2, 0x2c); err != nil {
				return err
			}
		} else if err := d.write(RT2860_TX_SW_CFG2, 0); err != nil {
			return err
		}
	}

	// ROM RF values for >= RT3071.
	if d.macVer >= 0x3071 {
		for _, e := range d.rf {
			if e.reg == 0 || e.reg == 0xff {
				continue
			}
			if err := d.rfWrite(e.reg, e.val); err != nil {
				return err
			}
		}
	}

	return nil
}
