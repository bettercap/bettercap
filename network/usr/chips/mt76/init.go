package mt76

import (
	"fmt"
	"time"
)

// initChip ports the monitor-mode subset of mtw_init_locked().
func (d *Driver) initChip() error {
	if err := d.stopChip(); err != nil {
		return err
	}

	// DMA engine idle.
	idle := false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(MTW_WPDMA_GLO_CFG)
		if err != nil {
			return err
		}
		if tmp&(MTW_TX_DMA_BUSY|MTW_RX_DMA_BUSY) == 0 {
			idle = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !idle {
		return fmt.Errorf("mt76: DMA engine did not go idle")
	}

	tmp, err := d.read(MTW_WPDMA_GLO_CFG)
	if err != nil {
		return err
	}
	tmp = (tmp & 0xff0) | MTW_TX_WB_DDONE
	if err := d.write(MTW_WPDMA_GLO_CFG, tmp); err != nil {
		return err
	}

	// Reset MAC and baseband.
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_BBP_HRST|MTW_MAC_SRST); err != nil {
		return err
	}
	if err := d.write(MTW_USB_DMA_CFG, 0); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, 0); err != nil {
		return err
	}

	// Default MAC register values.
	for _, e := range defMAC {
		if err := d.write(uint16(e.reg), e.val); err != nil {
			return err
		}
	}

	// Wait for the MAC to go idle.
	idle = false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(MTW_MAC_STATUS_REG)
		if err != nil {
			return err
		}
		if tmp&(MTW_RX_STATUS_BUSY|MTW_TX_STATUS_BUSY) == 0 {
			idle = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !idle {
		return fmt.Errorf("mt76: MAC did not go idle")
	}

	if err := d.setMAC(); err != nil {
		return err
	}

	if err := d.write(0x1648, 0x00830083); err != nil {
		return err
	}

	// Clear the host to MCU mailboxes.
	if err := d.write(MTW_BBP_CSR, 0); err != nil {
		return err
	}
	if err := d.write(MTW_H2M_MAILBOX, 0); err != nil {
		return err
	}

	if err := d.abortTSF(); err != nil {
		return err
	}

	// USB cycle counter: 1us = 30 cycles on MT7601.
	if tmp, err = d.read(MTW_US_CYC_CNT); err != nil {
		return err
	}
	if err := d.write(MTW_US_CYC_CNT, tmp&^0xff|0x1e); err != nil {
		return err
	}

	for _, reg := range []uint16{MTW_SKEY_MODE_0_7, MTW_SKEY_MODE_8_15} {
		if err := d.write(reg, 0); err != nil {
			return err
		}
	}
	if err := d.write(MTW_TXOP_CTRL_CFG, 0x0000583f); err != nil {
		return err
	}

	// Per-rate TX power from the ROM.
	for ridx := 0; ridx < 5; ridx++ {
		if d.txpow20[ridx] == 0xffffffff {
			continue
		}
		if err := d.write(uint16(MTW_TX_PWR_CFG_base)+uint16(ridx)*4, d.txpow20[ridx]); err != nil {
			return err
		}
	}

	if err := d.write(MTW_USB_DMA_CFG,
		MTW_USB_TX_EN|MTW_USB_RX_EN|MTW_USB_RX_AGG_EN|
			MTW_USB_TX_CLEAR|MTW_USB_TXOP_HALT|MTW_USB_RX_WL_DROP); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	if tmp, err = d.read(MTW_USB_DMA_CFG); err != nil {
		return err
	}
	tmp &^= MTW_USB_TX_CLEAR | MTW_USB_TXOP_HALT | MTW_USB_RX_WL_DROP
	if err := d.write(MTW_USB_DMA_CFG, tmp); err != nil {
		return err
	}

	// Enable the radio.
	if err := d.mcuRadio(0x31, 0); err != nil {
		return err
	}

	if err := d.rfInit(); err != nil {
		return fmt.Errorf("mt76: RF init: %w", err)
	}
	if err := d.bbpInit(); err != nil {
		return fmt.Errorf("mt76: BBP init: %w", err)
	}
	if err := d.rfSetup(); err != nil {
		return fmt.Errorf("mt76: RF calibration: %w", err)
	}

	if err := d.setChannel(1); err != nil {
		return err
	}

	return d.txrxEnable()
}

