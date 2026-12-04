package rtl8187

import (
	"errors"
	"time"
)

func (b board) analog(r *registers, on bool) {
	if r.err != nil {
		return
	}
	var a, a2 uint32 = URTW_8225_ANAPARAM_ON, URTW_8225_ANAPARAM2_ON
	switch {
	case b.b && on:
		a, a2 = URTW_8187B_8225_ANAPARAM_ON, URTW_8187B_8225_ANAPARAM2_ON
	case b.b:
		a, a2 = URTW_8187B_8225_ANAPARAM_OFF, URTW_8187B_8225_ANAPARAM2_OFF
	case !on:
		a, a2 = URTW_8225_ANAPARAM_OFF, URTW_8225_ANAPARAM2_OFF
	}
	r.w8(URTW_EPROM_CMD, 0xc0)
	defer r.cleanup(func(c *registers) { c.w8(URTW_EPROM_CMD, 0) })
	conf := r.r8(URTW_CONFIG3)
	if r.err != nil {
		return
	}
	r.w8(URTW_CONFIG3, conf|URTW_CONFIG3_ANAPARAM_WRITE)
	r.w32(URTW_ANAPARAM, a)
	r.w32(URTW_ANAPARAM2, a2)
	if b.b {
		r.w8(URTW_ANAPARAM3, 0)
	}
	r.cleanup(func(c *registers) { c.w8(URTW_CONFIG3, conf&^URTW_CONFIG3_ANAPARAM_WRITE) })
}

func (r *registers) waitClear(reg uint16, mask byte) {
	for range 20 {
		r.delay(2 * time.Millisecond)
		if r.r8(reg)&mask == 0 || r.err != nil {
			return
		}
	}
	r.err = errors.New("rtl8187: reset/EEPROM reload timed out")
}

func (b board) reset(r *registers) {
	b.analog(r, true)
	r.w16(URTW_INTR_MASK, 0)
	if b.b {
		r.w8(0x61, 0x10)
		v := r.r8(0x62)
		r.w8(0x62, v&^0x20)
		r.w8(0x62, v|0x20)
	} else {
		r.delay(200 * time.Millisecond)
		for _, v := range []byte{0x10, 0x11, 0} {
			r.w8(0xfe18, v)
		}
		r.delay(200 * time.Millisecond)
	}
	r.w8(URTW_CMD, r.r8(URTW_CMD)&2|URTW_CMD_RST)
	r.waitClear(URTW_CMD, URTW_CMD_RST)
	r.w8(URTW_EPROM_CMD, 0x40)
	r.delay(4 * time.Millisecond)
	r.waitClear(URTW_EPROM_CMD, 0xc0)
	b.analog(r, true)
}

func (b board) checkSwitch(r *registers) {
	// Probe GPIO direction before reading the physical radio switch.
	r.w8(URTW_GPIO, r.r8(URTW_GPIO)&^b.rfSwitch)
	if enabled := r.r8(0x92)&b.rfSwitch != 0; !enabled && r.err == nil {
		r.err = errors.New("rtl8187: hardware radio switch is off")
	}
}

func (b board) initialize(r *registers) {
	b.reset(r)
	if b.b {
		b.setupB(r)
	} else {
		b.setupL(r)
	}
	b.initPHY(r)
	if b.b {
		finishB(r)
	} else {
		r.w16(URTW_BRSR, 0x01f3)
		p := r.r8(URTW_PSR)
		if r.err != nil {
			return
		}
		r.w8(URTW_PSR, p|1)
		r.w16(0xfe, 0x10)
		r.w8(0xfc, 0x80)
		r.w8(0xff, 0x60)
		r.cleanup(func(c *registers) { c.w8(URTW_PSR, p) })
	}
	r.w16(URTW_INTR_MASK, 0xffff)
	r.w32(URTW_MAR, 0xffffffff)
	r.w32(URTW_MAR+4, 0xffffffff)
	// Promiscuous management/control/data, both group address types, full DMA
	// and FIFO threshold. Preserve the EEPROM-width strap when programming RCR.
	const receive = URTW_RX_FILTER_ALLMAC | URTW_RX_FILTER_NICMAC | URTW_RX_FILTER_MCAST |
		URTW_RX_FILTER_BCAST | URTW_RX_FILTER_DATA | URTW_RX_FILTER_CTL | URTW_RX_FILTER_MNG |
		7<<10 | 7<<13 | 1<<28 | 1<<31
	r.w32(URTW_RX, (r.r32(URTW_RX)&URTW_RX_9356SEL)|receive)
	b.tune(r, 1)
}

