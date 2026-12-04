package rtl8812au

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// Board8814AU describes the factory board and the RF path count for its USB link.
type Board8814AU struct {
	MAC                                    net.HardwareAddr
	SysConfig                              uint32
	Cut, RFE, CrystalCap, Thermal, Antenna byte
	RXPaths                                int
	Autoload                               bool
}

func (b Board8814AU) radioBoard() Board {
	return Board{chip: rtl8814, MAC: b.MAC, SysConfig: b.SysConfig, Cut: b.Cut, RFE: b.RFE, CrystalCap: b.CrystalCap}
}

func Matches8814AU(vid, pid uint16) bool {
	return slices.Contains(ids8814AU[:], usbID{vid, pid})
}

func (r *registerIO) efuse8814(addr int) byte {
	r.write16(r14a_reg_efuse_test, r.read16(r14a_reg_efuse_test)&^r14a_efuse_sel_mask)
	r.write8(R92C_EFUSE_CTRL+1, byte(addr))
	r.update8(R92C_EFUSE_CTRL+2, 3, byte(addr>>8))
	r.update8(R92C_EFUSE_CTRL+3, 0x80, 0)
	r.poll(R92C_EFUSE_CTRL+3, 1, 0x80, 0x80, 100*time.Millisecond)
	return r.read8(R92C_EFUSE_CTRL)
}

// Inspect8814AU reads the factory eFuse without powering the MAC or changing channels.
func Inspect8814AU(ctx context.Context, u *usr.USB) (Board8814AU, error) {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return Board8814AU{}, errors.New("RTL8814AU requires USB register access")
	}
	superSpeed := false
	if u.Dev != nil && u.Dev.Desc != nil {
		d := u.Dev.Desc
		if !Matches8814AU(uint16(d.Vendor), uint16(d.Product)) {
			return Board8814AU{}, fmt.Errorf("USB %04x:%04x is not an RTL8814AU", uint16(d.Vendor), uint16(d.Product))
		}
		superSpeed = d.Speed >= gousb.SpeedSuper
	}
	r := registerIO{ctx: ctx, usb: u, chip: rtl8814}
	sys := r.read32(R92C_SYS_CFG)
	boot := r.read8(0x0a)
	if r.err != nil {
		return Board8814AU{}, r.err
	}
	if sys == ^uint32(0) || sys&R92C_SYS_CFG_TRP_VAUX_EN != 0 || boot&0x10 != 0 {
		return Board8814AU{}, fmt.Errorf("RTL8814AU requires production silicon with eFuse (SYS_CFG %#x, 9346CR %#x)", sys, boot)
	}
	r.write8(R92C_EFUSE_ACCESS, R92C_EFUSE_ACCESS_ON)
	r.read16(R92C_SYS_FUNC_EN)
	r.read16(R92C_SYS_CLKR)
	m := r.logicalMap(r14a_efuse_real_content_len, r.efuse8814)
	r.cleanup(func(c *registerIO) { c.write8(R92C_EFUSE_ACCESS, 0) })
	if r.err != nil {
		return Board8814AU{}, r.err
	}
	mac := m[r14a_eeprom_mac_addr : r14a_eeprom_mac_addr+6]
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return Board8814AU{}, fmt.Errorf("RTL8814AU invalid factory MAC %s", net.HardwareAddr(mac))
	}
	b := Board8814AU{MAC: bytes.Clone(mac), SysConfig: sys, Cut: byte(sys >> 12 & 15), RFE: m[r14a_eeprom_rfe_option],
		CrystalCap: m[r14a_eeprom_xtal], Thermal: m[r14a_eeprom_thermal_meter_8814], Antenna: m[r14a_eeprom_trx_antenna_option],
		Autoload: boot&0x20 != 0, RXPaths: 4}
	if b.RFE&0x80 != 0 {
		b.RFE = 1
	}
	if b.CrystalCap == 0xff {
		b.CrystalCap = 0x20
	}
	if b.Thermal == 0xff {
		b.Thermal = 0x18
	}
	if superSpeed && b.Autoload && (b.Antenna == 0xee || b.Antenna == 0xff) {
		b.RXPaths = 3
	}
	return b, nil
}

// Sample8814AU receives from a monitor previously configured on a fixed 20 MHz channel.
func Sample8814AU(ctx context.Context, u *usr.USB, frame func(usr.Frame)) error {
	if u == nil || u.ControlIn == nil || frame == nil {
		return errors.New("RTL8814AU monitor requires USB register access and a frame consumer")
	}
	r := registerIO{ctx: ctx, usb: u, chip: rtl8814}
	fw, cr, filter := r.read16(0x80), r.read8(0x100), r.read32(0x608)
	rf := r.read32(0x2860) // RF path A direct window, RF_CHNLBW
	if r.err != nil {
		return r.err
	}
	if fw&(1<<15) == 0 || cr&0x80 == 0 || filter&0x90000001 != 0x90000001 {
		return errors.New("RTL8814AU requires running firmware and a configured monitor")
	}
	ch := int(rf & 0xff)
	if !slices.Contains(channels, ch) || rf&0xc00 != 0xc00 {
		return fmt.Errorf("RTL8814AU expected a 20 MHz primary channel, RF_CHNLBW %#x", rf)
	}
	read, err := bulkReceiver(u)
	if err != nil {
		return err
	}
	buf := make([]byte, rxBufferSize)
	board := Board{chip: rtl8814}
	for ctx.Err() == nil {
		n, err := read(ctx, buf)
		if n < 0 || n > len(buf) {
			return errors.New("invalid RTL8814AU USB transfer size")
		}
		for f := range board.decode(buf[:n], ch) {
			frame(f)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}