// stopChip ports mtw_stop().
func (d *Driver) stopChip() error {
	tmp, err := d.read(MTW_WPDMA_GLO_CFG)
	if err != nil {
		return err
	}
	tmp &^= MTW_RX_DMA_EN | MTW_TX_DMA_EN
	if err := d.write(MTW_WPDMA_GLO_CFG, tmp); err != nil {
		return err
	}

	if tmp, err = d.read(MTW_MAC_SYS_CTRL); err != nil {
		return err
	}
	tmp &^= MTW_MAC_RX_EN | MTW_MAC_TX_EN
	if err := d.write(MTW_MAC_SYS_CTRL, tmp); err != nil {
		return err
	}

	if tmp, err = d.read(MTW_US_CYC_CNT); err != nil {
		return err
	}
	return d.write(MTW_US_CYC_CNT, tmp&^0xff)
}

// txrxEnable ports mtw_txrx_enable() with the monitor RX filter.
func (d *Driver) txrxEnable() error {
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_MAC_TX_EN); err != nil {
		return err
	}

	idle := false
	for i := 0; i < 200; i++ {
		tmp, err := d.read(MTW_WPDMA_GLO_CFG)
		if err != nil {
			return err
		}
		if tmp&(MTW_TX_DMA_BUSY|MTW_RX_DMA_BUSY) == 0 {
			idle = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !idle {
		return fmt.Errorf("mt76: DMA engine did not go idle")
	}

	tmp, err := d.read(MTW_WPDMA_GLO_CFG)
	if err != nil {
		return err
	}
	tmp |= MTW_RX_DMA_EN | MTW_TX_DMA_EN | MTW_TX_WB_DDONE
	if err := d.write(MTW_WPDMA_GLO_CFG, tmp); err != nil {
		return err
	}

	tmp = MTW_USB_TX_EN | MTW_USB_RX_EN | MTW_USB_RX_AGG_EN |
		usbRxAggTo(128) | usbRxAggLmt(2)
	if err := d.write(MTW_USB_DMA_CFG, tmp); err != nil {
		return err
	}

	// Monitor mode: only drop broken frames.
	if err := d.write(MTW_RX_FILTR_CFG, MTW_DROP_CRC_ERR|MTW_DROP_PHY_ERR); err != nil {
		return err
	}

	if d.receiveOnly {
		if err := d.write(MTW_AUTO_RSP_CFG, 0); err != nil {
			return err
		}
		return d.write(MTW_MAC_SYS_CTRL, MTW_MAC_RX_EN)
	}
	return d.write(MTW_MAC_SYS_CTRL, MTW_MAC_RX_EN|MTW_MAC_TX_EN)
}

// setMAC ports mtw_set_macaddr().
func (d *Driver) setMAC() error {
	mac := d.mac
	if len(mac) != 6 {
		return fmt.Errorf("mt76: invalid MAC address")
	}

	dw0 := uint32(mac[0]) | uint32(mac[1])<<8 | uint32(mac[2])<<16 | uint32(mac[3])<<24
	dw1 := uint32(mac[4]) | uint32(mac[5])<<8 | 0xff<<16

	if err := d.write(MTW_MAC_ADDR_DW0, dw0); err != nil {
		return err
	}
	return d.write(MTW_MAC_ADDR_DW1, dw1)
}

// abortTSF ports mtw_abort_tsf_sync().
func (d *Driver) abortTSF() error {
	tmp, err := d.read(MTW_BCN_TIME_CFG)
	if err != nil {
		return err
	}
	tmp &^= MTW_BCN_TX_EN | MTW_TSF_TIMER_EN | MTW_TBTT_TIMER_EN
	return d.write(MTW_BCN_TIME_CFG, tmp)
}

// bbpInit ports mt7601_bbp_init().
func (d *Driver) bbpInit() error {
	awake := false
	for i := 0; i < 20; i++ {
		bbp, err := d.bbpRead(0)
		if err != nil {
			return err
		}
		if bbp != 0 && bbp != 0xff {
			awake = true
			break
		}
	}
	if !awake {
		return fmt.Errorf("mt76: BBP did not wake up")
	}

	for _, reg := range []uint8{3, 105} {
		if _, err := d.bbpRead(reg); err != nil {
			return err
		}
		if err := d.bbpWrite(reg, 0); err != nil {
			return err
		}
	}

	for _, e := range defBBP {
		if err := d.bbpWrite(e.reg, e.val); err != nil {
			return err
		}
	}

	d.bwCalibrated = false
	return nil
}

// rfInit ports mt7601_rf_init().
func (d *Driver) rfInit() error {
	for _, bank := range []struct {
		id    uint8
		table []bbpEntry
	}{{0, rfBank0}, {4, rfBank4}, {5, rfBank5}} {
		for _, e := range bank.table {
			if err := d.rfWrite(bank.id, e.reg, e.val); err != nil {
				return err
			}
		}
	}
	return nil
}

// mcuCalibrate ports mtw_mcu_calibrate().
func (d *Driver) mcuCalibrate(fn uint32, val uint32) error {
	payload := make([]byte, 8)
	putLE32(payload[0:], fn)
	putLE32(payload[4:], val)
	return d.mcuCmd(31, payload)
}

// mcuRadio ports mtw_mcu_radio().
func (d *Driver) mcuRadio(fn, val uint32) error {
	payload := make([]byte, 16)
	putLE32(payload[0:], fn)
	putLE32(payload[4:], val)
	return d.mcuCmd(20, payload)
}

// rfSetup ports mt7601_rf_setup(): the calibration sequence that must run
// before the radio is usable.
func (d *Driver) rfSetup() error {
	// Frequency offset.
	if err := d.rfWrite(0, 12, d.freqOffset); err != nil {
		return err
	}

	// Temperature read, best effort (result is only reported upstream).
	if _, err := d.bbpRead(47); err != nil {
		return err
	}

	for _, cal := range [][2]uint32{{0x1, 0}, {0x9, 0}, {0x6, 1}, {0x6, 0}, {0x4, 0}, {0x5, 0}} {
		if err := d.mcuCalibrate(cal[0], cal[1]); err != nil {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := d.rxdcCal(); err != nil {
		return err
	}

	tmp, err := d.read(MTW_LDO_CFG0)
	if err != nil {
		return err
	}
	tmp &^= 1 << 4
	tmp |= 1 << 2
	if err := d.write(MTW_LDO_CFG0, tmp); err != nil {
		return err
	}

	if err := d.mcuCalibrate(0x8, 0); err != nil {
		return err
	}
	return d.rxdcCal()
}

// rxdcCal ports mt7601_rxdc_cal().
func (d *Driver) rxdcCal() error {
	tmp, err := d.read(MTW_MAC_SYS_CTRL)
	if err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_MAC_RX_EN); err != nil {
		return err
	}

	for _, kv := range [][2]uint8{{158, 0x8d}, {159, 0xfc}, {158, 0x8c}, {159, 0x4c}} {
		if err := d.bbpWrite(kv[0], kv[1]); err != nil {
			return err
		}
	}

	ok := false
	for i := 0; i < 20; i++ {
		time.Sleep(300 * time.Millisecond)
		if err := d.bbpWrite(158, 0x8c); err != nil {
			return err
		}
		bbp, err := d.bbpRead(159)
		if err != nil {
			return err
		}
		if bbp == 0x0c {
			ok = true
			break
		}
	}

	if err := d.write(MTW_MAC_SYS_CTRL, 0); err != nil {
		return err
	}
	if err := d.bbpWrite(158, 0x8d); err != nil {
		return err
	}
	if err := d.bbpWrite(159, 0xe0); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, tmp); err != nil {
		return err
	}

	if !ok {
		return fmt.Errorf("mt76: RX DC calibration timeout")
	}
	return nil
}
