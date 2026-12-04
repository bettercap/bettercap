// RT5572 USB receivers use the RT5592 MAC and its integrated dual-band RF.
// See PROVENANCE.md for the FreeBSD tables and the reference PAU09 board.
package run

import (
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func init() {
	info := deviceInfo
	info.Name, info.Bands, info.ReceiveOnly = "Ralink RT5572", []int{2, 5}, true
	usr.Register(usr.Device{VID: vendorRalink, PID: 0x5572, Info: info, New: func() usr.Driver { return &Driver{monitorMAC: 0x5592} }})
}

func (d *Driver) readBoard5592(read sromReader, conf, lna uint16) error {
	d.ext5ghzLNA = byte(conf) != 0xff && conf&8 != 0
	if gain := byte(lna >> 8); gain != 0xff {
		d.lna[1] = gain
	}
	for i, addr := range []uint16{RT2860_EEPROM_RSSI2_2GHZ, RT2860_EEPROM_RSSI2_5GHZ} {
		v, err := read(addr)
		if err != nil {
			return err
		}
		gain := byte(v >> 8)
		if gain == 0 || gain == 0xff {
			gain = d.lna[1]
		}
		d.lna[2+i] = gain
	}
	rssi, err := read(RT2860_EEPROM_RSSI1_5GHZ)
	if err != nil {
		return err
	}
	for chain := range d.nrxchains {
		raw := byte(rssi >> (8 * chain))
		if v := int8(raw); raw != 0xff && v >= -10 && v <= 10 {
			d.rssi5ghz[chain] = v
		}
	}
	d.iqControl, err = read(RT5390_EEPROM_RF_IQ_COMPENSATION_CTL / 2)
	return err
}

func (d *Driver) bbpIndexed(reg, index, value byte) error {
	if err := d.bbpWrite(reg, index); err != nil {
		return err
	}
	return d.bbpWrite(reg+1, value)
}

func (d *Driver) tuneMonitor(channel int) error {
	if d.macVer == 0x5592 {
		return d.tune5592(channel)
	}
	return d.tune53xx(channel)
}

func lnaGroup5592(channel int) int {
	switch {
	case channel <= 14:
		return 0
	case channel <= 64:
		return 1
	case channel <= 128:
		return 2
	default:
		return 3
	}
}

// The crystal strap chooses the PLL divisors. Both sets are for a 20 MHz channel.
func (d *Driver) tune5592(channel int) error {
	pair, ok := pll5592[channel]
	if !ok {
		return fmt.Errorf("rt5592: unsupported channel %d", channel)
	}
	strap, err := d.read(RT5592_DEBUG_INDEX)
	if err != nil {
		return err
	}
	f := pair[0]
	if strap&RT5592_SEL_XTAL != 0 {
		f = pair[1]
	}
	ldo, err := d.read(RT3070_LDO_CFG0)
	if err != nil {
		return err
	}
	ldo &^= 0x1c000000
	band := rf5592BG
	if channel > 14 {
		ldo |= 0x14000000
		band = rf5592A
	}
	if err := d.write(RT3070_LDO_CFG0, ldo); err != nil {
		return err
	}
	if err := d.rfWrite(8, byte(f.n)); err != nil {
		return err
	}
	mode := f.m - 8
	if err := d.updateRF(9, 0x9f, byte(f.n>>8)<<4|f.k|(mode&4)<<5); err != nil {
		return err
	}
	if err := d.updateRF(11, 15, (mode&3)<<2|(f.r-1)); err != nil {
		return err
	}
	for _, p := range band {
		if err := d.rfWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if channel <= 14 {
		edge := byte(7)
		if channel > 10 {
			edge = 6
		}
		for _, p := range []rfEntry{{23, edge}, {59, edge}, {55, 0x43}} {
			if err := d.rfWrite(p.reg, p.val); err != nil {
				return err
			}
		}
	} else {
		for _, p := range rf5592Ranges {
			if channel >= int(p.first) && channel <= int(p.last) {
				if err := d.rfWrite(p.reg, p.val); err != nil {
					return err
				}
			}
		}
	}
	chains := byte(RT3070_RF_BLOCK | RT3070_PLL_PD | RT3070_RX0_PD)
	if d.nrxchains == 2 {
		chains |= RT3070_RX1_PD
	}
	if err := d.rfWrite(1, chains); err != nil {
		return err
	}
	for _, p := range []rfEntry{{6, 0xe4}, {30, 0x10}, {31, 0x80}, {32, 0x80}} {
		if err := d.rfWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if err := d.adjustFreqOffset(); err != nil {
		return err
	}
	if err := d.updateRF(3, 0, RT5390_VCOCAL); err != nil {
		return err
	}
	if err := d.receiveBand5592(channel); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	d.channel.Store(int32(channel))
	return nil
}

func (d *Driver) receiveBand5592(channel int) error {
	group := lnaGroup5592(channel)
	gain := d.lna[group]
	filter := [4]byte{0x1c, 0x0e, 0x3a, 0x62}
	glrt := [6]byte{0xe0, 0x1f, 0x38, 0x32, 0x28, 0x19}
	band := uint32(RT2860_5G_BAND_SEL_N)
	bbp75, bbp82, agc := byte(0x50), byte(0x84), byte(0x1c)+2*gain
	if group != 0 {
		filter = [4]byte{0x18, 0x08, 0x38, 0x92}
		glrt = [6]byte{0xf0, 0x1e, 0x28, 0x20, 0x7f, 0x7f}
		bbp82, band, agc = 0xf2, RT2860_5G_BAND_SEL_P, 0x24+2*gain
		if d.ext5ghzLNA {
			bbp75 = 0x46
		}
	} else if d.ext2ghzLNA {
		bbp75, bbp82 = 0x46, 0x62
	}
	for _, reg := range []byte{62, 63, 64} {
		if err := d.bbpWrite(reg, 0x37-gain); err != nil {
			return err
		}
	}
	for i, v := range filter {
		if err := d.bbpWrite(byte(79+i), v); err != nil {
			return err
		}
	}
	for i, idx := range []byte{128, 129, 130, 131, 133, 124} {
		if err := d.bbpIndexed(195, idx, glrt[i]); err != nil {
			return err
		}
	}
	for _, p := range []bbpEntry{{86, 0}, {82, bbp82}, {75, bbp75}} {
		if err := d.bbpWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	v, err := d.read(RT2860_TX_BAND_CFG)
	if err != nil {
		return err
	}
	if err := d.write(RT2860_TX_BAND_CFG, v&^7|band); err != nil {
		return err
	}
	pins := uint32(RT2860_RFTR_EN | RT2860_TRSW_EN | lnaPE0En)
	if d.nrxchains == 2 {
		pins |= lnaPE1En
	}
	if err := d.write(RT2860_TX_PIN_CFG, pins); err != nil {
		return err
	}
	if err := d.bbpIndexed(195, 141, 0x1a); err != nil {
		return err
	}
	for chain := range d.nrxchains {
		if err := d.updateBBP(27, 0x60, chain<<5); err != nil {
			return err
		}
		if err := d.bbpWrite(66, agc); err != nil {
			return err
		}
	}
	for i, reg := range []byte{4, 3} {
		val := byte(d.iqControl >> (8 * i))
		if val == 0xff {
			val = 0
		}
		if err := d.bbpIndexed(158, reg, val); err != nil {
			return err
		}
	}
	if err := d.updateBBP(4, 0x18, 0); err != nil {
		return err
	}
	return d.updateBBP(3, 0x20, 0)
}
