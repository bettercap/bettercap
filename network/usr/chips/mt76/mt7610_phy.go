// Hardware programming derived from Ralink's MT76x0 driver.
// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright 2002-2010 Ralink Technology, Inc.
package mt76

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"time"
)

type selectedReg struct{ selector, reg, val uint32 }
type channel7610 struct {
	channel                                                         int
	band, powerAddr, sdm                                            uint32
	r37, r36, r35, r34, r33, r32, r31, r30, r29, r28, r27, r26, r24 uint32
}

func (d *mt7610) rf2GHzTable() []regValue {
	if !d.combo7630 {
		return rf2G
	}
	table := slices.Clone(rf2G)
	for i, p := range table {
		if p.reg == 0x50002 { // RF bank 5, register 2
			table[i].val = 0x1d
			break
		}
	}
	return table
}

func (d *mt7610) initRadio(ctx context.Context) error {
	channels := d.Channels()
	if len(channels) == 0 {
		return errors.New("mt7610: board ID and eFUSE advertise no common band")
	}
	for _, table := range [][]regValue{commonMAC7610, mac7610} {
		if err := d.writeRegs(ctx, mcuWLAN, table); err != nil {
			return err
		}
	}
	if err := d.update(MTW_MAC_SYS_CTRL, 3, 0); err != nil {
		return err
	}
	if err := d.update(MTW_FCE_L2_STUFF, 1<<4, 0); err != nil {
		return err
	}
	if err := d.update(0x230, 0x3ff, 0x201); err != nil {
		return err
	}
	if _, err := d.poll(ctx, MTW_MAC_STATUS_REG, func(v uint32) bool { return v&3 == 0 }, time.Second); err != nil {
		return err
	}
	if _, err := d.poll(ctx, 0x2000, func(v uint32) bool { return v != 0 }, time.Second); err != nil {
		return err
	}
	for _, table := range [][]regValue{bbp7610, dcoc7610} {
		if err := d.writeRegs(ctx, mcuWLAN, table); err != nil {
			return err
		}
	}
	addr := d.MAC()
	if err := d.write(MTW_MAC_ADDR_DW0, binary.LittleEndian.Uint32(addr)); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_ADDR_DW1, uint32(binary.LittleEndian.Uint16(addr[4:]))|0xff<<16); err != nil {
		return err
	}
	if err := d.selectAntenna(); err != nil {
		return err
	}
	for _, table := range [][]regValue{rfCentral, d.rf2GHzTable(), rf5G, rfVGA} {
		if err := d.writeRegs(ctx, mcuRF, table); err != nil {
			return err
		}
	}
	offset := int(d.rom[0x3a])
	if offset == 255 {
		offset = 0
	}
	if comp := d.rom[0xdb]; comp != 255 {
		offset -= int(int8(comp))
	}
	if err := d.writeRegs(ctx, mcuRF, []regValue{{22, uint32(min(max(offset, 0), 191))}}); err != nil {
		return err
	}
	for _, bit := range []uint32{0x80, 0, 0x80} {
		if err := d.rfUpdate(ctx, 73, 0x80, bit); err != nil {
			return err
		}
	}
	if err := d.rfUpdate(ctx, 4, 0x80, 0x80); err != nil {
		return err
	}
	if err := d.update(0x2714, 3, 0); err != nil {
		return err
	} // single DAC
	if err := d.update(0x2300, 0x18, 0); err != nil {
		return err
	} // single RX chain
	if _, err := d.mcu(ctx, 1, mcuPair(2, 0), true); err != nil {
		return err
	} // bandwidth setting, 20 MHz
	if err := d.update(MTW_US_CYC_CNT, 0xff, 0x1e); err != nil {
		return err
	}
	if err := d.write(MTW_TXOP_CTRL_CFG, 0x583f); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_MAC_TX_EN); err != nil {
		return err
	}
	idle := func(v uint32) bool { return v&(MTW_RX_DMA_BUSY|MTW_TX_DMA_BUSY) == 0 }
	if _, err := d.poll(ctx, MTW_WPDMA_GLO_CFG, idle, 200*time.Millisecond); err != nil {
		return err
	}
	if err := d.write(MTW_RX_FILTR_CFG, MTW_DROP_PHY_ERR|MTW_DROP_CRC_ERR); err != nil {
		return err
	}
	if err := d.update(MTW_AUTO_RSP_CFG, 1, 0); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, MTW_MAC_TX_EN|MTW_MAC_RX_EN); err != nil {
		return err
	}
	if _, err := d.poll(ctx, MTW_WPDMA_GLO_CFG, idle, 50*time.Millisecond); err != nil {
		return err
	}
	ch := channels[0]
	if d.combo7630 {
		return d.tune(ctx, ch)
	}
	if _, err := d.mcu(ctx, 31, mcuPair(1, 0), true); err != nil {
		return err
	} // resistor calibration
	if _, err := d.mcu(ctx, 31, mcuPair(12, uint32(ch)), true); err != nil {
		return err
	}
	return d.tune(ctx, ch)
}

