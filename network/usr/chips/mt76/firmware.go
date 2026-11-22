package mt76

import (
	"encoding/binary"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

// MT7601U firmware. The blob starts with the ucode header, then the 0x40 byte
// IVB (initialization vector block), then the ILM/DLM payload that is uploaded
// to the MCU in chunks.
const (
	mcuIVBLen      = 0x40
	firmwareChunk  = 0x2c44
	firmwareOffset = 0x40
)

// The firmware is deliberately NOT embedded. MediaTek's redistribution terms
// grant use "for devices containing MediaTek chipsets" but forbid distributing
// the files "in any other form which would require these files themselves to be
// covered by the terms of the GNU General Public License" - bettercap is
// GPL-3.0, so shipping the blob inside the binary is not allowed. Unlike the
// Ralink family (binary redistribution allowed with notice), this one has to
// stay external: distro /lib/firmware or BETTERCAP_WIFI_FIRMWARE.
const firmwareFileName = "mt7601u.bin"

type ucodeHeader struct {
	ILMLen    uint32
	DLMLen    uint32
	BuildVer  uint16
	FWVer     uint16
	Pad       [4]byte
	BuildTime [16]byte
}

// parseUcode ports the header validation in mtw_load_microcode().
func parseUcode(data []byte) (ucodeHeader, []byte, error) {
	var hdr ucodeHeader

	if len(data) < 32 {
		return hdr, nil, fmt.Errorf("mt76: firmware header too short (%d bytes)", len(data))
	}

	hdr.ILMLen = binary.LittleEndian.Uint32(data[0:4])
	hdr.DLMLen = binary.LittleEndian.Uint32(data[4:8])
	hdr.BuildVer = binary.LittleEndian.Uint16(data[8:10])
	hdr.FWVer = binary.LittleEndian.Uint16(data[10:12])
	copy(hdr.Pad[:], data[12:16])
	copy(hdr.BuildTime[:], data[16:32])

	if hdr.ILMLen < mcuIVBLen {
		return hdr, nil, fmt.Errorf("mt76: invalid ILM length %d", hdr.ILMLen)
	}

	need := 32 + uint64(hdr.ILMLen) + uint64(hdr.DLMLen)
	if need > uint64(len(data)) {
		return hdr, nil, fmt.Errorf("mt76: firmware payload too short (%d < %d)", len(data), need)
	}

	// The upload starts right after the header, with the IVB first.
	return hdr, data[32:need], nil
}

// chunkPayload splits the firmware the way ucode_write() does.
func chunkPayload(payload []byte) [][]byte {
	var chunks [][]byte
	for len(payload) > 0 {
		n := firmwareChunk
		if n > len(payload) {
			n = len(payload)
		}
		chunks = append(chunks, payload[:n])
		payload = payload[n:]
	}
	return chunks
}

// fwFrame wraps a firmware chunk in the MCU DMA descriptor.
func fwFrame(chunk []byte) []byte {
	buf := make([]byte, 4+len(chunk))
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(chunk)))
	binary.LittleEndian.PutUint16(buf[2:4], MTW_TXD_DATA|MTW_TXD_MCU)
	copy(buf[4:], chunk)
	return buf
}

// ucodeSetup ports mtw_ucode_setup().
func (d *Driver) ucodeSetup() error {
	if err := d.write(MTW_USB_DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN); err != nil {
		return err
	}
	for _, kv := range [][2]uint32{
		{MTW_FCE_PSE_CTRL, 1},
		{MTW_TX_CPU_FCE_BASE, 0x400230},
		{MTW_TX_CPU_FCE_MAX_COUNT, 1},
		{MTW_MCU_FW_IDX, 1},
		{MTW_FCE_PDMA, 0x44},
		{MTW_FCE_SKIP_FS, 3},
	} {
		if err := d.write(uint16(kv[0]), kv[1]); err != nil {
			return err
		}
	}
	return nil
}

// loadFirmware resolves the blob through the shared policy (no embedded
// fallback for this vendor), validates the header and uploads the payload.
func (d *Driver) loadFirmware() error {
	img, err := firmware.Load(firmwareFileName, nil, "mediatek")
	if err != nil {
		return fmt.Errorf("mt76: %w (MediaTek's license does not allow bettercap to embed this blob)", err)
	}

	hdr, payload, err := parseUcode(img.Data)
	if err != nil {
		return fmt.Errorf("mt76: %s: %w", img.Source, err)
	}

	if err := d.uploadFirmware(payload); err != nil {
		return err
	}

	_ = hdr
	return nil
}

// uploadFirmware ports the transfer part of mtw_ucode_write().
func (d *Driver) uploadFirmware(payload []byte) error {
	if err := d.ucodeSetup(); err != nil {
		return err
	}

	for _, chunk := range chunkPayload(payload) {
		if err := d.bus.writeFW(fwFrame(chunk)); err != nil {
			return fmt.Errorf("mt76: firmware upload failed: %w", err)
		}
	}

	return nil
}
