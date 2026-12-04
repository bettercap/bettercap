package mt792x

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"strings"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

type region struct {
	addr, mode uint32
	data       []byte
}

type images struct {
	patch, ram    []region
	start         uint32
	version, date string
}

func loadImages(f Family) (images, error) {
	vendor, patch, ram := "mediatek", "WIFI_MT7961_patch_mcu_1_2_hdr.bin", "WIFI_RAM_CODE_MT7961_1.bin"
	if f == MT7925AU {
		vendor, patch, ram = "mediatek/mt7925", "WIFI_MT7925_PATCH_MCU_1_1_hdr.bin", "WIFI_RAM_CODE_MT7925_1_1.bin"
	}
	a, b, err := firmware.LoadExternalPair(vendor, patch, ram)
	if err != nil {
		return images{}, err
	}
	return parseImages(f, a.Data, b.Data)
}

func parseImages(f Family, patch, ram []byte) (images, error) {
	if f != MT7921AU && f != MT7925AU {
		return images{}, fmt.Errorf("unsupported %s", f)
	}
	p, err := patchRegions(f, patch)
	if err != nil {
		return images{}, fmt.Errorf("%s ROM patch: %w", f, err)
	}
	i, err := ramRegions(f, ram)
	if err != nil {
		return images{}, fmt.Errorf("%s RAM firmware: %w", f, err)
	}
	i.patch = p
	return i, nil
}

func patchRegions(f Family, data []byte) ([]region, error) {
	if len(data) < PATCH_HDR_SIZE {
		return nil, errors.New("short header")
	}
	be := binary.BigEndian
	count := be.Uint32(data[44:])
	if count == 0 || count > 16 {
		return nil, fmt.Errorf("invalid section count %d", count)
	}
	tableEnd := PATCH_HDR_SIZE + int(count)*PATCH_SEC_SIZE
	if tableEnd > len(data) {
		return nil, errors.New("short section table")
	}
	var result []region
	for i := range int(count) {
		d := data[PATCH_HDR_SIZE+i*PATCH_SEC_SIZE:]
		if be.Uint32(d)&PATCH_SEC_TYPE_MASK != PATCH_SEC_TYPE_INFO {
			continue
		}
		off, size := uint64(be.Uint32(d[4:])), uint64(be.Uint32(d[8:]))
		addr, length, info := be.Uint32(d[12:]), uint64(be.Uint32(d[16:])), be.Uint32(d[20:])
		if off < uint64(tableEnd) || length == 0 || length > size || off+size > uint64(len(data)) || uint64(addr)+length > 1<<32 {
			return nil, fmt.Errorf("section %d exceeds its file or device bounds", i)
		}
		mode := uint32(DL_MODE_NEED_RSP)
		if f == MT7925AU && info != PATCH_SEC_NOT_SUPPORT {
			switch info >> 24 {
			case 0:
			case PATCH_SEC_ENC_TYPE_AES:
				mode |= DL_MODE_ENCRYPT | DL_MODE_RESET_SEC_IV | (info << 1 & DL_MODE_KEY_IDX)
			case PATCH_SEC_ENC_TYPE_SCRAMBLE:
				mode |= DL_MODE_ENCRYPT | DL_MODE_RESET_SEC_IV | DL_CONFIG_ENCRY_MODE_SEL
			default:
				return nil, fmt.Errorf("unknown section encryption %#x", info)
			}
		}
		result = append(result, region{addr, mode, data[off : off+length]})
	}
	if len(result) == 0 {
		return nil, errors.New("no downloadable sections")
	}
	return result, nil
}

func ramRegions(f Family, data []byte) (images, error) {
	le := binary.LittleEndian
	if len(data) < FW_TRAILER_SIZE {
		return images{}, errors.New("short trailer")
	}
	trailerOff := len(data) - FW_TRAILER_SIZE
	t := data[trailerOff:]
	chip := byte(0x0d)
	if f == MT7925AU {
		chip = 0x18
	}
	if t[0] != chip {
		return images{}, fmt.Errorf("firmware chip %#x, expected %#x", t[0], chip)
	}
	count := int(t[2])
	if count < 1 || count > 16 || count*FW_REGION_SIZE > trailerOff {
		return images{}, errors.New("invalid region table")
	}
	if crc32.ChecksumIEEE(data[:len(data)-4]) != le.Uint32(t[32:]) {
		return images{}, errors.New("firmware CRC mismatch")
	}
	table := trailerOff - count*FW_REGION_SIZE
	img := images{version: strings.TrimRight(string(t[7:17]), "\x00 "), date: strings.TrimRight(string(t[17:32]), "\x00 ")}
	offset := 0
	for i := range count {
		d := data[table+i*FW_REGION_SIZE:]
		addr, length, flags := le.Uint32(d[16:]), le.Uint32(d[20:]), d[24]
		if uint64(length) > uint64(table-offset) {
			return images{}, fmt.Errorf("region %d exceeds data", i)
		}
		payload := data[offset : offset+int(length)]
		offset += int(length)
		if flags&FW_FEATURE_NON_DL != 0 {
			continue
		}
		if length == 0 || uint64(addr)+uint64(length) > 1<<32 {
			return images{}, fmt.Errorf("invalid region %d", i)
		}
		if flags&FW_FEATURE_OVERRIDE_ADDR != 0 {
			img.start = addr
		}
		mode := uint32(DL_MODE_NEED_RSP)
		if f == MT7925AU {
			mode |= uint32(flags) & DL_MODE_KEY_IDX
			if flags&FW_FEATURE_SET_ENCRYPT != 0 {
				mode |= DL_MODE_ENCRYPT | DL_MODE_RESET_SEC_IV
			}
			if flags&FW_FEATURE_ENCRY_MODE != 0 {
				mode |= DL_CONFIG_ENCRY_MODE_SEL
			}
		}
		img.ram = append(img.ram, region{addr, mode, payload})
	}
	if len(img.ram) == 0 {
		return images{}, errors.New("no downloadable RAM regions")
	}
	// Newer images store release information between the last payload and the
	// region table. Its two 16-byte delimiters and size word are outside RAM.
	if offset < table {
		info := data[offset:table]
		const marker = "################"
		if len(info) < 36 || string(info[:16]) != marker || string(info[len(info)-16:]) != marker || uint64(le.Uint32(info[16:])) != uint64(len(info)-36) {
			return images{}, errors.New("invalid firmware release information")
		}
	}
	return img, nil
}