func (d *mt7610) selectAntenna() error {
	var wlan, coex uint32
	twoGHz, fiveGHz := d.bands()
	switch {
	case d.word(0x22)&0x8000 != 0:
		coex = 1 << 3
		if d.word(0x42)&0x18 != 0x10 {
			coex |= 1 << 4
		}
		if twoGHz {
			wlan = 1 << 6
		}
	case fiveGHz:
		coex = 0x18
	default:
		wlan = 1 << 6
		coex = 1 << 1
	}
	if err := d.update(MTW_WLAN_CTRL, 0x60, wlan); err != nil {
		return err
	}
	return d.update(0x4c, 0x3c, coex)
}

func (d *mt7610) lnaGain(ch int) int {
	value := d.rom[0x44]
	if ch > 14 {
		value = d.rom[0x45]
		if ch > 64 {
			sub := d.rom[0x49]
			if ch > 128 {
				sub = d.rom[0x4d]
			}
			if sub != 0 && sub != 0xff {
				value = sub
			}
		}
	}
	if value == 0xff {
		return 0
	}
	return int(int8(value))
}

func (d *mt7610) tune(ctx context.Context, ch int) error {
	if !slices.Contains(d.Channels(), ch) {
		return fmt.Errorf("mt7610: channel %d unavailable on this board", ch)
	}
	idx := slices.IndexFunc(channels7610, func(c channel7610) bool { return c.channel == ch })
	c := channels7610[idx]
	// Until the entire sequence succeeds the synthesizer can be between channels.
	d.channel.Store(0)
	bandTable := d.rf2GHzTable()
	band := uint32(MTW_TX_BAND_SEL_2G)
	path5, path6 := uint32(0x45), uint32(0x44)
	vga, gain := uint32(0x50007), uint32(0x003e0002)
	paBit := uint32(8)
	external := d.word(0x34)&(1<<8) == 0
	if ch > 14 {
		bandTable = rf5G
		band = MTW_TX_BAND_SEL_5G
		path5, path6 = path6, path5
		vga, gain = 5, 0x01010102
		paBit = 4
		external = d.word(0x34)&(1<<9) == 0
	}
	if err := d.update(MTW_TX_BAND_CFG, 7, band); err != nil {
		return err
	}
	if err := d.update(0x141c, 0xffff, 0xf1e4); err != nil {
		return err
	}
	if err := d.update(0x2300, 0x7300, 0x1000); err != nil {
		return err
	}
	if err := d.update(0x2700, 3, 0); err != nil {
		return err
	}
	var japan uint32
	if ch == 14 {
		japan = 1 << 5
	}
	if err := d.update(0x2004, 0x38, japan); err != nil {
		return err
	}
	if err := d.writeRegs(ctx, mcuRF, bandTable); err != nil {
		return err
	}
	if err := d.writeRegs(ctx, mcuRF, []regValue{{0x50000, path5}, {0x60000, path6}}); err != nil {
		return err
	}
	if err := d.writeRegs(ctx, mcuWLAN, []regValue{{0x13c8, vga}, {0x13a0, gain}}); err != nil {
		return err
	}
	pll := []regValue{{37, c.r37}, {36, c.r36}, {35, c.r35}, {34, c.r34}, {33, c.r33}, {32, c.r32}, {31, c.r31}}
	if c.sdm != 0 {
		pll = append(pll, regValue{30, c.r30 &^ 0x80})
	}
	pll = append(pll, regValue{30, c.r30}, regValue{29, c.r29}, regValue{28, c.r28}, regValue{27, c.r27}, regValue{26, c.r26})
	if err := d.writeRegs(ctx, mcuRF, pll); err != nil {
		return err
	}
	if err := d.rfUpdate(ctx, 24, 3, c.r24); err != nil {
		return err
	}
	tables := [][]selectedReg{rfWidth, rfBand}
	if external {
		tables = append(tables, rfExternalPA)
	} else {
		paBit = 0
	}
	if err := d.update(MTW_RF_MISC, 0xc, paBit); err != nil {
		return err
	}
	atten, alcMask := uint32(0x63707400), uint32(0x896400ff)
	if ch > 14 {
		atten, alcMask = 0x686a7800, 0x890400ff
	}
	if err := d.write(0x13a8, atten); err != nil {
		return err
	}
	if err := d.update(MTW_TX_ALC_CFG1, ^alcMask, 0); err != nil {
		return err
	}
	for _, table := range tables {
		var regs []regValue
		for _, p := range table {
			if p.selector == 1 || p.selector&c.band != 0 {
				regs = append(regs, regValue{p.reg, p.val})
			}
		}
		if err := d.writeRegs(ctx, mcuRF, regs); err != nil {
			return err
		}
	}
	var bbp []regValue
	for _, p := range bbpSwitch {
		if p.selector&c.band == 0 {
			continue
		}
		v := p.val
		if p.reg == 0x2320 { // AGC R8 external LNA gain
			g := min(max(int(v>>8&255)-2*d.lnaGain(ch), 0), 255)
			v = v&^0xff00 | uint32(g)<<8
		}
		bbp = append(bbp, regValue{p.reg, v})
	}
	if err := d.writeRegs(ctx, mcuWLAN, bbp); err != nil {
		return err
	}
	if err := d.rfUpdate(ctx, 4, 0x80, 0x80); err != nil {
		return err
	}
	if err := d.calibrate(ctx, ch); err != nil {
		return err
	}
	power := byte(5)
	if c.powerAddr != 0 && d.rom[c.powerAddr] <= 0x3f {
		power = d.rom[c.powerAddr]
	}
	if err := d.update(MTW_TX_ALC_CFG0, 0x3f3f, uint32(power)); err != nil {
		return err
	}
	d.channel.Store(int32(ch))
	return nil
}

