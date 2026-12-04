package rtw89

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

//go:embed firmware/rtw8922a_fw-4.bin
var embeddedFW []byte

type element struct {
	id       uint32
	aid      uint16
	selector [8]byte
	data     []byte
}
type bundle struct {
	normal, baseband suit
	cut              uint8
	elements         []element
}
type suit struct {
	header   []byte
	sections [][]byte
	part     int
}
type FirmwareInfo struct {
	Cut                      uint8
	Version                  [4]byte
	WLANSections, BBSections int
	Elements                 int
}

func loadBundle(cut uint8) (bundle, error) {
	img, err := firmware.Load("rtw8922a_fw-4.bin", embeddedFW, "rtw89")
	if err != nil {
		return bundle{}, err
	}
	return parseBundle(img.Data, cut)
}

// FirmwareForCut checks both processor images and the table directory.
func FirmwareForCut(cut uint8) (FirmwareInfo, error) {
	fw, err := loadBundle(cut)
	if err != nil {
		return FirmwareInfo{}, err
	}
	version := [4]byte(fw.normal.header[4:8])
	return FirmwareInfo{fw.cut, version, len(fw.normal.sections), len(fw.baseband.sections), len(fw.elements)}, nil
}

func parseBundle(data []byte, cut uint8) (bundle, error) {
	le := binary.LittleEndian
	if len(data) < 16 || data[0] != RTW89_MFW_SIG {
		return bundle{}, errors.New("RTL8922AU needs a multi-firmware container")
	}
	count := int(data[1])
	start := 16 + count*16
	if count == 0 || start > len(data) {
		return bundle{}, errors.New("invalid RTL8922AU firmware directory")
	}
	end := start
	var fw bundle
	var normal, bb []byte
	for i := range count {
		d := data[16+i*16:]
		off, size := uint64(le.Uint32(d[4:])), uint64(le.Uint32(d[8:]))
		if off < uint64(start) || size == 0 || off+size > uint64(len(data)) {
			return bundle{}, fmt.Errorf("firmware entry %d out of bounds", i)
		}
		end = max(end, int(off+size))
		if d[1] == RTW89_FW_NORMAL && d[2] == 0 && d[0] <= cut && (normal == nil || d[0] > fw.cut) {
			fw.cut = d[0]
			normal = data[off : off+size]
		}
	}
	if normal == nil {
		return bundle{}, fmt.Errorf("no RTL8922AU WLAN firmware for cut %d", cut)
	}
	for p := (end + 15) &^ 15; p < len(data); {
		if len(data)-p < FW_ELEMENT_HDR_SIZE {
			return bundle{}, errors.New("truncated RTL8922AU firmware element")
		}
		d := data[p:]
		n := uint64(le.Uint32(d[4:]))
		if n > uint64(len(d)-FW_ELEMENT_HDR_SIZE) {
			return bundle{}, fmt.Errorf("firmware element at %#x exceeds container", p)
		}
		elem := element{le.Uint32(d), le.Uint16(d[12:]), [8]byte(d[24:32]), d[32 : 32+n]}
		fw.elements = append(fw.elements, elem)
		if elem.id == RTW89_FW_ELEMENT_ID_BBMCU0 && elem.selector[0] <= cut && bb == nil {
			bb = elem.data
		}
		p = (p + 32 + int(n) + 15) &^ 15
	}
	var err error
	if fw.normal, err = parseSuit(normal); err != nil {
		return bundle{}, fmt.Errorf("RTL8922AU WLAN firmware: %w", err)
	}
	if fw.baseband, err = parseSuit(bb); err != nil {
		return bundle{}, fmt.Errorf("RTL8922AU baseband firmware: %w", err)
	}
	return fw, nil
}

