// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Factory contains the parts of the factory configuration needed by the two receivers.
type Factory struct {
	Address                net.HardwareAddr
	RFE, CrystalCap, RXNSS byte
	Gain                   [2][5]int8 // 2 GHz CCK, OFDM, 5 GHz low, middle and high
	GainValid              bool
	TrimValid              bool
	PATrim, PADTrim        [2]byte
}

func (r *registers) efuseAccess(cut byte, enable bool) {
	if enable {
		r.clear(R_BE_WL_BT_PWR_CTRL, B_BE_BT_DISN_EN)
		r.poll(R_BE_IC_PWR_STATE, 4, B_BE_WHOLE_SYS_PWR_STE_MASK, field(B_BE_WHOLE_SYS_PWR_STE_MASK, MAC_AX_SYS_ACT), 50*time.Microsecond, 5*time.Millisecond)
		r.update(R_BE_PMC_DBG_CTRL2, 1, 0, B_BE_SYSON_DIS_PMCR_BE_WRMSK)
		if cut != CHIP_CAV {
			r.update(R_BE_SYS_ISO_CTRL, 2, 0, B_BE_PWC_EV2EF_S)
			r.wait(time.Millisecond)
			r.update(R_BE_SYS_ISO_CTRL, 2, 0, B_BE_PWC_EV2EF_B)
			r.update(R_BE_SYS_ISO_CTRL, 2, B_BE_ISO_EB2CORE, 0)
		}
		r.set(R_BE_EFUSE_CTRL_2_V1, B_BE_EF_BURST)
		return
	}
	if cut != CHIP_CAV {
		r.update(R_BE_SYS_ISO_CTRL, 2, 0, B_BE_ISO_EB2CORE)
		r.update(R_BE_SYS_ISO_CTRL, 2, B_BE_PWC_EV2EF_B, 0)
		r.wait(time.Millisecond)
		r.update(R_BE_SYS_ISO_CTRL, 2, B_BE_PWC_EV2EF_S, 0)
	}
	r.update(R_BE_PMC_DBG_CTRL2, 1, B_BE_SYSON_DIS_PMCR_BE_WRMSK, 0)
	r.clear(R_BE_EFUSE_CTRL_2_V1, B_BE_EF_BURST)
	r.set(R_BE_WL_BT_PWR_CTRL, B_BE_BT_DISN_EN)
}

func (r *registers) readEfuse(cut byte, start uint32, buf []byte) {
	if r.err != nil {
		return
	}
	r.efuseAccess(cut, true)
	for i := 0; i < len(buf) && r.err == nil; i += 4 {
		r.write(R_BE_EFUSE_CTRL, 4, field(B_BE_EF_ADDR_MASK, start+uint32(i)))
		r.poll(R_BE_EFUSE_CTRL, 4, B_BE_EF_RDY, B_BE_EF_RDY, time.Microsecond, time.Second)
		binary.LittleEndian.PutUint32(buf[i:i+4], r.read(R_BE_EFUSE_CTRL_1_V1, 4))
	}
	// Restore isolation even if cancellation or a failed transfer interrupted the dump.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.ctx), time.Second)
	defer cancel()
	cleanup := registers{ctx: ctx, u: r.u}
	cleanup.efuseAccess(cut, false)
	r.err = errors.Join(r.err, cleanup.err)
}

func (r *registers) firmwareCut(cut byte) byte {
	var data [4]byte
	r.readEfuse(cut, EF_FV_OFSET_BE_V1&^3, data[:])
	if ecv := byte(unpack(EF_CV_MASK, uint32(data[EF_FV_OFSET_BE_V1&3]))); ecv != EF_CV_INV && r.err == nil {
		cut = ecv
	}
	r.readEfuse(cut, EFUSE_SEC_BE_START, data[:])
	if selector := binary.LittleEndian.Uint16(data[EFUSE_SB_CRYP_SEL_ADDR-EFUSE_SEC_BE_START:]); selector != EFUSE_SB_CRYP_SEL_DEFAULT && r.err == nil {
		r.err = fmt.Errorf("RTL8922AU firmware signing selector %#04x needs a matching key set", selector)
	}
	return cut
}

func rfPage(physical []byte) ([]byte, error) {
	page := bytes.Repeat([]byte{0xff}, EFUSE_RF_BLOCK_SIZE)
	if len(physical) < SEC_CTRL_EFUSE_SIZE {
		return nil, io.ErrUnexpectedEOF
	}
	for data := physical[SEC_CTRL_EFUSE_SIZE:]; len(data) > 0; {
		if data[0] == 0xff {
			break
		}
		if len(data) < 3 {
			return nil, io.ErrUnexpectedEOF
		}
		if data[1] == 0xff || data[2] == 0xff {
			break
		}
		header := uint32(data[0])<<16 | uint32(data[1])<<8 | uint32(data[2])
		data = data[3:]
		base := int(unpack(EFUSE_HDR_OFFSET_MASK, header)) * 8
		for word := range 4 {
			if header&(1<<word) != 0 {
				continue
			}
			if len(data) < 2 {
				return nil, io.ErrUnexpectedEOF
			}
			offset := base + 2*word
			if unpack(EFUSE_HDR_PAGE_MASK, header) == EFUSE_RF_BLOCK_OFFSET>>16 && offset+2 <= len(page) {
				copy(page[offset:offset+2], data[:2])
			}
			data = data[2:]
		}
	}
	return page, nil
}

func (r *registers) factory(cut byte) (Factory, error) {
	var f Factory
	if ok := r.read(R_BE_SYS_WL_EFUSE_CTRL, 2) & B_BE_AUTOLOAD_SUS; r.err != nil {
		return f, r.err
	} else if ok == 0 {
		return f, errors.New("RTL8922AU factory eFuse failed autoload")
	}
	physical := make([]byte, PHYSICAL_EFUSE_SIZE)
	r.readEfuse(cut, 0, physical)
	if r.err != nil {
		return f, r.err
	}
	rf, err := rfPage(physical)
	if err != nil {
		return f, fmt.Errorf("RTL8922AU RF eFuse: %w", err)
	}
	f.Address = make(net.HardwareAddr, 6)
	for i := 0; i < len(f.Address); i += 2 {
		binary.LittleEndian.PutUint16(f.Address[i:], uint16(r.read(R_BE_EFUSE_USB_MACADDR+uint32(i), 2)))
	}
	f.RFE = rf[EFUSE_RFE_TYPE_OFST]
	f.CrystalCap = rf[EFUSE_XTAL_K_OFST]
	allFF, allZero := true, true
	for path, base := range [...]int{EFUSE_RX_GAIN_A_OFST, EFUSE_RX_GAIN_B_OFST} {
		for i, band := range [...]int{1, 0, 2, 3, 4} {
			v := rf[base+i]
			allFF = allFF && v == 0xff
			allZero = allZero && v == 0
			f.Gain[path][band] = int8(v & 0x7f)
			if v&0x80 != 0 {
				f.Gain[path][band] = -f.Gain[path][band]
			}
		}
	}
	f.GainValid = !allFF && !allZero
	var cap [PHYCAP_SIZE]byte
	r.readEfuse(cut, PHYCAP_ADDR, cap[:])
	f.TrimValid = cap[PHYCAP_PA_PAD_CHECK_OFST-PHYCAP_ADDR] != 0xff
	for i := range 2 {
		f.PATrim[i] = cap[paBiasOffsets[i]-PHYCAP_ADDR]
		f.PADTrim[i] = cap[padBiasOffsets[i]-PHYCAP_ADDR]
	}
	return f, r.err
}
