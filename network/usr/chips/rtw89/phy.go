// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

type regPair struct{ addr, value uint32 }

// PHY tables use a directory of (front-end, silicon cut) pairs followed by
// register writes and IF/ELIF/CHECK records. Select the program before touching hardware.
func (e element) program(rfe, cut byte) ([]regPair, error) {
	if len(e.data) == 0 || len(e.data)%8 != 0 {
		return nil, fmt.Errorf("invalid RTL8922AU PHY table %d", e.id)
	}
	get := func(data []byte) uint32 { return binary.LittleEndian.Uint32(data) }
	data := e.data
	target := get(data) & 0x0fffffff
	best := -1
	headers := 0
	for len(data) >= 8 && get(data)>>28 == PHY_HEADLINE_VALID {
		key := get(data) & 0x0fffffff
		front, revision := byte(key>>16), byte(key)
		rank := -1
		switch {
		case key == uint32(rfe)<<16|uint32(cut):
			rank = 1024
		case key == uint32(rfe)<<16|PHY_COND_DONT_CARE:
			rank = 1023
		case front == rfe:
			rank = 256 + int(revision)
		case front == PHY_COND_DONT_CARE:
			rank = int(revision)
		}
		if rank >= 0 && (rank > best || (rank == best && rank < 1023)) {
			best, target = rank, key
		}
		headers++
		data = data[8:]
	}
	if headers > 0 && best < 0 {
		return nil, fmt.Errorf("RTL8922AU table %d has no program for RFE %d cut %d", e.id, rfe, cut)
	}
	program := make([]regPair, 0, len(data)/8)
	var branch uint32
	active, found := true, false
	for len(data) > 0 {
		addr, value := get(data), get(data[4:])
		data = data[8:]
		switch addr >> 28 {
		case PHY_COND_BRANCH_IF, PHY_COND_BRANCH_ELIF:
			branch = addr & 0x0fffffff
		case PHY_COND_CHECK:
			active = !found && branch == target
			found = found || active
		case PHY_COND_BRANCH_ELSE:
			if !found {
				return nil, fmt.Errorf("RTL8922AU table %d missing branch for target %#x", e.id, target)
			}
			active = false
		case PHY_COND_BRANCH_END:
			active, found = true, false
		default:
			if active {
				program = append(program, regPair{addr, value})
			}
		}
	}
	return program, nil
}

type phyTables struct {
	bb, gain, nctl []regPair
	radio          [2]struct {
		path int
		regs []regPair
	}
}

func (fw bundle) phyTables(rfe, cut byte, aid uint16) (phyTables, error) {
	var result phyTables
	for _, id := range [...]uint32{RTW89_FW_ELEMENT_ID_BB_REG, RTW89_FW_ELEMENT_ID_BB_GAIN, RTW89_FW_ELEMENT_ID_RF_NCTL, RTW89_FW_ELEMENT_ID_RADIO_A, RTW89_FW_ELEMENT_ID_RADIO_B} {
		e, err := fw.registerTable(id, aid)
		if err != nil {
			return result, err
		}
		prog, err := e.program(rfe, cut)
		if err != nil {
			return result, err
		}
		switch id {
		case RTW89_FW_ELEMENT_ID_BB_REG:
			result.bb = prog
		case RTW89_FW_ELEMENT_ID_BB_GAIN:
			result.gain = prog
		case RTW89_FW_ELEMENT_ID_RF_NCTL:
			result.nctl = prog
		default:
			slot := int(e.selector[0])
			if slot > 1 || result.radio[slot].regs != nil {
				return result, fmt.Errorf("RTL8922AU radio element %d has invalid slot %d", id, slot)
			}
			result.radio[slot].regs = prog
			result.radio[slot].path = int(id - RTW89_FW_ELEMENT_ID_RADIO_A)
		}
	}
	return result, nil
}

// Only PHY registers in the banked pages are mirrored for the second PHY.
func phyAddress(addr uint32, phy int) uint32 {
	page := addr >> 8
	if phy == 1 && ((page >= 4 && page <= 15) || (page >= 0x20 && page <= 0x2b) || (page >= 0x40 && page <= 0x4f) || (page >= 0x60 && page <= 0x6f) || (page >= 0xe4 && page <= 0xe5) || (page >= 0xe8 && page <= 0xed)) {
		addr += 0x1000
	}
	return addr + CR_BASE_BE
}

