package rtl8812au

import "time"

// Release the WLAN power domain from suspend, then wait for the automatic
// MAC power-on sequence before switching the antenna and LNA pins to WLAN.
func (r *registerIO) powerOn8821() {
	r.update8(R92C_APS_FSMCO+1, 0x88, 0)
	r.update8(R92C_GPIO_INTM+2, 1, 0)
	r.update8(R92C_APS_FSMCO+1, 0x18, 0)
	r.update8(R92C_LDOA15_CTRL, 0, 1)
	r.update8(0x67, 0x10, 0)
	time.Sleep(time.Millisecond)
	r.update8(R92C_SYS_ISO_CTRL, 0x20, 0)
	r.update8(R92C_APS_FSMCO+1, 0x1c, 0)
	r.poll(R92C_APS_FSMCO+2, 1, 2, 2, time.Second)
	r.update8(R92C_APS_FSMCO+2, 0, 1)
	r.update8(R92C_APS_FSMCO+1, 0x98, 0)
	r.update8(R92C_APS_FSMCO+1, 0, 1)
	r.poll(R92C_APS_FSMCO+1, 1, 1, 0, time.Second)
	r.update8(R92C_LEDCFG3, 0, 1)
	r.update8(0x67, 0, 0x30)
	r.update8(0x25, 0x40, 0)
	r.update8(R92C_GPIO_INTM+1, 0, 2)
	r.update8(0x63, 0, 2)
	r.update8(0x62, 2, 0)
	r.update8(R92C_HSIMR, 0, 1)
	r.update8(R92C_HSIMR+2, 0, 2)
	r.write8(R92C_APE_PLL_CTRL_EXT+2, 0x82)
	r.update8(R92C_AFE_MISC, 0, 0x40)
}

func (b Board) setBand8821(r *registerIO, five bool) {
	// One antenna is shared between the bands through a WLAN-controlled DPDT.
	var band, mux, polarity, txPath, cckPath uint32 = 1, 0x7777, 0, 1, 1
	if five {
		band, mux, txPath, cckPath = 2, 0x5747, 0, 15
	} else if b.Amplifier2G.ExternalLNA {
		mux, polarity = 0x7272, 1<<20
	}
	r.update32(R92C_LEDCFG0, 3<<23, 1<<24)
	r.update32(0xcb4, 0x300000ff, band<<28|0x77)
	r.update32(0xcb0, 0xf7f7, mux)
	r.update32(0xcb4, 0x00500000, polarity)
	if five {
		r.update8(R12A_CCK_CHECK, 0, 0x80)
	}
	r.update32(R12A_OFDMCCK_EN, 3<<28, 3<<28)
	r.update32(0xc1c, 0xf00, (band-1)<<8)
	r.update32(R12A_TX_PATH, 0xf0, txPath<<4)
	r.update32(R12A_CCK_RX_PATH, 0x0f000000, cckPath<<24)
	if !five {
		r.update8(R12A_CCK_CHECK, 0x80, 0)
	}
}

func singlePathAmps(pa, lna, paMask byte) Amplifiers {
	return Amplifiers{ExternalPA: pa != 0xff && pa&paMask != 0, ExternalLNA: lna != 0xff && lna&8 != 0}
}
