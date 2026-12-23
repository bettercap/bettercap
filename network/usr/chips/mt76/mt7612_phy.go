// SPDX-License-Identifier: GPL-2.0-or-later
// MT76x2U receive initialization and 20 MHz tuning. See PROVENANCE.md.
package mt76

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

func (d *mt7612) initMAC() error {
	if err := d.write(MTW_WPDMA_GLO_CFG, 0x30); err != nil {
		return err
	}
	if err := d.write(MT_PBF_RX_MAX_PCNT, 0xfebf); err != nil {
		return err
	}
	for _, p := range mac7612RXDefaults {
		if err := d.write(uint16(p.reg), p.val); err != nil {
			return err
		}
	}
	if d.board.ASIC == 0x7612 {
		if err := d.update(MT_COEXCFG0, 1, 0); err != nil {
			return err
		}
	}
	if err := d.update(MT_EXT_CCA_CFG, 0, 0xf000); err != nil {
		return err
	}
	if err := d.fixCrystal(); err != nil {
		return err
	}
	mac := d.board.MAC
	for _, p := range []regValue{
		{MTW_MAX_LEN_CFG, 0x2f00},
		{MTW_MAC_ADDR_DW0, binary.LittleEndian.Uint32(mac)},
		{MTW_MAC_ADDR_DW1, uint32(binary.LittleEndian.Uint16(mac[4:]))},
		{MTW_AUTO_RSP_CFG, 0},
		{MTW_BCN_TIME_CFG, 0},
	} {
		if err := d.write(uint16(p.reg), p.val); err != nil {
			return err
		}
	}
	return d.update(MTW_US_CYC_CNT, 0xff, 0x1e)
}

// Per-board crystal trim has a sign-magnitude offset and two fallback values.
func (d *mt7612) fixCrystal() error {
	offset := int(d.rom[MT_EE_XTAL_TRIM_2] & 0x7f)
	if d.rom[MT_EE_XTAL_TRIM_2] == 0xff {
		offset = 0
	} else if d.rom[MT_EE_XTAL_TRIM_2]&0x80 != 0 {
		offset = -offset
	}
	trim := d.rom[MT_EE_XTAL_TRIM_2+1]
	if trim == 0 || trim == 0xff {
		trim = d.rom[MT_EE_XTAL_TRIM_1]
	}
	if trim == 0 || trim == 0xff {
		trim = 0x14
	}
	if err := d.updateCFG(MT_XO_CTRL5, 0x7f<<8, uint32(int(trim)+offset)&0x7f<<8); err != nil {
		return err
	}
	if err := d.updateCFG(MT_XO_CTRL6, 0, 0x7f<<8); err != nil {
		return err
	}
	if err := d.write(0x504, 0x06000000); err != nil {
		return err
	}
	if err := d.write(0x50c, 0x08800000); err != nil {
		return err
	}
	time.Sleep(5 * time.Millisecond)
	if err := d.write(0x504, 0); err != nil {
		return err
	}
	if err := d.update(MTW_XIFS_TIME_CFG, 0xff00, 13<<8); err != nil {
		return err
	}
	if err := d.update(MTW_BKOFF_SLOT_CFG, 0xf00, 1<<8); err != nil {
		return err
	}
	if err := d.update(MT_FCE_L2_STUFF, 1<<4, 0); err != nil {
		return err
	}
	switch d.rom[MT_EE_NIC_CONF_2+1] >> 1 & 3 {
	case 0:
		return d.write(MT_XO_CTRL7, 0x5c1fee80)
	case 1:
		return d.write(MT_XO_CTRL7, 0x5c1feed0)
	}
	return nil
}

func (d *mt7612) lnaGains() [4]byte {
	gains := [4]byte{d.rom[MT_EE_LNA_GAIN], d.rom[MT_EE_LNA_GAIN+1], d.rom[MT_EE_LNA_GAIN_5GHZ_1], d.rom[MT_EE_LNA_GAIN_5GHZ_2]}
	for i := 2; i < len(gains); i++ {
		if gains[i] == 0 || gains[i] == 0xff {
			gains[i] = gains[1]
		}
	}
	return gains
}

func signedGain(v byte, sign byte) int {
	magnitude := int(v & (sign - 1))
	if v&sign == 0 {
		return -magnitude
	}
	return magnitude
}

