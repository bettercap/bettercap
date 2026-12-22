package rtw88

import (
	"embed"
	"encoding/binary"
	"errors"
	"fmt"
)

// Generated from the dual-licensed Realtek rtw88 tables. See tables.LICENSE.
//
//go:embed tables/rtl8822c_*.bin
var phy8822C embed.FS

// A headline's low byte selects the RFE. The high nibble selects the cut.
// Exact matches take precedence over all-cut and most-recent revisions.
func target8822C(raw []byte, cut, rfe byte) (target uint32, start int, err error) {
	if len(raw) == 0 || len(raw)%8 != 0 {
		return 0, 0, errors.New("malformed RTL8822C receiver table")
	}
	best := -1
	for start < len(raw) {
		word := binary.LittleEndian.Uint32(raw[start:])
		if word>>28 != 15 {
			break
		}
		start += 8
		frontEnd, rev := byte(word), byte(word>>24)&15
		rank := -1
		switch {
		case frontEnd == rfe && rev == cut:
			rank = 64
		case frontEnd == rfe && rev == 15:
			rank = 63
		case frontEnd == rfe:
			rank = 16 + int(rev)
		case frontEnd == 255:
			rank = int(rev)
		}
		if rank > best {
			best, target = rank, word&0x0fffffff
		}
	}
	if start > 0 && best < 0 {
		return 0, 0, fmt.Errorf("no RTL8822C receiver program for cut %d, RFE %d", cut, rfe)
	}
	return target, start, nil
}

func select8822C(data []byte, cut, rfe byte) ([]phyWord, error) {
	target, pos, err := target8822C(data, cut, rfe)
	if err != nil {
		return nil, err
	}
	var rows []phyWord
	var condition uint32
	matched, found := true, false
	for ; pos < len(data); pos += 8 {
		address := binary.LittleEndian.Uint32(data[pos:])
		switch address >> 28 {
		case 8, 9:
			condition = address & 0xfffffff
		case 4:
			matched = !found && target == condition
			found = found || matched
		case 10:
			if !found {
				return nil, errors.New("unmatched RTL8822C receiver table branch")
			}
			matched = false
		case 11:
			matched, found = true, false
		default:
			if matched {
				rows = append(rows, phyWord{address, binary.LittleEndian.Uint32(data[pos+4:])})
			}
		}
	}
	return rows, nil
}

var tableNames8822C = [...]string{"bb", "agc", "cal_init", "rf_a", "rf_b"}

type programs8822C [len(tableNames8822C)][]phyWord

func (b Board8822CU) programs() (programs8822C, error) {
	var tables programs8822C
	for i, name := range tableNames8822C {
		data, err := phy8822C.ReadFile("tables/rtl8822c_" + name + ".bin")
		if err != nil {
			return tables, err
		}
		tables[i], err = select8822C(data, b.Cut, b.RFE)
		if err != nil {
			return tables, fmt.Errorf("%s: %w", name, err)
		}
	}
	return tables, nil
}
