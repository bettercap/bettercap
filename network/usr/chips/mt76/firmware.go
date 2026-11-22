package mt76

import (
	"encoding/binary"
	"fmt"
)

// MT7601U firmware. The blob starts with the ucode header, then the 0x40 byte
// IVB (initialization vector block), then the ILM/DLM payload that is uploaded
// to the MCU in chunks.
const mcuIVBLen = 0x40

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
