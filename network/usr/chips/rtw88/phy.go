package rtw88

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"iter"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

type phyWord struct{ addr, value uint32 }

type radioTables [3][]phyWord // AGC, RF path A, RF path B

const calibrationName = "rtl8822bu-calibration.bin"
const calibrationSHA256 = "13230294e4da1262656f6bd433e4b2cccfbf9418c661e07c52cb389b601d59ce"

func (b Board) hasEmbeddedPHY() bool { return (uint32(1)<<b.RFE)&phyRFEMask != 0 }

func (b Board) radioTables() (radioTables, error) {
	tables := radioTables{agc8822B[:], rfA8822B[:], rfB8822B[:]}
	if b.hasEmbeddedPHY() {
		return tables, nil
	}
	if b.RFE != 12 && b.RFE != 18 && b.RFE != 19 {
		return radioTables{}, fmt.Errorf("RTL8822BU has no verified radio tables for RFE %d", b.RFE)
	}
	img, err := firmware.Load(calibrationName, nil, "rtw88")
	if err != nil {
		return radioTables{}, fmt.Errorf("RTL8822BU RFE %d requires calibration: %w", b.RFE, err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(img.Data)) != calibrationSHA256 {
		return radioTables{}, fmt.Errorf("RTL8822BU calibration %s differs from the verified profile", img.Source)
	}
	// The verified image contains only replacements for values at existing
	// table indices. Keep the shared embedded programs immutable across radios.
	var copied [3]bool
	for i := 0; i < len(img.Data); i += 8 {
		row := img.Data[i : i+8]
		if row[0] != b.RFE || row[1]&(1<<b.Cut) == 0 {
			continue
		}
		table := row[1] >> 6
		if !copied[table] {
			tables[table] = slices.Clone(tables[table])
			copied[table] = true
		}
		tables[table][binary.LittleEndian.Uint16(row[2:])].value = binary.LittleEndian.Uint32(row[4:])
	}
	return tables, nil
}

// The predicates in Realtek's tables select the silicon cut, package, bus and
// RF front end. Each IF/ELSEIF selector precedes a separate evaluation word.
func (b Board) program(words []phyWord) iter.Seq[phyWord] {
	return b.programForPackage(words, 7)
}

func (b Board) programForPackage(words []phyWord, pkg byte) iter.Seq[phyWord] {
	if pkg == 0 {
		pkg = 15
	}
	return func(yield func(phyWord) bool) {
		cut := uint32(b.Cut)
		if cut == 0 {
			cut = 15
		}
		board := cut<<24 | uint32(pkg)<<12 | 2<<8 | uint32(b.RFE)
		active, taken := true, false
		var selector uint32
		for _, row := range words {
			switch row.addr >> 28 {
			case 8, 9:
				selector = row.addr
			case 4:
				active = !taken && byte(selector) == b.RFE
				for _, mask := range [...]uint32{0xf000000, 0xf000, 0xf00} {
					if selector&mask != 0 && (selector^board)&mask != 0 {
						active = false
					}
				}
				taken = taken || active
			case 10:
				active = !taken
			case 11:
				active, taken = true, false
			default:
				if active && !yield(row) {
					return
				}
			}
		}
	}
}

func (r *registers) initPHY(b Board, tables radioTables) {
	if r.err != nil {
		return
	}
	// Keep the MAC transmit and receive gates closed during RF calibration.
	r.update(reg_cr, 1, macGates, 0)
	for row := range b.program(mac8822B[:]) {
		r.write(uint16(row.addr), 1, row.value)
		if r.err != nil {
			return
		}
	}
	if b.RFE == 12 {
		r.update(reg_afe_ctrl1+1, 1, 2, 2) // crystal trim for the two-layer PCB
	}
	r.update(reg_sys_func_en, 1, 3, 3)
	r.update(reg_rf_ctrl, 1, 7, 7)
	r.update(reg_wlrf1, 4, 7<<24, 7<<24)
	r.update(0x808, 4, 3<<28, 0)
	for _, table := range [][]phyWord{bb8822B[:], tables[0]} {
		for row := range b.program(table) {
			r.write(uint16(row.addr), 4, row.value)
			if r.err != nil {
				return
			}
		}
	}
	crystal := uint32(b.CrystalCap & 0x3f)
	r.update(0x24, 4, 0x7e000000, crystal<<25)
	r.update(0x28, 4, 0x7e, crystal<<1)
	for path, table := range tables[1:] {
		r.loadRF(path, b.program(table), 0xcff)
	}
	r.update(0x808, 4, 3<<28, 3<<28)
}

func (r *registers) loadRF(path int, program iter.Seq[phyWord], verifyMask uint32) {
	var synth uint32
	for row := range program {
		switch row.addr {
		case 0xfe:
			r.delay(100 * time.Microsecond)
		case 0xffe:
			r.delay(50 * time.Millisecond)
		default:
			r.rfWrite(path, byte(row.addr), row.value)
			if row.addr == 0x18 {
				synth = row.value
			}
			// A USB register transfer itself takes longer than the SIPI 1 us setup.
		}
		if r.err != nil {
			return
		}
	}
	// RF18 exposes the programmed channel and bandwidth in the direct read
	// window. A missing second RF chain must fail the diagnostic.
	r.poll(uint16(0x2800+path*0x400+0x18*4), 4, verifyMask, synth&verifyMask, 100*time.Millisecond)
}
