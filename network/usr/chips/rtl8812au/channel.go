package rtl8812au

import "fmt"

var channels = []int{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14,
	36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165,
}

func (c chip) channels() []int {
	if len(chips[c].bands) == 1 && chips[c].bands[0] == 2 {
		return channels[:14]
	}
	return channels
}

// Pin functions and signal polarity for the two front ends on each board.
type pins struct{ mux, polarity uint32 }

var frontEndPins = [...][2]pins{
	{{0x77777777, 0}, {0x77337717, 0x010}},
	{{0x77777777, 0}, {0x77337717, 0}},
	{{0x77777777, 0}, {0x77337777, 0x010}},
	{{0x54337770, 0x010}, {0x54337717, 0x010}},
	{{0x77777777, 1}, {0x77337777, 0x010}},
	{{0x77777777, 0}, {0x77337777, 0x010}},
	{{0x07772770, 0x77}, {0x07737717, 0x77}},
}

func (b Board) frontEndBand(r *registerIO, band int) {
	if int(b.RFE) >= len(frontEndPins) {
		r.err = fmt.Errorf("rtl8812au: unknown RF front end %d", b.RFE)
		return
	}
	p := frontEndPins[b.RFE][band]
	for path := range 2 {
		mux := uint16(0xcb0 + path*0x200)
		switch {
		case b.RFE == 5 && path == 0:
			// The other pins are shared on this board.
			r.write8(mux+2, byte(p.mux>>16))
			r.update8(mux+7, 1, byte(band))
		case b.RFE == 6:
			r.write32(mux, p.mux)
			r.write32(mux+4, p.polarity)
		default:
			r.write32(mux, p.mux)
			r.update32(mux+4, 0x3ff00000, p.polarity<<20)
		}
	}
	if b.RFE == 3 {
		r.update32(R12A_ANTSEL_SW, 0x303, 1)
	}
}

func (b Board) setBand(r *registerIO, five bool) {
	if b.chip == rtl8821 {
		b.setBand8821(r, five)
		return
	}
	var band int
	var threshold, txPath, cckPath uint32 = 0x17, 1, 1
	if five {
		r.update8(R12A_CCK_CHECK, 0, 0x80)
		band, threshold, txPath, cckPath = 1, 0x15, 0, 15
	}
	r.update32(R12A_OFDMCCK_EN, 3<<28, 3<<28)
	r.update32(R12A_BW_INDICATION, 3, uint32(band+1))
	r.update32(R12A_PWED_TH, 0x3e00e, threshold<<13|8)
	r.update32(R12A_TXAGC_TABLE_SELECT, 3, uint32(band))
	b.frontEndBand(r, band)
	r.update32(R12A_TX_PATH, 0xf0, txPath<<4)
	r.update32(R12A_CCK_RX_PATH, 0x0f000000, cckPath<<24)
	if !five {
		r.update8(R12A_CCK_CHECK, 0x80, 0)
	}
}

func (b Board) fixSpur(r *registerIO, ch int) {
	if b.chip == rtl8821 {
		return
	}
	var sample, doubled uint32 = 2, 0
	if ch == 13 || ch == 14 {
		sample, doubled = 3, 1
	}
	if b.Cut == 2 {
		r.update32(R12A_RFMOD, 0xf00, 2<<10|sample<<8)
		r.update32(R12A_ADC_BUF_CLK, 1<<30, doubled<<30)
	} else if ch <= 14 {
		r.update32(R12A_RFMOD, 0x300, sample<<8)
	}
}

func (b Board) tune(r *registerIO, ch int, changeBand bool) {
	if b.chip == rtl8814 {
		b.tune8814(r, ch, changeBand)
		return
	}
	if b.chip == rtl8192fu {
		b.tune92F(r, ch)
		return
	}
	if b.chip == rtl8192eu {
		b.tune92E(r, ch)
		return
	}
	if b.chip == rtl8188ftv {
		b.tune88F(r, ch)
		return
	}
	if b.chip == rtl8192cu {
		b.tune92C(r, ch)
		return
	}
	if b.chip == rtl8188 {
		b.tune8188(r, ch)
		return
	}
	if changeBand {
		b.setBand(r, ch > 14)
	}
	var center, rfBand uint32
	switch {
	case ch <= 14:
		center = 0x96a
	case ch <= 48:
		center, rfBand = 0x494, 0x10100
	case ch <= 64:
		center, rfBand = 0x453, 0x10100
	case ch <= 116:
		center, rfBand = 0x452, 0x30100
	case ch <= 140:
		center, rfBand = 0x412, 0x30100
	default:
		center, rfBand = 0x412, 0x50100
	}
	r.update32(R12A_FC_AREA, 0x1ffe0000, center<<17)
	for path := range chips[b.chip].radios {
		b.updateRF(r, path, 0x18, 0x70300, rfBand)
		b.fixSpur(r, ch)
		b.updateRF(r, path, 0x18, 255, uint32(ch))
	}
	r.write16(R92C_WMAC_TRXPTCL_CTL, r.read16(R92C_WMAC_TRXPTCL_CTL)&^0x180)
	r.write8(R12A_DATA_SEC, 0)
	r.update32(R12A_RFMOD, 0x003003c3, 0x00300200)
	r.update32(R12A_ADC_BUF_CLK, 1<<30, 0)
	peak := uint32(7)
	if b.chip == rtl8821 {
		peak = 8
	}
	r.update32(R12A_L1_PEAK_TH, 0x03c00000, peak<<22)
	b.fixSpur(r, ch)
	// The 20 MHz bandwidth latch uses both ports even on the single-chain part.
	for path := range 2 {
		b.updateRF(r, path, 0x18, 0xc00, 0xc00)
	}
}
