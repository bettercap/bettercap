// SPDX-License-Identifier: ISC
package mt7663u

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	n9CommonTrailerSize = 36
	n9RegionTrailerSize = 40
	patchHeaderSize     = 30 // struct mt7615_patch_hdr

	mcuCmdExtCID       = 0xed
	mcuCmdFWScatter    = 0xee
	mcuBaseTargetReq   = 0x01
	mcuBaseFWStartReq  = 0x02
	mcuBasePatchFinish = 0x07
	mcuBasePatchSem    = 0x10
	mcuPacketID        = 0xa0
	mcuTxPortMCU       = 1
	mcuQueueQ0         = 0
	mcuQueueFWDL       = 0x1e
	mcuTxTypeCMD       = 2
	mcuTxTypeFW        = 3
	mcuCmdHeaderLen    = 64
	maxFWChunk         = 2048
	fwStartOverride    = 1 << 0
	fwStartDlyCal      = 1 << 1
	fwFeatureOverride  = 1 << 5
	dlModeNeedRsp      = 1 << 31
	dlModeEncrypt      = 1 << 0
	dlModeResetSecIV   = 1 << 3
)

type fwRegion struct {
	addr uint32
	data []byte
	feat byte
}

// parseN9Regions parses the MT7663 N9 firmware v3 trailer.
func parseN9Regions(fw []byte) ([]fwRegion, error) {
	if len(fw) < n9CommonTrailerSize {
		return nil, errors.New("mt7663u: truncated N9 firmware")
	}
	base := len(fw) - n9CommonTrailerSize
	nregion := int(fw[base+2])
	if nregion == 0 || nregion > 8 {
		return nil, fmt.Errorf("mt7663u: invalid N9 region count %d", nregion)
	}
	regionArea := nregion * n9RegionTrailerSize
	if base < regionArea {
		return nil, errors.New("mt7663u: N9 trailers exceed firmware size")
	}
	var regions []fwRegion
	offset := 0
	for i := 0; i < nregion; i++ {
		start := base - (nregion-i)*n9RegionTrailerSize
		if start < 0 || start+n9RegionTrailerSize > len(fw) {
			return nil, errors.New("mt7663u: invalid N9 region trailer")
		}
		t := fw[start : start+n9RegionTrailerSize]
		addr := binary.LittleEndian.Uint32(t[16:])
		size := binary.LittleEndian.Uint32(t[20:])
		if size == 0 || offset+int(size) > start {
			return nil, fmt.Errorf("mt7663u: invalid N9 region %d size %d", i, size)
		}
		regions = append(regions, fwRegion{addr: addr, data: fw[offset : offset+int(size)], feat: t[24]})
		offset += int(size)
	}
	return regions, nil
}

// parsePatch validates the 30-byte mt7615_patch_hdr and returns the patch body.
func parsePatch(fw []byte) ([]byte, error) {
	if len(fw) <= patchHeaderSize {
		return nil, errors.New("mt7663u: truncated ROM patch image")
	}
	return fw[patchHeaderSize:], nil
}

func nextMCUSeq(seq byte) byte {
	seq = (seq + 1) & 0xf
	if seq == 0 {
		seq = 1
	}
	return seq
}

// buildMCUCommand builds the USB-framed mt7615_mcu_txd message. The 4-byte USB
// length prefix counts the 64-byte MCU descriptor plus payload, and the
// trailer pad rounds up to 4 bytes plus an additional 4 zero bytes.
func buildMCUCommand(cmd uint32, payload []byte, seq byte) ([]byte, error) {
	if len(payload)+mcuCmdHeaderLen > 0xffff {
		return nil, errors.New("mt7663u: MCU message too large")
	}
	msgLen := mcuCmdHeaderLen + len(payload)
	buf := make([]byte, 4+msgLen)
	binary.LittleEndian.PutUint32(buf[:4], uint32(msgLen))
	txd := buf[4 : 4+mcuCmdHeaderLen]
	qidx := uint32(mcuQueueQ0)
	pktFmt := uint32(mcuTxTypeCMD)
	if cmd == mcuCmdFWScatter {
		qidx = mcuQueueFWDL
		pktFmt = mcuTxTypeFW
	}
	binary.LittleEndian.PutUint32(txd[0:], uint32(msgLen&0xffff)|uint32(mcuTxPortMCU)<<31|qidx<<26)
	binary.LittleEndian.PutUint32(txd[4:], 1<<15|uint32(1)<<13|pktFmt<<24)
	binary.LittleEndian.PutUint16(txd[32:], uint16(len(payload)+32))
	binary.LittleEndian.PutUint16(txd[34:], uint16(mcuTxPortMCU<<15|int(qidx)<<10))
	cid := byte(cmd & 0xff)
	extCID := byte((cmd >> 8) & 0xff)
	txd[36] = cid
	txd[37] = mcuPacketID
	if extCID != 0 || cmd&(1<<18) != 0 {
		if cmd&(1<<16) != 0 {
			txd[38] = 0 // MCU_Q_QUERY
		} else {
			txd[38] = 1 // MCU_Q_SET
		}
		if extCID != 0 {
			txd[43] = 1
		}
	} else {
		txd[38] = 3 // MCU_Q_NA
	}
	txd[39] = seq
	txd[41] = extCID
	txd[42] = 0 // MCU_S2D_H2N
	copy(buf[4+mcuCmdHeaderLen:], payload)
	pad := (4-msgLen%4)%4 + 4
	buf = append(buf, make([]byte, pad)...)
	return buf, nil
}

func buildMCUFWScatter(payload []byte, seq byte) ([]byte, error) {
	if len(payload) == 0 {
		return nil, errors.New("mt7663u: invalid firmware chunk length")
	}
	return buildMCUCommand(mcuCmdFWScatter, payload, seq)
}