func (d *mt7610) calibrate(ctx context.Context, ch int) (err error) {
	if d.combo7630 {
		return nil
	}
	// Preserve the factory power and I/Q imbalance settings across calibration.
	alc, err := d.read(MTW_TX_ALC_CFG0)
	if err != nil {
		return err
	}
	ibi, err := d.read(0x2124)
	if err != nil {
		return err
	}
	if err = d.write(MTW_TX_ALC_CFG0, 0); err != nil {
		return err
	}
	time.Sleep(700 * time.Microsecond)
	if err = d.write(0x2124, 0xffffff7e); err != nil {
		return errors.Join(err, d.write(MTW_TX_ALC_CFG0, alc))
	}
	param, band := uint32(0x600), uint32(0)
	if ch > 14 {
		band = 1
		param = 0x701
		if ch >= 100 {
			param = 0x801
		}
		if ch >= 140 {
			param = 0x901
		}
	}
	_, err = d.mcu(ctx, 31, mcuPair(0xff, param), true)
	if err == nil {
		_, err = d.mcu(ctx, 31, mcuPair(3, band), true)
	}
	time.Sleep(18 * time.Millisecond)
	if err = errors.Join(err, d.write(0x2124, ibi), d.write(MTW_TX_ALC_CFG0, alc)); err != nil {
		return err
	}
	_, err = d.mcu(ctx, 31, mcuPair(2, 1), true)
	return err
}
