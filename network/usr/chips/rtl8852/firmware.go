// SPDX-License-Identifier: BSD-3-Clause
// Firmware framing follows Linux rtw89/fw.c and rtw89/usb.c for AX devices.
package rtl8852

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

const (
	h2cDescSize       = 24 // sizeof(struct rtw89_txwd_body) for RTL8852A/B
	h2cHeaderSize     = 8
	fwdlChunkSize     = 2020 // FWDL_SECTION_PER_PKT_LEN
	fwdlSectionMax    = 10
	fwdlSecurityType  = 9
	fwdlSecuritySize  = 512
	fwdlChecksumSize  = 8
	fwdlMaxHeaderSize = 48 + fwdlSectionMax*16
	fwdlRtw89DMAH2C   = 12
	fwdlRtw89Magic    = 0xff
	fwdlNormalType    = 1
)

var mssSignature = []byte{0x4d, 0x53, 0x53, 0x4b, 0x50, 0x4f, 0x4f, 0x4c}

type fwSection struct {
	addr uint32
	kind byte
	data []byte
}

type fwImage struct {
	hdrVer   byte
	header   []byte // base header sent to firmware, PART_SIZE patched
	sections []fwSection
}

func (f family) firmwareNames() []string {
	if f == family8852B {
		return []string{"rtw8852b_fw-1.bin", "rtw8852b_fw.bin"}
	}
	return []string{"rtw8852a_fw.bin"}
}