func (r *registers) bbField(phy int, addr, mask, value uint32) {
	reg := phyAddress(addr, phy)
	if mask == 0xffffffff {
		r.write(reg, 4, value)
	} else {
		r.update(reg, 4, mask, field(mask, value))
	}
}

func (r *registers) baseband(program []regPair, phy int) {
	delays := [...]time.Duration{time.Microsecond, 5 * time.Microsecond, 50 * time.Microsecond, time.Millisecond, 5 * time.Millisecond, 50 * time.Millisecond}
	for _, reg := range program {
		if r.err != nil {
			return
		}
		if reg.addr >= 0xf9 && reg.addr <= 0xfe {
			r.wait(delays[reg.addr-0xf9])
		} else if reg.value != BYPASS_CR_DATA {
			r.write(phyAddress(reg.addr, phy), 4, reg.value)
		}
	}
}

func (r *registers) rfRead(path int, addr uint32) uint32 {
	if addr&RTW89_RF_ADDR_ADSEL_MASK != 0 {
		return r.read(CR_BASE_BE+rfBase[path]+(addr&0xff)*4, 4) & RFREG_MASK
	}
	cmd := CR_BASE_BE + hwsiRead[path]
	status := CR_BASE_BE + hwsiStatus[path]
	r.update(cmd, 4, B_HWSI_ADD_CTL_MASK, field(B_HWSI_ADD_CTL_MASK, 1))
	r.poll(status, 4, B_HWSI_BUSY, 0, time.Microsecond, 3800*time.Microsecond)
	r.update(cmd, 4, B_HWSI_ADD_MASK, field(B_HWSI_ADD_MASK, addr))
	r.set(cmd, B_HWSI_ADD_RD)
	r.wait(2 * time.Microsecond)
	r.poll(status, 4, B_HWSI_VAL_RDONE, B_HWSI_VAL_RDONE, time.Microsecond, 3800*time.Microsecond)
	value := r.read(status, 4) & RFREG_MASK
	r.clear(cmd, B_HWSI_ADD_POLL_MASK)
	return value
}

func (r *registers) rfWrite(path int, addr, mask, value uint32) {
	if addr&RTW89_RF_ADDR_ADSEL_MASK != 0 {
		r.bbField(0, rfBase[path]+(addr&0xff)*4, mask&RFREG_MASK, value)
		return
	}
	if mask != RFREG_MASK {
		value = r.rfRead(path, addr)&^mask | field(mask, value)
	}
	r.poll(CR_BASE_BE+hwsiStatus[path], 4, B_HWSI_BUSY, 0, time.Microsecond, 3800*time.Microsecond)
	r.write(CR_BASE_BE+hwsiWrite[path], 4, addr&B_HWSI_DATA_ADDR|field(B_HWSI_DATA_VAL, value))
}

type firmwareCommands struct {
	r     *registers
	write writeFirmware
	seq   byte
}

func (h *firmwareCommands) send(category, class, function byte, ack uint32, payload []byte) {
	if h.r.err != nil {
		return
	}
	total := H2C_HEADER_LEN + len(payload)
	if total > H2C_HDR_TOTAL_LEN_MASK {
		h.r.err = errors.New("oversized RTL8922AU firmware command")
		return
	}
	p := make([]byte, total)
	binary.LittleEndian.PutUint32(p, field(H2C_HDR_CAT_MASK, uint32(category))|field(H2C_HDR_CLASS_MASK, uint32(class))|field(H2C_HDR_FUNC_MASK, uint32(function))|field(H2C_HDR_H2C_SEQ_MASK, uint32(h.seq)))
	binary.LittleEndian.PutUint32(p[4:], uint32(total)|ack)
	copy(p[H2C_HEADER_LEN:], payload)
	h.r.bulkFirmware(h.write, firmwarePacket(p, RTW89_CORE_RX_TYPE_H2C))
	if h.r.err == nil {
		h.seq++
	}
}