func (b board) setupL(r *registers) {
	r.w16(URTW_RF_PINS_SELECT, 0)
	r.w8(URTW_GPIO, 0)
	r.w16(URTW_RF_PINS_SELECT, 0x0400)
	r.w8(URTW_GPIO, 1)
	r.w8(URTW_GP_ENABLE, 0)
	r.w8(URTW_EPROM_CMD, 0xc0)
	r.w16(0xf4, 0xffff)
	r.w8(0x52, r.r8(0x52)&0x3f|0x80)
	r.w8(URTW_EPROM_CMD, 0)
	r.w8(URTW_MSR, 0)
	r.w32(0x48, 0)
	r.w8(URTW_WPA_CONFIG, 0)
	r.w8(URTW_RATE_FALLBACK, 0)
	r.w8(URTW_RESP_RATE, 0x80)
	r.w16(URTW_BRSR, 0x01f3)
	r.w16(URTW_RF_PINS_SELECT, 0)
	r.w8(URTW_GPIO, 0)
	r.w8(0xfe53, r.r8(0xfe53)|0x80)
	r.w16(URTW_RF_PINS_SELECT, 0x0400)
	r.w8(URTW_GPIO, 0x20)
	r.w8(URTW_GP_ENABLE, 0)
	for _, reg := range []uint16{URTW_RF_PINS_OUTPUT, URTW_RF_PINS_SELECT, URTW_RF_PINS_ENABLE} {
		r.w16(reg, 0x80)
	}
	r.delay(100 * time.Millisecond)
	r.w32(URTW_RF_TIMING, 0xa8008)
	r.w16(URTW_BRSR, 0xffff)
	r.w32(URTW_RF_PARA, 0x100044)
	r.w8(URTW_EPROM_CMD, 0xc0)
	r.w8(URTW_CONFIG3, 0x44)
	r.w8(URTW_EPROM_CMD, 0)
	r.w16(URTW_RF_PINS_ENABLE, 0x1ff7)
	r.delay(100 * time.Millisecond)
}

func (b board) setupB(r *registers) {
	r.w8(URTW_EPROM_CMD, 0xc0)
	r.w8(0x52, r.r8(0x52)&0x3f|0x80)
	r.w8(URTW_EPROM_CMD, 0)
	r.w8(URTW_WPA_CONFIG, 0)
	for _, p := range macB {
		r.w8(p[0], byte(p[1]))
	}
	r.w16(URTW_BRSR_8187B, 0x0fff)
	r.w16(0x1d4, 0xffff)
	r.w16(0xe8, 0xfa50)
	r.w16(0xe2, 0)
	r.w32(0x1f0, 0)
	r.w32(0x1f4, 0)
	r.w8(0x1f8, 0)
	r.w32(URTW_RF_TIMING, 0x4001)
	r.w16(0x272, 0x569a)
	r.w16(URTW_RF_PINS_OUTPUT, 0x480)
	r.w16(URTW_RF_PINS_SELECT, 0x2488)
	r.w16(URTW_RF_PINS_ENABLE, 0x1fff)
	r.delay(100 * time.Millisecond)
}

func finishB(r *registers) {
	// Apply the RTL8187B RX-stall workaround with the receive engine running.
	r.w8(URTW_CMD, URTW_CMD_RX_ENABLE)
	r.w16(URTW_INTR_MASK, 0xffff)
	for _, p := range [][2]uint16{{0xfe41, 0xf4}, {0xfe40, 0}, {0xfe42, 0}, {0xfe42, 1}, {0xfe40, 15}, {0xfe42, 0}, {0xfe42, 1}} {
		r.w8(p[0], byte(p[1]))
	}
	r.w8(0xdb, r.r8(0xdb)|4)
	for i, v := range []uint16{0x59fa, 0x59d2, 0x59d2, 0x19fa, 0x19fa, 0xd0} {
		r.w16(0x372+2*uint16(i), v)
	}
	for _, p := range [][2]uint16{{0x61, 0}, {0x180, 15}, {0x183, 3}, {0xda, 0x10}, {0x24d, 8}} {
		r.w8(p[0], byte(p[1]))
	}
	r.w32(URTW_HSSI_PARA, 0x0600321b)
	r.w16(0x1ec, 0x800)
	r.w8(0xbf, 0)
	r.w8(URTW_MSR, 0x10)
}
