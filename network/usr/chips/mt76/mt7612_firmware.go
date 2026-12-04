// SPDX-License-Identifier: BSD-3-Clause-Clear
// Copyright (C) 2018 Lorenzo Bianconi <lorenzo.bianconi83@gmail.com>
// See LICENSE.mt7610-mcu and PROVENANCE.md.

package mt76

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
	"github.com/google/gousb"
)

const (
	patch7612Name = "mt7662_rom_patch.bin"
	code7612Name  = "mt7662.bin"
)

type images7612 struct {
	patch, ilm, dlm []byte
}

func loadImages7612() (images7612, error) {
	patch, code, err := firmware.LoadExternalPair("mediatek", patch7612Name, code7612Name)
	if err != nil {
		return images7612{}, err
	}
	const patchHeader = 30
	if len(patch.Data) <= patchHeader {
		return images7612{}, fmt.Errorf("%s: missing MT7612 ROM patch body", patch.Source)
	}
	h, sections, err := parseUcode(code.Data)
	if err != nil {
		return images7612{}, fmt.Errorf("%s: %w", code.Source, err)
	}
	if h.DLMLen == 0 || len(sections) != len(code.Data)-32 {
		return images7612{}, fmt.Errorf("%s: invalid MT7612 firmware section lengths", code.Source)
	}
	return images7612{patch.Data[patchHeader:], sections[:h.ILMLen], sections[h.ILMLen:]}, nil
}

// BootMT7612 starts the MCU on one claimed reference adapter. It leaves
// firmware resident for subsequent bring-up and does not start the MAC.
func BootMT7612(ctx context.Context, u *usr.USB) (board MT7612Board, alreadyRunning bool, err error) {
	if err := ctx.Err(); err != nil {
		return board, false, err
	}
	board, err = ReadMT7612Board(u)
	if err != nil {
		return board, false, err
	}
	if u.Intf == nil {
		return board, false, errors.New("MT7612 firmware boot requires a claimed USB interface")
	}
	ep, ok := u.Intf.Setting.Endpoints[ep7610Command]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return board, false, fmt.Errorf("MT7612: missing bulk command endpoint %#02x", ep7610Command)
	}
	command, err := u.Out(ep7610Command)
	if err != nil {
		return board, false, err
	}
	b := mt76x02USB{USB: u, command: command}
	alreadyRunning, err = b.start7612(ctx, board)
	return board, alreadyRunning, err
}

func (b *mt76x02USB) start7612(ctx context.Context, board MT7612Board) (warm bool, err error) {
	ready, err := b.read(MTW_MCU_COM_REG0)
	if err != nil {
		return false, err
	}
	if ready != 0xffffffff && ready&1 != 0 {
		// Bit 1 alone can mean "ROM patch applied" on pre-E3 chips.
		return true, b.wait7612Ready(ctx)
	}

	img, err := loadImages7612()
	if err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// On a failed cold start, clear WLAN enable and clock so a subsequent
	// attempt can restart the device. The Bluetooth function stays separate.
	defer func() {
		if err != nil {
			err = errors.Join(err, b.update(MTW_WLAN_CTRL, MTW_WLAN_EN|MTW_WLAN_CLK_EN, 0))
		}
	}()
	if err := b.powerOn7612(ctx); err != nil {
		return false, fmt.Errorf("MT7612 power on: %w", err)
	}
	macReady := func(v uint32) bool { return v != 0 }
	if _, err := b.poll(ctx, MTW_MAC_VER_ID, macReady, time.Second); err != nil {
		return false, err
	}
	if err := b.patch7612(ctx, board, img.patch); err != nil {
		return false, fmt.Errorf("MT7612 ROM patch: %w", err)
	}
	if err := b.code7612(ctx, board.Revision, img); err != nil {
		return false, fmt.Errorf("MT7612 main firmware: %w", err)
	}
	return false, b.wait7612Ready(ctx)
}