// Signed sections may have a trailing signature pool. Pool bytes are file
// metadata. Locate the next section without including the pool in a USB chunk.
func poolSize(data, section []byte, count byte, dsp bool) (uint64, error) {
	signature := uint64(FWDL_SECURITY_SIGLEN)
	extra := uint64(0)
	if dsp {
		extra = FWDL_SECURITY_CHKSUM_LEN
	}
	if count != FORMATTED_MSSC {
		return uint64(count) * (signature + extra), nil
	}
	if len(data) < MSS_POOL_HDR_LEN || len(section) < 62 || !bytes.Equal(data[:8], []byte("MSSKPOOL")) {
		return 0, errors.New("invalid firmware signature pool")
	}
	le := binary.LittleEndian
	mapping := uint64(le.Uint16(data[26:])) * uint64(le.Uint16(data[24:])) * uint64(data[21]) / 8
	if data[16] != 0 {
		mapping += FWDL_MSS_POOL_DEFKEYSETS_SIZE
	}
	if n := le.Uint16(section[60:]) >> 2; n != 0 {
		signature = uint64(n)
	}
	return MSS_POOL_HDR_LEN + mapping + uint64(le.Uint16(data[22:]))*(signature+extra), nil
}

func parseSuit(data []byte) (suit, error) {
	le := binary.LittleEndian
	if len(data) < 48 {
		return suit{}, io.ErrUnexpectedEOF
	}
	if id := le.Uint16(data[2:]); id != 0x8922 || data[15] != 1 {
		return suit{}, fmt.Errorf("firmware chip %#04x header version %d", id, data[15])
	}
	w6, w7 := le.Uint32(data[24:]), le.Uint32(data[28:])
	count := int(w6&FW_HDR_V1_W6_SEC_NUM_MASK) >> 8
	part := int(w7 & FW_HDR_V1_W7_PART_SIZE_MASK)
	hdrLen := 48 + 16*count
	if count == 0 || part <= 0 || part+RTW89_USB_MOD512_PADDING > BE_RXD_RPKT_LEN_MASK || hdrLen > len(data) {
		return suit{}, errors.New("invalid firmware section directory")
	}
	start := hdrLen
	if w7&FW_HDR_V1_W7_DYN_HDR != 0 {
		start = int(le.Uint16(data[22:]))
	}
	if start < hdrLen || start > len(data) {
		return suit{}, errors.New("invalid dynamic firmware header")
	}
	fw := suit{part: part, header: bytes.Clone(data[:48])}
	secureSeen := false
	for i := range count {
		d := data[48+i*16 : 48+(i+1)*16]
		w := le.Uint32(d[4:])
		n := int(w & FWSECTION_HDR_V1_W1_SEC_SIZE_MASK)
		if w&FWSECTION_HDR_V1_W1_CHECKSUM != 0 {
			n += FWDL_SECTION_CHKSUM_LEN
		}
		if n > len(data)-start {
			return suit{}, fmt.Errorf("section %d exceeds firmware", i)
		}
		sec := data[start : start+n]
		start += n
		keep := true
		if w>>24&15 == FWDL_SECURITY_SECTION_TYPE {
			pool, err := poolSize(data[start:], sec, d[8], w6&FW_HDR_V1_W6_DSP_CHKSUM != 0)
			if err != nil {
				return suit{}, err
			}
			if pool > uint64(len(data)-start) {
				return suit{}, errors.New("truncated signature pool")
			}
			start += int(pool)
			if d[8] == FORMATTED_MSSC {
				keep = !secureSeen
				secureSeen = true
			}
		}
		if keep {
			fw.sections = append(fw.sections, sec)
			fw.header = append(fw.header, d...)
		}
	}
	if start != len(data) {
		return suit{}, errors.New("firmware section lengths leave trailing bytes")
	}
	le.PutUint32(fw.header[24:], w6&^FW_HDR_V1_W6_SEC_NUM_MASK|uint32(len(fw.sections))<<8)
	return fw, nil
}

func (fw bundle) registerTable(id uint32, aid uint16) (element, error) {
	for _, e := range fw.elements {
		if e.id == id && (e.aid == 0 || e.aid == aid) {
			if len(e.data)%8 != 0 {
				return element{}, fmt.Errorf("incomplete RTL8922AU register table %d", id)
			}
			return e, nil
		}
	}
	return element{}, fmt.Errorf("no RTL8922AU register table %d for analog ID %#04x", id, aid)
}
