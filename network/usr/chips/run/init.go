package run

import (
	"fmt"
	"time"
)

func txPowerCfg(ridx int) uint16 { return uint16(RT2860_TX_PWR_CFG_base) + uint16(ridx)*4 }

const (
	// Function-like macros from if_runreg.h.
	RT2860_TX_PWR_CFG_base = 0x1314

	usbRxAggLmt2  = 2 << 8
	usbRxAggTo128 = 128 & 0xff
)

// initChip ports the monitor-mode subset of run_init_locked(): reset the MAC,
// program the per-rate power table and the default MAC registers, initialize
// BBP and RF, calibrate, tune to channel 1 and enable RX/TX.
func (d *Driver) initChip() error {
	// The MCU has just been reset by the firmware upload: wait for it.
	settled := false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(rt2860ASICVerID)
		if err != nil {
			return err
		}
		if tmp != 0 && tmp != 0xffffffff {
			settled = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !settled {
		return fmt.Errorf("run: chip did not come back after firmware upload")
	}

	// Per-rate TX power from the ROM.
	for ridx := 0; ridx < 5; ridx++ {
		if d.txpow20[ridx] == 0 || d.txpow20[ridx] == 0xffffffff {
			continue
		}
		if err := d.write(txPowerCfg(ridx), d.txpow20[ridx]); err != nil {
			return err
		}
	}

	if err := d.setMAC(); err != nil {
		return err
	}

	// Default MAC register values.
	for _, e := range defMac {
		if err := d.write(e.reg, e.val); err != nil {
			return err
		}
	}

	for _, kv := range [][2]uint32{
		{RT2860_WMM_AIFSN_CFG, 0x00002273},
		{RT2860_WMM_CWMIN_CFG, 0x00002344},
		{RT2860_WMM_CWMAX_CFG, 0x000034aa},
	} {
		if err := d.write(uint16(kv[0]), kv[1]); err != nil {
			return err
		}
	}

	if d.macVer >= 0x3070 {
		// Delay PA_PE assertion by 1us (unit is 0.25us).
		v := uint32(4 << RT2860_DLY_PAPE_EN_SHIFT)
		if d.monitorMAC != 0 {
			v |= 4
		}
		if err := d.write(RT2860_TX_SW_CFG0, v); err != nil {
			return err
		}
	}

	if d.monitorMAC >= 0x5392 {
		if err := d.write(RT2860_MAX_LEN_CFG, 0x00002fff); err != nil {
			return err
		}
	}

	// Wait for the MAC to go idle.
	idle := false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(RT2860_MAC_STATUS_REG)
		if err != nil {
			return err
		}
		if tmp&(RT2860_RX_STATUS_BUSY|RT2860_TX_STATUS_BUSY) == 0 {
			idle = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !idle {
		return fmt.Errorf("run: MAC did not go idle")
	}

	// Clear the host to MCU mailboxes.
	if err := d.write(RT2860_H2M_BBPAGENT, 0); err != nil {
		return err
	}
	if err := d.write(RT2860_H2M_MAILBOX, 0); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)

	if err := d.bbpInit(); err != nil {
		return fmt.Errorf("run: BBP init: %w", err)
	}

	if err := d.disableTSF(); err != nil {
		return err
	}

	// USB cycle counter (1us = 30 cycles on these parts).
	tmp, err := d.read(RT2860_US_CYC_CNT)
	if err != nil {
		return err
	}
	if err := d.write(RT2860_US_CYC_CNT, (tmp&^0xff)|0x1e); err != nil {
		return err
	}

	if d.macRev != 0x0101 {
		if err := d.write(RT2860_TXOP_CTRL_CFG, 0x0000583f); err != nil {
			return err
		}
	}

	if err := d.write(RT2860_WMM_TXOP0_CFG, 0); err != nil {
		return err
	}
	if err := d.write(RT2860_WMM_TXOP1_CFG, 48<<16|96); err != nil {
		return err
	}

	// Vendor specific BBP values from the ROM.
	for _, e := range d.bbp {
		if e.reg == 0 || e.reg == 0xff {
			continue
		}
		if err := d.bbpWrite(e.reg, e.val); err != nil {
			return err
		}
	}

	// 1T1R parts use the main antenna. Upstream ignores errors here (the
	// MCU may be busy); it is a sensitivity nicety, not a requirement.
	if d.rfRev == rt3070RF3020 {
		_ = d.setRxAntenna(false)
	}

	rfInit := d.rfInit3070
	if d.monitorMAC != 0 {
		rfInit = d.rfInit53xx
	}
	if err := rfInit(); err != nil {
		return fmt.Errorf("run: RF init: %w", err)
	}

	// Disable the RX chains this chip does not have.
	bbp3, err := d.bbpRead(3)
	if err != nil {
		return err
	}
	bbp3 &^= 1<<3 | 1<<4
	switch d.nrxchains {
	case 2:
		bbp3 |= 1 << 3
	case 3:
		bbp3 |= 1 << 4
	}
	if err := d.bbpWrite(3, bbp3); err != nil {
		return err
	}

	// Disable the TX chains this chip does not have.
	bbp1, err := d.bbpRead(1)
	if err != nil {
		return err
	}
	if d.ntxchains == 1 {
		bbp1 &^= 1<<3 | 1<<4
	}
	if err := d.bbpWrite(1, bbp1); err != nil {
		return err
	}

	if d.monitorMAC != 0 {
		if err := d.rfSetup53xx(); err != nil {
			return err
		}
		if err := d.tuneMonitor(1); err != nil {
			return err
		}
		return d.enableMonitor53xx()
	}
	if err := d.rfSetup3070(); err != nil {
		return fmt.Errorf("run: RF setup: %w", err)
	}

	if err := d.setChannel(1); err != nil {
		return err
	}

	if d.receiveOnly {
		return d.enableMonitor53xx()
	}

	if err := d.write(RT2860_AUTO_RSP_CFG,
		RT2860_AUTO_RSP_EN|RT2860_BAC_ACKPOLICY_EN|RT2860_CTS_40M_MODE_EN); err != nil {
		return err
	}

	return d.enableTxRx()
}

// stopMAC ports run_stop(): reset the MAC and USB DMA engine.
func (d *Driver) stopMAC() error {
	if err := d.write(RT2860_MAC_SYS_CTRL, RT2860_BBP_HRST|RT2860_MAC_SRST); err != nil {
		return err
	}
	if err := d.write(RT2860_USB_DMA_CFG, 0); err != nil {
		return err
	}
	if err := d.vendorReset(1); err != nil {
		return err
	}
	if err := d.write(RT2860_MAC_SYS_CTRL, 0); err != nil {
		return err
	}
	return d.disableTSF()
}

// bbpInit ports run_bbp_init().
func (d *Driver) bbpInit() error {
	// Wait for the BBP to wake up.
	awake := false
	for i := 0; i < 20; i++ {
		bbp0, err := d.bbpRead(0)
		if err != nil {
			return err
		}
		if bbp0 != 0 && bbp0 != 0xff {
			awake = true
			break
		}
	}
	if !awake {
		return fmt.Errorf("run: BBP did not wake up")
	}

	if d.monitorMAC != 0 {
		if err := d.bbp53xx(); err != nil {
			return err
		}
	} else {
		for _, e := range defBBP {
			if err := d.bbpWrite(e.reg, e.val); err != nil {
				return err
			}
		}
	}

	if d.macVer >= 0x3070 && d.macVer != 0x3593 && d.macVer != 0x5592 {
		for _, kv := range [][2]uint8{{79, 0x13}, {80, 0x05}, {81, 0x33}} {
			if err := d.bbpWrite(kv[0], kv[1]); err != nil {
				return err
			}
		}
	}

	return nil
}

// disableTSF ports run_disable_tsf().
func (d *Driver) disableTSF() error {
	tmp, err := d.read(RT2860_BCN_TIME_CFG)
	if err != nil {
		return err
	}
	tmp &^= RT2860_BCN_TX_EN | RT2860_TBTT_TIMER_EN | RT2860_TSF_TIMER_EN
	return d.write(RT2860_BCN_TIME_CFG, tmp)
}

// enableTxRx ports run_txrx_enable(), with the monitor-mode RX filter.
func (d *Driver) enableTxRx() error {
	if err := d.write(RT2860_MAC_SYS_CTRL, RT2860_MAC_TX_EN); err != nil {
		return err
	}

	idle := false
	for i := 0; i < 200; i++ {
		tmp, err := d.read(RT2860_WPDMA_GLO_CFG)
		if err != nil {
			return err
		}
		if tmp&(RT2860_TX_DMA_BUSY|RT2860_RX_DMA_BUSY) == 0 {
			idle = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !idle {
		return fmt.Errorf("run: DMA engine did not go idle")
	}

	time.Sleep(50 * time.Millisecond)

	tmp, err := d.read(RT2860_WPDMA_GLO_CFG)
	if err != nil {
		return err
	}
	tmp |= RT2860_RX_DMA_EN | RT2860_TX_DMA_EN | RT2860_TX_WB_DDONE
	if err := d.write(RT2860_WPDMA_GLO_CFG, tmp); err != nil {
		return err
	}

	// RX bulk aggregation: 128 (unit 33ns) timeout, 2KB limit.
	tmp = RT2860_USB_TX_EN | RT2860_USB_RX_EN | RT2860_USB_RX_AGG_EN | usbRxAggTo128 | usbRxAggLmt2
	if err := d.write(RT2860_USB_DMA_CFG, tmp); err != nil {
		return err
	}

	// Monitor mode: keep everything except FCS/PHY errors.
	tmp = RT2860_DROP_CRC_ERR | RT2860_DROP_PHY_ERR
	if err := d.write(RT2860_RX_FILTR_CFG, tmp); err != nil {
		return err
	}

	return d.write(RT2860_MAC_SYS_CTRL, RT2860_MAC_RX_EN|RT2860_MAC_TX_EN)
}

// setMAC ports run_set_macaddr().
func (d *Driver) setMAC() error {
	mac := d.mac
	if len(mac) != 6 {
		return fmt.Errorf("run: invalid MAC address")
	}

	dw0 := uint32(mac[0]) | uint32(mac[1])<<8 | uint32(mac[2])<<16 | uint32(mac[3])<<24
	dw1 := uint32(mac[4]) | uint32(mac[5])<<8 | 0xff<<16

	if err := d.write(RT2860_MAC_ADDR_DW0, dw0); err != nil {
		return err
	}
	return d.write(RT2860_MAC_ADDR_DW1, dw1)
}