func (d *mt7612) adjustGain(channel int) error {
	// One nibble per chain. The three bytes correspond to 2.4 GHz, UNII-1
	// and UNII-3, the receive bands exposed by Channels.
	gains := d.rom[0xf9]
	if channel >= 149 {
		gains = d.rom[0xff]
	} else if channel >= 36 {
		gains = d.rom[0xfb]
	}
	if gains == 0 || gains == 0xff {
		return nil
	}
	for chain := range d.board.RXPaths {
		offset := signedGain(gains>>uint(4*chain), 8)
		for _, field := range []struct {
			reg   uint16
			shift uint
			mask  uint32
			delta int
		}{
			{MT_BBP_AGC_BASE + uint16(4+chain)*4, 16, 0x3f, -offset / 2},
			{MT_BBP_AGC_BASE + uint16(8+chain)*4, 8, 0x7f, offset},
		} {
			v, err := d.read(field.reg)
			if err != nil {
				return err
			}
			gain := int((v>>field.shift)&field.mask) + field.delta
			if err := d.write(field.reg, v&^(field.mask<<field.shift)|(uint32(gain)&field.mask)<<field.shift); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *mt7612) tune(ctx context.Context, channel int, scan bool) error {
	d.tuned.Store(nil)
	if err := d.write(MTW_MAC_SYS_CTRL, 0); err != nil {
		return err
	}
	if _, err := d.poll(ctx, MTW_MAC_STATUS_REG, func(v uint32) bool { return v&3 == 0 }, 100*time.Millisecond); err != nil {
		return err
	}
	band := uint32(MTW_TX_BAND_SEL_2G)
	if channel > 14 {
		band = MTW_TX_BAND_SEL_5G
	}
	for _, p := range []struct {
		reg        uint16
		clear, set uint32
	}{
		{MTW_TX_BAND_CFG, 7, band},
		{MT_BBP_CORE_BASE + 4, 3 << 3, 0},
		{MT_BBP_AGC_BASE, 7<<12 | 3<<8, 1 << 12},
		{MT_BBP_TXBE_BASE, 3, 0},
		{MT_EXT_CCA_CFG, 0xfff, 0x1e4},
	} {
		if err := d.update(p.reg, p.clear, p.set); err != nil {
			return err
		}
	}
	// The MCU expects chain counts in separate bytes. First select the
	// primary channel, then confirm its extension-channel index (0 at 20 MHz).
	msg := []byte{byte(channel), 0, 0, 0, byte(d.board.RXPaths), byte(d.board.TXPaths), 0, 0}
	if scan {
		msg[1] = 1
	}
	if _, err := d.mcu(ctx, 30, msg, true); err != nil {
		return fmt.Errorf("selecting channel %d: %w", channel, err)
	}
	time.Sleep(5 * time.Millisecond)
	msg[6] = 0xe0
	if _, err := d.mcu(ctx, 30, msg, true); err != nil {
		return fmt.Errorf("confirming channel %d: %w", channel, err)
	}
	gains := d.lnaGains()
	if _, err := d.mcu(ctx, 3, mcuPair(1<<31|uint32(channel), binary.LittleEndian.Uint32(gains[:])), true); err != nil {
		return err
	}
	if d.board.Revision >= MT76XX_REV_E3 {
		if err := d.update(MT_BBP_RXO_BASE+13*4, 0, 1<<10); err != nil {
			return err
		}
	}
	if err := d.calibrateRX(ctx, channel); err != nil {
		return err
	}
	// Enable receive antenna pins and RF switch, then enable only MAC RX.
	if err := d.update(MTW_TX_PIN_CFG, 0xf, 0xf<<8|1<<16|1<<18); err != nil {
		return err
	}
	if err := d.write(MTW_RX_FILTR_CFG, MTW_DROP_CRC_ERR|MTW_DROP_PHY_ERR); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_MAC_RX_EN|MTW_MAC_TX_EN); err != nil {
		return err
	}
	d.tuned.Store(&channel)
	return nil
}

func (d *mt7612) calibrateRX(ctx context.Context, channel int) error {
	cal := func(id, arg uint32) error {
		_, err := d.mcu(ctx, 31, mcuPair(id, arg), true)
		if err != nil {
			return fmt.Errorf("MT7612 calibration %d on channel %d: %w", id, channel, err)
		}
		return nil
	}
	if !d.calibrated && d.rom[0x138] != 0xff {
		if err := cal(1, 0); err != nil {
			return err
		} // resistor calibration
	}
	if err := cal(3, uint32(channel)); err != nil {
		return err
	} // RX DC offset
	if !d.calibrated {
		if err := cal(4, 0); err != nil {
			return err
		} // RX low-pass filter
	}
	for _, p := range []regValue{
		{MT_BBP_AGC_BASE + 61*4, 0xff64a4e2},
		{MT_BBP_AGC_BASE + 7*4, 0x08081010},
		{MT_BBP_AGC_BASE + 11*4, 0x00000404},
		{MT_BBP_AGC_BASE + 2*4, 0x00007070},
	} {
		if err := d.write(uint16(p.reg), p.val); err != nil {
			return err
		}
	}
	if err := d.update(MT_BBP_RXO_BASE+13*4, 0, 1<<8); err != nil {
		return err
	}
	band := uint32(0)
	if channel > 14 {
		band = 1
		if err := cal(6, 0); err != nil {
			return err
		} // LC
	}
	if err := cal(12, band); err != nil {
		return err
	} // RX I/Q
	if err := d.adjustGain(channel); err != nil {
		return err
	}
	d.calibrated = true
	return nil
}