func (h *firmwareCommands) radioTables(t *phyTables) {
	for _, slot := range t.radio {
		entries := make([]byte, 0)
		for _, reg := range slot.regs {
			if h.r.err != nil {
				return
			}
			if reg.addr == 0xfe {
				h.r.wait(50 * time.Millisecond)
				continue
			}
			h.r.rfWrite(slot.path, reg.addr, RFREG_MASK, reg.value)
			if reg.addr >= 0x100 {
				entries = binary.LittleEndian.AppendUint32(entries, reg.addr<<20|reg.value)
			}
		}
		if len(entries) > 4*RTW89_H2C_RF_PAGE_SIZE*RTW89_H2C_RF_PAGE_NUM {
			h.r.err = errors.New("RTL8922AU radio table exceeds firmware page capacity")
			return
		}
		for page := byte(0); len(entries) > 0; page++ {
			n := min(len(entries), 4*RTW89_H2C_RF_PAGE_SIZE)
			h.send(H2C_CAT_OUTSRC, byte(H2C_CL_OUTSRC_RF_REG_A+slot.path), page, 0, entries[:n])
			entries = entries[n:]
		}
	}
}

type phyField struct{ reg, mask, value uint32 }

func (r *registers) basebandPostInit() {
	for phy := range 2 {
		if phy == 0 {
			r.set(R_BE_FEN_RST_ENABLE, B_BE_BOOT_RDY0)
		}
		r.set(R_BE_FEN_RST_ENABLE, [...]uint32{B_BE_FEN_BBPLAT_RSTB, B_BE_FEN_BB1PLAT_RSTB}[phy])
		r.bbField(0, R_BBCLK, B_CLK_640M, 1)
		r.bbField(0, R_TXSCALE, B_TXFCTR_EN, 0)
		for _, f := range [...]phyField{
			{R_TXFCTR, B_TXFCTR_THD, 0x200}, {R_SLOPE, B_EHT_RATE_TH, 0xa}, {R_BEDGE, B_HE_RATE_TH, 0xa},
			{R_BEDGE2, B_HT_VHT_TH, 0xaaa}, {R_BEDGE, B_EHT_MCS14, 1}, {R_BEDGE2, B_EHT_MCS15, 1},
			{R_BEDGE3, B_EHTTB_EN, 0}, {R_BEDGE3, B_HEERSU_EN, 0}, {R_BEDGE3, B_HEMU_EN, 0}, {R_BEDGE3, B_TB_EN, 0},
			{R_SU_PUNC, B_SU_PUNC_EN, 1}, {R_BEDGE5, B_HWGEN_EN, 1}, {R_BEDGE5, B_PWROFST_COMP, 1},
			{R_MAG_AB, B_BY_SLOPE, 1}, {R_MAG_A, B_MGA_AEND, 0xe0}, {R_MAG_AB, B_MAG_AB, 0xe0c000},
			{R_SLOPE, B_SLOPE_A, 0x3fe0}, {R_SLOPE, B_SLOPE_B, 0x3fe0}, {R_SC_CORNER, B_SC_CORNER, 0x200},
		} {
			r.bbField(0, f.reg, f.mask, f.value)
			r.bbField(1, f.reg, f.mask, f.value)
		}
		r.bbField(phy, R_UDP_COEEF, B_UDP_COEEF, 0)
		r.bbField(phy, R_UDP_COEEF, B_UDP_COEEF, 1)
	}
}

func (r *registers) nctl(program []regPair) {
	for _, f := range [...]phyField{
		{R_GOTX_IQKDPK_C0, B_GOTX_IQKDPK, 3}, {R_GOTX_IQKDPK_C1, B_GOTX_IQKDPK, 3},
		{R_IQKDPK_HC, B_IQKDPK_HC, 1}, {R_CLK_GCK, B_CLK_GCK, 0xfffff}, {R_IOQ_IQK_DPK, B_IOQ_IQK_DPK_CLKEN, 3},
		{R_IQK_DPK_RST, B_IQK_DPK_RST, 1}, {R_IQK_DPK_PRST, B_IQK_DPK_PRST, 1}, {R_IQK_DPK_PRST_C1, B_IQK_DPK_PRST, 1},
		{R_TXRFC, B_TXRFC_RST, 1}, {R_IQK_DPK_RST_C1, B_IQK_DPK_RST, 1}, {R_TXRFC_C1, B_TXRFC_RST, 1},
	} {
		r.bbField(0, f.reg, f.mask, f.value)
	}
	r.baseband(program, 0)
}
