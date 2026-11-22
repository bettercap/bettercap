// SPDX-License-Identifier: BSD-3-Clause-Clear
// Copyright (C) 2018 Lorenzo Bianconi <lorenzo.bianconi83@gmail.com>
// See LICENSE.mt7610-mcu and PROVENANCE.md.

package mt76

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

// The USB3 controller and RF power gates use a different control request
// from the MAC, even where their register addresses coincide.
func (b *mt76x02USB) readCFG(reg uint16) (uint32, error) {
	var data [4]byte
	err := b.ControlIn(MT_VEND_READ_CFG, 0, reg, data[:])
	return binary.LittleEndian.Uint32(data[:]), err
}

func (b *mt76x02USB) writeCFG(reg uint16, value uint32) error {
	var data [4]byte
	putLE32(data[:], value)
	return b.ControlOut(MT_VEND_WRITE_CFG, 0, reg, data[:])
}

func (b *mt76x02USB) updateCFG(reg uint16, clear, set uint32) error {
	v, err := b.readCFG(reg)
	if err != nil {
		return err
	}
	return b.writeCFG(reg, v&^clear|set)
}

func (b *mt76x02USB) powerOn7612(ctx context.Context) error {
	v, err := b.read(MTW_WLAN_CTRL)
	if err != nil {
		return err
	}
	v &^= 1 << 5 // release forced antenna selection
	if v&MTW_WLAN_EN != 0 {
		if err := b.write(MTW_WLAN_CTRL, v|MTW_WLAN_RESET_RF); err != nil {
			return err
		}
		time.Sleep(20 * time.Microsecond)
		v &^= MTW_WLAN_RESET_RF
	}
	if err := b.write(MTW_WLAN_CTRL, v); err != nil {
		return err
	}
	time.Sleep(20 * time.Microsecond)
	if err := b.update(MTW_WLAN_CTRL, 0, MTW_WLAN_EN|MTW_WLAN_CLK_EN); err != nil {
		return err
	}
	time.Sleep(20 * time.Microsecond)

	if err := b.updateCFG(MT_CFG_WLAN_MTC_CTRL, 0, MT_WLAN_MTC_CTRL_MTCMOS_PWR_UP); err != nil {
		return err
	}
	const powerAck = MT_WLAN_MTC_CTRL_PWR_ACK | MT_WLAN_MTC_CTRL_PWR_ACK_S | MT_WLAN_MTC_CTRL_STATE_UP
	if _, err := pollRegister(ctx, b.readCFG, MT_CFG_WLAN_MTC_CTRL, func(v uint32) bool { return v&powerAck == powerAck }, time.Second); err != nil {
		return fmt.Errorf("WLAN power acknowledgement: %w", err)
	}

	for _, step := range []struct {
		reg        uint16
		clear, set uint32
		delay      time.Duration
	}{
		{MT_CFG_WLAN_MTC_CTRL, 0x7f << 16, 0, 10 * time.Microsecond},
		{MT_CFG_WLAN_MTC_CTRL, 0xf << 24, 0, 10 * time.Microsecond},
		{MT_CFG_WLAN_MTC_CTRL, 0, 0xf << 24, 0},
		{MT_CFG_WLAN_MTC_CTRL, 0xfff, 0, 0},
		{MT_CFG_AD_DA_PWR_DN, 1 << 3, 0, 0},
		{MT_CFG_WLAN_FUNC_EN, 0, 1, 0},
		{MT_CFG_BBP_SW_RESET, 1 << 18, 0, 0},
	} {
		if err := b.updateCFG(step.reg, step.clear, step.set); err != nil {
			return err
		}
		time.Sleep(step.delay)
	}
	for _, shift := range []uint{0, 8} {
		if err := b.powerOnRF7612(shift); err != nil {
			return err
		}
	}
	return nil
}

func (b *mt76x02USB) powerOnRF7612(shift uint) error {
	for _, change := range []struct{ clear, set uint32 }{{0, 1}, {0, 0x3a}, {4, 0}} {
		if err := b.updateCFG(MT_CFG_RF_BG, change.clear<<shift, change.set<<shift); err != nil {
			return err
		}
		time.Sleep(10 * time.Microsecond)
	}

	// RF patch sequence must run for each chain in this order.
	if err := b.updateCFG(MT_CFG_RF_BG, 0, 1|1<<16); err != nil {
		return err
	}
	time.Sleep(time.Microsecond)
	if err := b.updateCFG(MT_CFG_RF_PATCH_PWR_CTRL_1C, 0xff, 0); err != nil {
		return err
	}
	if err := b.updateCFG(MT_CFG_RF_PATCH_PWR_CTRL_1C, 0, 0x30); err != nil {
		return err
	}
	if err := b.writeCFG(MT_CFG_RF_PATCH_PWR_CTRL_14, 0x484f); err != nil {
		return err
	}
	time.Sleep(time.Microsecond)
	if err := b.updateCFG(MT_CFG_RF_BG, 0, 1<<17); err != nil {
		return err
	}
	time.Sleep(150 * time.Microsecond)
	if err := b.updateCFG(MT_CFG_RF_BG, 1<<16, 0); err != nil {
		return err
	}
	time.Sleep(50 * time.Microsecond)
	if err := b.updateCFG(MT_CFG_RF_PATCH_PWR_CTRL_14C, 0, 3<<19); err != nil {
		return err
	}
	return b.update(0x530, 0, 0xf)
}