func (b *mt76x02USB) wait7612Ready(ctx context.Context) error {
	if _, err := b.poll(ctx, MTW_WPDMA_GLO_CFG, func(v uint32) bool {
		return v&(MTW_RX_DMA_BUSY|MTW_TX_DMA_BUSY) == 0
	}, 100*time.Millisecond); err != nil {
		return fmt.Errorf("MT7612 DMA busy: %w", err)
	}
	_, err := b.poll(ctx, MTW_MAC_VER_ID, func(v uint32) bool { return v != 0 }, time.Second)
	return err
}

func (b *mt76x02USB) resetMCU7612() error {
	if err := b.ControlOut(1, 1, 0, nil); err != nil {
		return err
	}
	time.Sleep(6 * time.Millisecond)
	return nil
}

func (b *mt76x02USB) patch7612(ctx context.Context, board MT7612Board, patch []byte) (err error) {
	if board.ASIC != 0x7612 {
		// The Bluetooth core on combo silicon shares the patch RAM.
		if _, err := b.poll(ctx, MT_MCU_SEMAPHORE_03, func(v uint32) bool { return v&1 != 0 }, 600*time.Millisecond); err != nil {
			return fmt.Errorf("patch semaphore: %w", err)
		}
		defer func() { err = errors.Join(err, b.write(MT_MCU_SEMAPHORE_03, 1)) }()
	}
	reg, bit := uint16(MTW_MCU_COM_REG0), uint32(2)
	if board.Revision >= MT76XX_REV_E3 {
		reg, bit = MT_MCU_CLOCK_CTL, 1
	}
	v, err := b.read(reg)
	if err != nil {
		return err
	}
	if v != 0xffffffff && v&bit != 0 {
		return nil
	}
	if err := b.writeCFG(MTW_USB_U3DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN|0x20); err != nil {
		return err
	}
	if err := b.resetMCU7612(); err != nil {
		return err
	}
	if err := b.prepareFCE(); err != nil {
		return err
	}
	if err := b.uploadSection(ctx, MT76U_MCU_ROM_PATCH_OFFSET, patch, MCU_ROM_PATCH_MAX_PAYLOAD); err != nil {
		return err
	}
	if err := b.ClassOut(1, 0x12, 0, []byte{0x6f, 0xfc, 0x08, 1, 0x20, 4, 0, 0, 0, 9, 0}); err != nil {
		return err
	}
	if err := b.ClassOut(1, 0x12, 0, []byte{0x6f, 0xfc, 5, 1, 7, 1, 0, 4}); err != nil {
		return err
	}
	time.Sleep(20 * time.Millisecond)
	_, err = b.poll(ctx, reg, func(v uint32) bool { return v&bit != 0 }, 100*time.Millisecond)
	return err
}

func (b *mt76x02USB) code7612(ctx context.Context, rev uint8, img images7612) error {
	if err := b.resetMCU7612(); err != nil {
		return err
	}
	if err := b.writeCFG(MTW_USB_U3DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN|0x20); err != nil {
		return err
	}
	if err := b.prepareFCE(); err != nil {
		return err
	}
	if err := b.uploadSection(ctx, MT76U_MCU_ILM_OFFSET, img.ilm, MCU_FW_URB_MAX_PAYLOAD); err != nil {
		return fmt.Errorf("ILM: %w", err)
	}
	dlm := uint32(MT76U_MCU_DLM_OFFSET)
	if rev >= MT76XX_REV_E3 {
		dlm = MT76U_MCU_DLM_OFFSET_E3
	}
	if err := b.uploadSection(ctx, dlm, img.dlm, MCU_FW_URB_MAX_PAYLOAD); err != nil {
		return fmt.Errorf("DLM: %w", err)
	}
	if err := b.ControlOut(1, 0x12, 0, nil); err != nil {
		return err
	}
	if _, err := b.poll(ctx, MTW_MCU_COM_REG0, func(v uint32) bool { return v&1 != 0 }, 100*time.Millisecond); err != nil {
		return fmt.Errorf("MCU startup: %w", err)
	}
	if err := b.update(MTW_MCU_COM_REG0, 0, 2); err != nil {
		return err
	}
	return b.write(MTW_FCE_PSE_CTRL, 1)
}
