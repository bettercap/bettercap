// SPDX-License-Identifier: BSD-3-Clause-Clear
// Copyright (C) 2018 Lorenzo Bianconi <lorenzo.bianconi83@gmail.com>
// See LICENSE.mt7610-mcu and PROVENANCE.md.

package mt76

import (
	"context"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

func isMT76x0(chip uint16) bool { return chip == 0x7610 || chip == 0x7630 || chip == 0x7650 }

func (b *usb7610) powerOn(ctx context.Context) (uint16, error) {
	v, err := b.read(MTW_WLAN_CTRL)
	if err != nil {
		return 0, err
	}
	v = (v | 0xff000000) &^ (1 << 5)
	if v&MTW_WLAN_EN != 0 {
		if err := b.write(MTW_WLAN_CTRL, v|0xc); err != nil {
			return 0, err
		}
		time.Sleep(20 * time.Microsecond)
		v &^= 0xc
	}
	if err := b.write(MTW_WLAN_CTRL, v); err != nil {
		return 0, err
	}
	time.Sleep(20 * time.Microsecond)
	if err := b.write(MTW_WLAN_CTRL, v|MTW_WLAN_EN|MTW_WLAN_CLK_EN); err != nil {
		return 0, err
	}
	if _, err := b.poll(ctx, 0x20, func(v uint32) bool { return v&(3<<22) == 3<<22 }, time.Second); err != nil {
		return 0, err
	}
	id, err := b.poll(ctx, MTW_MAC_VER_ID, func(v uint32) bool { return v != 0 }, time.Second)
	if err != nil {
		return 0, err
	}
	chip := uint16(id >> 16)
	if !isMT76x0(chip) {
		return 0, fmt.Errorf("unexpected MAC silicon %#08x", id)
	}
	return chip, nil
}

func (b *usb7610) startFirmware(ctx context.Context) error {
	if err := b.write(MTW_USB_DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN); err != nil {
		return err
	}
	ready, err := b.read(MTW_MCU_COM_REG0)
	if err != nil {
		return err
	}
	if ready != 0xffffffff && ready&1 != 0 {
		return nil
	}
	img, err := firmware.LoadExternal("mediatek", "mt7610e.bin", "mt7610u.bin")
	if err != nil {
		return err
	}
	return b.upload7610(ctx, img)
}

func (b *usb7610) upload7610(ctx context.Context, img *firmware.Image) error {
	h, payload, err := parseUcode(img.Data)
	if err != nil {
		return fmt.Errorf("%s: %w", img.Source, err)
	}
	if h.ILMLen <= mcuIVBLen || len(payload) != len(img.Data)-32 {
		return fmt.Errorf("%s: invalid MT7610 firmware section lengths", img.Source)
	}
	if err := b.write(MTW_MAC_SYS_CTRL, 0x2c); err != nil {
		return err
	}
	if err := b.update(MTW_USB_DMA_CFG, 0, MTW_USB_TX_EN|MTW_USB_RX_EN|0x20); err != nil {
		return err
	}
	if err := b.ControlOut(1, 1, 0, nil); err != nil {
		return err
	}
	time.Sleep(6 * time.Millisecond)
	if err := b.prepareFCE(); err != nil {
		return err
	}
	if err := b.update(MTW_USB_DMA_CFG, 0, 1<<16); err != nil {
		return err
	}
	if err := b.update(MTW_USB_DMA_CFG, 1<<16, 0); err != nil {
		return err
	}
	if err := b.uploadSection(ctx, mcuIVBLen, payload[mcuIVBLen:h.ILMLen], 0x38f8); err != nil {
		return fmt.Errorf("ILM: %w", err)
	}
	if err := b.uploadSection(ctx, 0x80000, payload[h.ILMLen:], 0x38f8); err != nil {
		return fmt.Errorf("DLM: %w", err)
	}
	if err := b.ControlOut(1, 0x12, 0, payload[:mcuIVBLen]); err != nil {
		return err
	}
	if _, err := b.poll(ctx, MTW_MCU_COM_REG0, func(v uint32) bool { return v&1 != 0 }, time.Second); err != nil {
		return fmt.Errorf("MCU startup: %w", err)
	}
	return b.write(MTW_FCE_PSE_CTRL, 1)
}

func (b *mt76x02USB) uploadSection(ctx context.Context, addr uint32, data []byte, maxTransfer int) error {
	for len(data) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := min(len(data), maxTransfer-8)
		aligned := uint32(n+3) &^ 3
		if err := setFirmwareDMA(b.USB, addr, aligned); err != nil {
			return err
		}
		if err := writeBulk(ctx, b.command, mcuPacket(0, data[:n])); err != nil {
			return err
		}
		idx, err := b.read(MTW_MCU_FW_IDX)
		if err != nil {
			return err
		}
		if err := b.write(MTW_MCU_FW_IDX, idx+1); err != nil {
			return err
		}
		data = data[n:]
		addr += uint32(n)
		time.Sleep(5 * time.Millisecond)
	}
	return nil
}

func setFirmwareDMA(u *usr.USB, addr, size uint32) error {
	for _, p := range [...]regValue{{MTW_MCU_DMA_ADDR, addr}, {MTW_MCU_DMA_LEN, size << 16}} {
		if err := u.ControlOut(0x42, uint16(p.val), uint16(p.reg), nil); err != nil {
			return err
		}
		if err := u.ControlOut(0x42, uint16(p.val>>16), uint16(p.reg+2), nil); err != nil {
			return err
		}
	}
	return nil
}

func (b *mt76x02USB) prepareFCE() error {
	for _, p := range []regValue{{MTW_FCE_PSE_CTRL, 1}, {MTW_TX_CPU_FCE_BASE, 0x400230}, {MTW_TX_CPU_FCE_MAX_COUNT, 1}, {MTW_FCE_PDMA, 0x44}, {MTW_FCE_SKIP_FS, 3}} {
		if err := b.write(uint16(p.reg), p.val); err != nil {
			return err
		}
	}
	return nil
}
