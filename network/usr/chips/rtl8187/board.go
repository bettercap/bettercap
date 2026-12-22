package rtl8187

import (
	"bytes"
	"fmt"
	"net"
)

type board struct {
	mac                      net.HardwareAddr
	b                        bool
	revision, asic, rfSwitch byte
}

func identify(r *registers, pid uint16, bModel bool) (b board) {
	width := 6
	if r.r32(URTW_RX)&URTW_RX_9356SEL != 0 {
		width = 8
	}
	if r.err != nil {
		return
	}
	r.w8(URTW_EPROM_CMD, 0xc0)
	defer r.cleanup(func(c *registers) { c.w8(URTW_EPROM_CMD, 0) })
	b.mac = make(net.HardwareAddr, 6)
	for i := range 3 {
		v := r.word(URTW_EPROM_MACADDR+i, width)
		b.mac[2*i], b.mac[2*i+1] = byte(v), byte(v>>8)
	}
	b.rfSwitch = 2
	if (pid == 0x8197 || pid == 0x8198) && r.word(0x3b, width)&0xff00 != 0 {
		b.rfSwitch = 4
	}
	if r.err != nil {
		return
	}
	if b.mac[0]&1 != 0 || bytes.Equal(b.mac, make([]byte, 6)) {
		r.err = fmt.Errorf("rtl8187: invalid factory MAC %s", b.mac)
		return
	}
	r.w8(URTW_EPROM_CMD, 0xc0)
	page := r.r8(URTW_PSR)
	if r.err != nil {
		return
	}
	r.w8(URTW_PSR, page|1)
	b.asic = r.r8(0xfe) & 3
	r.cleanup(func(c *registers) { c.w8(URTW_PSR, page) })
	r.w8(URTW_EPROM_CMD, 0)
	b.b = bModel
	if bModel {
		b.revision = r.r8(0xe1)
	} else {
		version := r.r32(URTW_TX_CONF) & URTW_TX_HWMASK
		b.b = version == URTW_TX_R8187vD_B
		if !b.b {
			b.revision = byte(version >> 25)
		}
	}
	return
}

func (b board) name() string {
	if b.b {
		switch b.revision {
		case 0:
			return "RTL8187B rev B"
		case 1:
			return "RTL8187B rev D"
		case 2:
			return "RTL8187B rev E"
		}
		return fmt.Sprintf("RTL8187B rev %#x", b.revision)
	}
	return "RTL8187L"
}