func loadFirmware(f family) ([]byte, error) {
	var lastErr error
	for _, name := range f.firmwareNames() {
		img, err := firmware.Load(name, nil, "rtw89")
		if err == nil {
			if len(img.Data) < 32 {
				return nil, errors.New("RTL8852: truncated firmware image")
			}
			return img.Data, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func selectMFW(data []byte, cut byte) ([]byte, error) {
	if len(data) < 16 || data[0] != fwdlRtw89Magic {
		return data, nil
	}
	n := int(data[1])
	if n == 0 || 16+n*16 > len(data) {
		return nil, errors.New("RTL8852: malformed multi-firmware container")
	}
	bestOff, bestSize := -1, uint32(0)
	bestCv := -1
	for i := 0; i < n; i++ {
		off := 16 + i*16
		cv := data[off]
		typ := data[off+1]
		mp := data[off+2]
		shift := binary.LittleEndian.Uint32(data[off+4:])
		size := binary.LittleEndian.Uint32(data[off+8:])
		if typ != fwdlNormalType || mp != 0 || int(shift)+int(size) > len(data) || size == 0 {
			continue
		}
		if bestCv < 0 || int(cv) <= int(cut) && (bestCv > int(cut) || int(cv) > bestCv) {
			bestCv, bestOff, bestSize = int(cv), int(shift), size
		}
	}
	if bestOff < 0 {
		return nil, errors.New("RTL8852: no normal firmware in multi-firmware container")
	}
	return data[bestOff : bestOff+int(bestSize)], nil
}

func parseFormattedMSS(content []byte, secLen int, dspChecksum bool) (int, error) {
	if secLen < 0 || secLen+32 > len(content) {
		return 0, errors.New("RTL8852: truncated MSS header")
	}
	// The MSS pool header starts after the section data; key_sign_len lives
	// at offset 60 of the section content union.
	hdr := content[secLen:]
	if !bytes.Equal(hdr[:8], mssSignature) {
		return 0, errors.New("RTL8852: wrong MSS signature")
	}
	rmpFmt := hdr[20]
	defen := hdr[16]
	devMax := hdr[21]
	keyPairs := binary.LittleEndian.Uint16(hdr[22:])
	custMax := binary.LittleEndian.Uint16(hdr[24:])
	keyMax := binary.LittleEndian.Uint16(hdr[26:])
	keyRawOff := binary.LittleEndian.Uint32(hdr[12:])
	if rmpFmt != 0 {
		return 0, fmt.Errorf("RTL8852: unsupported MSS remap format %d", rmpFmt)
	}
	rmpSize := int(keyMax) * int(custMax) * int(devMax) >> 3
	if defen != 0 {
		rmpSize += 8
	}
	if uint32(rmpSize+32) != keyRawOff {
		return 0, errors.New("RTL8852: invalid MSS key offset")
	}
	keySignLen := 0
	if len(content) >= 62 {
		keySignLen = int(binary.LittleEndian.Uint16(content[60:])) >> 2
	}
	if keySignLen == 0 {
		keySignLen = 512
	}
	if dspChecksum {
		keySignLen += fwdlChecksumSize
	}
	return 32 + rmpSize + int(keyPairs)*keySignLen, nil
}

// parseFirmware parses a legacy or multi-firmware rtw89 image. The returned
// header is the trimmed base header with the per-packet size patched, ready
// for the FWDL header packet.
func parseFirmware(data []byte, cut byte) (*fwImage, error) {
	data, err := selectMFW(data, cut)
	if err != nil {
		return nil, err
	}
	if len(data) < 32 {
		return nil, errors.New("RTL8852: truncated firmware header")
	}
	hdrVer := data[15]
	if hdrVer > 1 {
		return nil, fmt.Errorf("RTL8852: unsupported firmware header version %d", hdrVer)
	}
	baseHdrOff := 32
	if hdrVer == 1 {
		baseHdrOff = 48
	}
	nsec := int(data[25])
	if nsec == 0 || nsec > fwdlSectionMax {
		return nil, fmt.Errorf("RTL8852: invalid firmware section count %d", nsec)
	}
	baseHdrLen := baseHdrOff + nsec*16
	if baseHdrLen > len(data) {
		return nil, errors.New("RTL8852: truncated firmware section headers")
	}
	hdrLen := baseHdrLen
	dyn := data[30]&1 != 0
	if dyn {
		if hdrVer == 0 {
			hdrLen = int(data[14])
		} else {
			hdrLen = int(binary.LittleEndian.Uint16(data[22:]))
		}
		if hdrLen < baseHdrLen || hdrLen > len(data) || binary.LittleEndian.Uint32(data[baseHdrLen:]) != uint32(hdrLen-baseHdrLen) {
			return nil, errors.New("RTL8852: invalid dynamic firmware header length")
		}
	}
	dspChecksum := hdrVer == 1 && data[27]&1 != 0
	cursor := hdrLen
	var sections []fwSection
	for i := 0; i < nsec; i++ {
		off := baseHdrOff + i*16
		w0 := binary.LittleEndian.Uint32(data[off:])
		w1 := binary.LittleEndian.Uint32(data[off+4:])
		w2 := binary.LittleEndian.Uint32(data[off+8:])
		kind := byte((w1 >> 24) & 0xf)
		size := int(w1 & 0xffffff)
		if w1&(1<<28) != 0 {
			size += fwdlChecksumSize
		}
		addr := w0
		if hdrVer == 0 {
			addr &= 0x1fffffff
		}
		extra := 0
		if kind == fwdlSecurityType {
			mssc := w2
			if hdrVer == 1 {
				mssc &= 0xff
			}
			if mssc&0xff == 0xff {
				if cursor+size > len(data) {
					return nil, errors.New("RTL8852: firmware security section exceeds image")
				}
				extra, err = parseFormattedMSS(data[cursor:], size, dspChecksum)
				if err != nil {
					return nil, err
				}
			} else {
				extra = int(mssc) * fwdlSecuritySize
				if dspChecksum {
					extra += int(mssc) * fwdlChecksumSize
				}
			}
		}
		if cursor+size+extra > len(data) {
			return nil, errors.New("RTL8852: firmware section exceeds image")
		}
		sections = append(sections, fwSection{addr: addr, kind: kind, data: bytes.Clone(data[cursor : cursor+size])})
		cursor += size + extra
	}
	if cursor != len(data) {
		return nil, fmt.Errorf("RTL8852: firmware image has %d trailing bytes", len(data)-cursor)
	}
	header := bytes.Clone(data[:baseHdrLen])
	binary.LittleEndian.PutUint16(header[28:], uint16(fwdlChunkSize))
	return &fwImage{hdrVer: hdrVer, header: header, sections: sections}, nil
}

func buildFWDesc(payloadLen int, fwdl bool, seq uint16) []byte {
	desc := make([]byte, h2cDescSize)
	body0 := uint32(fwdlRtw89DMAH2C) << 16
	if fwdl {
		body0 |= 1 << 20 // FW_DL
	}
	binary.LittleEndian.PutUint32(desc, body0)
	binary.LittleEndian.PutUint32(desc[8:], uint32(payloadLen&0x3fff))
	binary.LittleEndian.PutUint32(desc[12:], uint32(seq&0xfff))
	return desc
}

func buildH2CPacket(payload []byte, fwdl bool, seq uint16) []byte {
	pktLen := len(payload)
	if (h2cDescSize+pktLen)%512 == 0 {
		pktLen += 4
	}
	buf := make([]byte, h2cDescSize+pktLen)
	copy(buf, buildFWDesc(pktLen, fwdl, seq))
	copy(buf[h2cDescSize:], payload)
	return buf
}

func buildFirmwareHeaderPacket(img *fwImage) []byte {
	// fwcmd_hdr: DEL_TYPE=H2C(0), CAT=MAC(1), CLASS=FWDL(3), FUNC=FWHDR_DL(0)
	hdr0 := uint32(1) | uint32(3)<<2
	hdr1 := uint32(len(img.header) + h2cHeaderSize)
	payload := make([]byte, h2cHeaderSize+len(img.header))
	binary.LittleEndian.PutUint32(payload, hdr0)
	binary.LittleEndian.PutUint32(payload[4:], hdr1&0x3fff)
	copy(payload[h2cHeaderSize:], img.header)
	seq := uint16(0)
	if len(payload) >= 24 {
		seq = binary.LittleEndian.Uint16(payload[22:]) >> 4
	}
	return buildH2CPacket(payload, false, seq)
}

func buildFirmwareChunkPacket(chunk []byte) []byte {
	seq := uint16(0)
	if len(chunk) >= 24 {
		seq = binary.LittleEndian.Uint16(chunk[22:]) >> 4
	}
	return buildH2CPacket(chunk, true, seq)
}

func writePacket(ctx context.Context, write bulkWrite, pkt []byte) error {
	n, err := write(ctx, pkt)
	if err == nil && n != len(pkt) {
		err = io.ErrShortWrite
	}
	return err
}

func uploadFirmware(ctx context.Context, write bulkWrite, img *fwImage) error {
	if img == nil || len(img.header) == 0 {
		return errors.New("RTL8852: empty firmware image")
	}
	if err := writePacket(ctx, write, buildFirmwareHeaderPacket(img)); err != nil {
		return err
	}
	for _, sec := range img.sections {
		for off := 0; off < len(sec.data); off += fwdlChunkSize {
			end := min(off+fwdlChunkSize, len(sec.data))
			if err := writePacket(ctx, write, buildFirmwareChunkPacket(sec.data[off:end])); err != nil {
				return err
			}
		}
	}
	return nil
}
