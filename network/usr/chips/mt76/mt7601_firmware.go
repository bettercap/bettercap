package mt76

import (
	"context"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

// The MT7601 boot ROM accepts DMA data records on its in-band command pipe.
// ILM and DLM have different destinations. The reset vector goes over endpoint zero.
func (b *usbBus) startFirmware(ctx context.Context, pipe bulkWriter) error {
	if err := b.write(MTW_USB_DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN); err != nil {
		return err
	}
	v, err := b.read(MTW_MCU_COM_REG0)
	if err != nil || v == 1 {
		return err
	}
	img, err := firmware.LoadExternal("mediatek", firmwareFileName)
	if err != nil {
		return err
	}
	return b.boot7601(ctx, img.Data, pipe)
}

func (b *usbBus) boot7601(ctx context.Context, image []byte, pipe bulkWriter) error {
	h, data, err := parseUcode(image)
	if err != nil {
		return err
	}
	if h.ILMLen <= mcuIVBLen || len(image)-32 != len(data) {
		return fmt.Errorf("MT7601U firmware section lengths do not match the image")
	}
	if err := b.write(0x94c, 0); err != nil {
		return err
	}
	if err := b.write(MTW_FCE_PSE_CTRL, 0); err != nil {
		return err
	}
	if err := b.usb.ControlOut(1, 1, 0, nil); err != nil {
		return err
	}
	time.Sleep(5 * time.Millisecond)
	for _, v := range []regValue{{0xa44, 0}, {0x230, 0x84210}, {0x400, 0x80c00}, {0x800, 1}} {
		if err := b.write(uint16(v.reg), v.val); err != nil {
			return err
		}
	}
	q, err := b.read(MTW_PBF_CFG)
	if err != nil {
		return err
	}
	dma := uint32(MTW_USB_RX_EN | MTW_USB_TX_EN)
	for _, v := range []regValue{
		{MTW_PBF_CFG, q | 15}, {MTW_FCE_PSE_CTRL, 1},
		{MTW_USB_DMA_CFG, dma}, {MTW_USB_DMA_CFG, dma | 1<<19}, {MTW_USB_DMA_CFG, dma},
		{MTW_TX_CPU_FCE_BASE, 0x400230}, {MTW_TX_CPU_FCE_MAX_COUNT, 1}, {MTW_FCE_PDMA, 0x44}, {MTW_FCE_SKIP_FS, 3},
	} {
		if err := b.write(uint16(v.reg), v.val); err != nil {
			return err
		}
	}
	if err := b.upload7601Section(ctx, pipe, mcuIVBLen, data[mcuIVBLen:h.ILMLen]); err != nil {
		return err
	}
	if err := b.upload7601Section(ctx, pipe, 0x80000, data[h.ILMLen:]); err != nil {
		return err
	}
	if err := b.usb.ControlOut(1, 0x12, 0, data[:mcuIVBLen]); err != nil {
		return err
	}
	_, err = pollRegister(ctx, b.read, MTW_MCU_COM_REG0, func(v uint32) bool { return v == 1 }, time.Second)
	return err
}

func (b *usbBus) upload7601Section(ctx context.Context, pipe bulkWriter, addr uint32, data []byte) error {
	for len(data) > 0 {
		n := min(len(data), 0x3800)
		aligned := (n + 3) &^ 3
		if err := setFirmwareDMA(b.usb, addr, uint32(aligned)); err != nil {
			return err
		}
		packet := make([]byte, 4+aligned+4)
		putLE32(packet, uint32(MTW_TXD_MCU)<<16|uint32(n))
		copy(packet[4:], data[:n])
		if err := writeBulk(ctx, pipe, packet); err != nil {
			return err
		}
		idx, err := b.read(MTW_MCU_FW_IDX)
		if err != nil {
			return err
		}
		if err := b.write(MTW_MCU_FW_IDX, idx+1); err != nil {
			return err
		}
		if _, err := pollRegister(ctx, b.read, MTW_MCU_COM_REG1, func(v uint32) bool { return v != 0xffffffff && v>>31 == 1 }, 500*time.Millisecond); err != nil {
			return fmt.Errorf("MT7601U DMA at %#x: %w", addr, err)
		}
		addr += uint32(n)
		data = data[n:]
	}
	return nil
}
