package rtw88

import (
	"fmt"
	"iter"
	"time"
)

type phyWord struct{ addr, value uint32 }

func (b Board) hasPHYProgram() bool { return (uint32(1)<<b.RFE)&phyRFEMask != 0 }

// The predicates in Realtek's tables select the silicon cut, package, bus and
// RF front end. Each IF/ELSEIF selector precedes a separate evaluation word.
func (b Board) program(words []phyWord) iter.Seq[phyWord] {
	return func(yield func(phyWord) bool) {
		cut := uint32(b.Cut)
		if cut == 0 {
			cut = 15
		}
		board := cut<<24 | 7<<12 | 2<<8 | uint32(b.RFE)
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

func (r *registers) initPHY(b Board) {
	if r.err != nil {
		return
	}
	if !b.hasPHYProgram() {
		r.err = fmt.Errorf("RTL8822BU has no verified radio tables for RFE %d", b.RFE)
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
	r.update(reg_sys_func_en, 1, 3, 3)
	r.update(reg_rf_ctrl, 1, 7, 7)
	r.update(reg_wlrf1, 4, 7<<24, 7<<24)
	r.update(0x808, 4, 3<<28, 0)
	for _, table := range [][]phyWord{bb8822B[:], agc8822B[:]} {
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
	for path, table := range [][]phyWord{rfA8822B[:], rfB8822B[:]} {
		var synth uint32
		for row := range b.program(table) {
			switch row.addr {
			case 0xfe:
				r.delay(100 * time.Microsecond)
			case 0xffe:
				r.delay(50 * time.Millisecond)
			default:
				r.write(uint16(0xc90+path*0x200), 4, row.addr<<20|row.value&0xfffff)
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
		const channelAndBW = 0xcff
		r.poll(uint16(0x2800+path*0x400+0x18*4), 4, channelAndBW, synth&channelAndBW, 100*time.Millisecond)
	}
	r.update(0x808, 4, 3<<28, 3<<28)
}
