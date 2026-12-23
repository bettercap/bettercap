// Shared Ralink monitor setup for RT5390, RT5392 and RT5592 MACs.
// The ISC copyright notice and source revision are in PROVENANCE.md.
package run

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func init() {
	for _, chip := range []struct{ vid, pid, mac uint16 }{
		{vendorRalink, 0x5370, 0x5390}, {vendorRalink, 0x5372, 0x5392},
		{0x0b05, 0x17e8, 0x5392}, {0x2001, 0x3317, 0x5392}, {0x2001, 0x3c15, 0x5392},
	} {
		info := deviceInfo
		info.Name = "Ralink RT5372"
		if chip.mac == 0x5390 {
			info.Name = "Ralink RT5370"
		}
		usr.Register(usr.Device{VID: chip.vid, PID: chip.pid, Info: info, New: func() usr.Driver { return &Driver{monitorMAC: chip.mac} }})
	}
}

// RT53xx stores the full RF ID in word zero. Its calibration offsets
// are EEPROM word indices on both the EEPROM and eFUSE transports.
func (d *Driver) readBoard53xx() error {
	ctrl, err := d.read(RT3070_EFUSE_CTRL)
	if err != nil {
		return err
	}
	read := d.eepromRead2
	if ctrl&RT3070_SEL_EFUSE != 0 {
		read = d.efuseRead2
	}
	antenna, err := read(RT2860_EEPROM_ANTENNA)
	if err != nil {
		return err
	}
	if d.macVer == 0x5592 {
		// RT5592 has a fixed RF. Some PAU09 boards store 0x0f0f in NIC_CONF0.
		d.rfRev = RT5592_RF_5592
		d.ntxchains, d.nrxchains = byte(antenna>>4)&15, byte(antenna)&15
		if d.ntxchains == 0 || d.ntxchains > 2 || d.nrxchains == 0 || d.nrxchains > 2 {
			d.ntxchains, d.nrxchains = 1, 1
		}
	} else {
		id, err := read(0)
		if err != nil {
			return err
		}
		wantRF, paths := uint16(RT5390_RF_5370), byte(1)
		if d.monitorMAC == 0x5392 {
			wantRF, paths = RT5390_RF_5372, 2
		}
		if id != wantRF || byte(antenna) != paths<<4|paths {
			return fmt.Errorf("rt53xx: unexpected RF %#04x or antenna configuration %#04x", id, antenna)
		}
		d.rfRev, d.ntxchains, d.nrxchains = id, paths, paths
	}
	mac := make(net.HardwareAddr, 6)
	for i := 0; i < 3; i++ {
		w, err := read(RT2860_EEPROM_MAC01 + uint16(i))
		if err != nil {
			return err
		}
		binary.LittleEndian.PutUint16(mac[2*i:], w)
	}
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return fmt.Errorf("rt53xx: invalid factory MAC %s", mac)
	}
	conf, err := read(RT2860_EEPROM_CONFIG)
	if err != nil {
		return err
	}
	freq, err := read(RT2860_EEPROM_FREQ_LEDS)
	if err != nil {
		return err
	}
	lna, err := read(RT2860_EEPROM_LNA)
	if err != nil {
		return err
	}
	rssi, err := read(RT2860_EEPROM_RSSI1_2GHZ)
	if err != nil {
		return err
	}
	d.mac = mac
	d.ext2ghzLNA = byte(conf) != 0xff && conf&4 != 0
	if byte(freq) != 0xff {
		d.freq = byte(freq)
	}
	if byte(lna) != 0xff {
		d.lna[0] = byte(lna)
	}
	for chain := range d.nrxchains {
		raw := byte(rssi >> (8 * chain))
		if offset := int8(raw); offset >= -10 && offset <= 10 && raw != 0xff {
			d.rssi2ghz[chain] = offset
		}
	}
	if d.macVer == 0x5592 {
		return d.readBoard5592(read, conf, lna)
	}
	if d.macVer == 0x5392 {
		// These are byte offsets of the two controls in one EEPROM word.
		d.iqControl, err = read(RT5390_EEPROM_RF_IQ_COMPENSATION_CTL / 2)
		if err != nil {
			return err
		}
	}
	return nil
}

func (d *Driver) updateRF(reg, clear, set byte) error {
	v, err := d.rfRead(reg)
	if err != nil {
		return err
	}
	return d.rfWrite(reg, v&^clear|set)
}

func (d *Driver) updateBBP(reg, clear, set byte) error {
	v, err := d.bbpRead(reg)
	if err != nil {
		return err
	}
	return d.bbpWrite(reg, v&^clear|set)
}

func (d *Driver) bbp53xx() error {
	if d.nrxchains == 2 {
		if err := d.updateBBP(105, 0, RT5390_MLD); err != nil {
			return err
		}
	}
	if err := d.updateBBP(4, 0, RT5390_MAC_IF_CTRL); err != nil {
		return err
	}
	defaults := defBBP5390
	if d.macVer == 0x5592 {
		defaults = bbp5592
	}
	for _, p := range defaults {
		if err := d.bbpWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if d.macVer == 0x5392 {
		for _, p := range []bbpEntry{{88, 0x90}, {95, 0x9a}, {98, 0x12}, {106, 0x12}, {134, 0xd0}, {135, 0xf6}, {148, 0x84}} {
			if err := d.bbpWrite(p.reg, p.val); err != nil {
				return err
			}
		}
	} else if d.macVer == 0x5592 {
		for i, val := range glrt5592 {
			if err := d.bbpIndexed(195, 0x80+byte(i), val); err != nil {
				return err
			}
		}
		if d.macRev >= 0x0221 {
			if err := d.updateBBP(254, 0, 0x80); err != nil {
				return err
			}
		}
	} else if err := d.bbpWrite(154, 0); err != nil {
		return err
	}
	if err := d.updateBBP(152, 0, 0x80); err != nil {
		return err
	} // main antenna
	for _, p := range []bbpEntry{{142, 1}, {143, 57}} {
		if err := d.bbpWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	return nil
}

func (d *Driver) rescal5370() error {
	v, err := d.rfRead(2)
	if err != nil {
		return err
	}
	if err := d.rfWrite(2, v|RT5390_RESCAL); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	return d.rfWrite(2, v&^RT5390_RESCAL)
}

func (d *Driver) rfInit53xx() error {
	defaults := defRF5390
	if d.macVer != 0x5390 {
		defaults = defRF5392
		if d.macVer == 0x5592 {
			defaults = rf5592
		}
		if err := d.rfWrite(2, RT5390_RESCAL); err != nil {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	} else if err := d.rescal5370(); err != nil {
		return err
	}
	for _, p := range defaults {
		if err := d.rfWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if d.macVer == 0x5592 {
		if err := d.adjustFreqOffset(); err != nil {
			return err
		}
	} else if d.macVer == 0x5392 && d.macRev >= 0x0223 {
		for _, p := range []rfEntry{{23, 0x0f}, {24, 0x3e}, {51, 0x32}, {53, 0x22}, {56, 0xc1}, {59, 0x0f}} {
			if err := d.rfWrite(p.reg, p.val); err != nil {
				return err
			}
		}
	} else if d.macVer == 0x5390 && d.macRev >= 0x0502 {
		for _, p := range []rfEntry{{6, 0xe0}, {25, 0x80}, {46, 0x73}, {53, 0}, {56, 0x42}, {61, 0xd1}} {
			if err := d.rfWrite(p.reg, p.val); err != nil {
				return err
			}
		}
	}
	if d.macRev < 0x0211 {
		if err := d.rfWrite(27, 3); err != nil {
			return err
		}
	}
	v, err := d.read(RT3070_OPT_14)
	if err != nil {
		return err
	}
	return d.write(RT3070_OPT_14, v|1)
}

func (d *Driver) rfSetup53xx() error {
	if d.macRev >= 0x0211 {
		if err := d.bbpWrite(103, 0xc0); err != nil {
			return err
		}
		if d.macVer != 0x5592 {
			if err := d.updateBBP(31, 3, 0); err != nil {
				return err
			}
		}
	}
	if d.nrxchains == 1 {
		if err := d.updateBBP(138, 2, 0x20); err != nil {
			return err
		}
	}
	if err := d.updateRF(38, RT5390_RX_LO1, 0); err != nil {
		return err
	}
	if err := d.updateRF(39, RT5390_RX_LO2, 0); err != nil {
		return err
	}
	if err := d.updateBBP(4, 0, RT5390_MAC_IF_CTRL); err != nil {
		return err
	}
	return d.updateRF(30, 0x18, 0x10)
}

func (d *Driver) tune53xx(channel int) error {
	if channel < 1 || channel > 14 {
		return fmt.Errorf("rt53xx: unsupported channel %d", channel)
	}
	freq := rf3052[channel-1]
	if err := d.rfWrite(8, freq.n); err != nil {
		return err
	}
	if err := d.rfWrite(9, freq.k&15); err != nil {
		return err
	}
	if err := d.updateRF(11, 3, freq.r&3); err != nil {
		return err
	}
	chains := byte(RT3070_RF_BLOCK | RT3070_PLL_PD | RT3070_RX0_PD)
	if d.nrxchains == 2 {
		chains |= RT3070_RX1_PD
	}
	if err := d.updateRF(1, 0, chains); err != nil {
		return err
	}
	if d.macVer == 0x5390 {
		if err := d.rescal5370(); err != nil {
			return err
		}
	}
	if err := d.adjustFreqOffset(); err != nil {
		return err
	}
	if err := d.channelRFTrim(channel); err != nil {
		return err
	}
	if err := d.updateRF(3, 0, RT5390_VCOCAL); err != nil {
		return err
	}
	for _, r := range []byte{62, 63, 64} {
		if err := d.bbpWrite(r, 0x37-d.lna[0]); err != nil {
			return err
		}
	}
	lna := byte(0x50)
	if d.ext2ghzLNA {
		lna = 0x52
	}
	if err := d.bbpWrite(75, lna); err != nil {
		return err
	}
	band, err := d.read(RT2860_TX_BAND_CFG)
	if err != nil {
		return err
	}
	if err := d.write(RT2860_TX_BAND_CFG, band&^RT2860_5G_BAND_SEL_P|RT2860_5G_BAND_SEL_N); err != nil {
		return err
	}
	pins := uint32(RT2860_RFTR_EN | RT2860_TRSW_EN | lnaPE0En)
	if d.nrxchains == 2 {
		pins |= lnaPE1En
	}
	if err := d.write(RT2860_TX_PIN_CFG, pins); err != nil {
		return err
	}
	if err := d.setAGC(0x1c + 2*d.lna[0]); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	if d.macVer == 0x5392 {
		for i, reg := range []byte{4, 3} {
			v := byte(d.iqControl >> (8 * i))
			if v == 0xff {
				continue
			}
			if err := d.bbpWrite(158, reg); err != nil {
				return err
			}
			if err := d.bbpWrite(159, v); err != nil {
				return err
			}
		}
	}
	d.channel.Store(int32(channel))
	return nil
}

func (d *Driver) adjustFreqOffset() error {
	old, err := d.rfRead(17)
	if err != nil {
		return err
	}
	trim := min(old&0x80|d.freq&0x7f, 0x5f)
	if old != trim {
		return d.mcuCmd(0x74, uint16(old)<<8|uint16(trim))
	}
	return nil
}

func (d *Driver) channelRFTrim(channel int) error {
	if d.macVer == 0x5392 {
		if d.macRev < 0x0223 {
			r59 := byte(0x0f)
			if channel > 11 {
				r59 = 0x0b
			}
			return d.rfWrite(59, r59)
		}
		r23, r59 := byte(0x0d), byte(0x08)
		switch {
		case channel <= 4:
			r23, r59 = 0x0f, 0x0c
		case channel == 5:
			r23, r59 = 0x0e, 0x0b
		case channel <= 7:
			r23, r59 = 0x0e, 0x0a
		case channel <= 10:
			r59 = 0x09
		}
		if err := d.rfWrite(23, r23); err != nil {
			return err
		}
		return d.rfWrite(59, r59)
	}
	r55, r59 := byte(0x44), byte(0x8f)
	if d.macRev >= 0x0502 {
		r55, r59 = 0x43, 0x0f
		if channel >= 12 {
			r55, r59 = 0x23, 0x0d
		}
		if channel >= 13 {
			r59 = 0x0b
		}
	}
	if err := d.rfWrite(55, r55); err != nil {
		return err
	}
	if err := d.rfWrite(59, r59); err != nil {
		return err
	}
	return nil
}

func (d *Driver) enableMonitorTxRx53xx() error {
	if err := d.write(RT2860_AUTO_RSP_CFG, 0); err != nil {
		return err
	}
	deadline := time.Now().Add(time.Second)
	for {
		cfg, err := d.read(RT2860_WPDMA_GLO_CFG)
		if err != nil {
			return err
		}
		if cfg&(RT2860_TX_DMA_BUSY|RT2860_RX_DMA_BUSY) == 0 {
			if err := d.write(RT2860_WPDMA_GLO_CFG, cfg|RT2860_TX_DMA_EN|RT2860_RX_DMA_EN|RT2860_TX_WB_DDONE); err != nil {
				return err
			}
			break
		}
		if time.Now().After(deadline) {
			return errors.New("rt53xx: DMA engine did not become idle")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := d.write(RT2860_USB_DMA_CFG, RT2860_USB_TX_EN|RT2860_USB_RX_EN|RT2860_USB_RX_AGG_EN|usbRxAggTo128|usbRxAggLmt2); err != nil {
		return err
	}
	if err := d.write(RT2860_RX_FILTR_CFG, RT2860_DROP_CRC_ERR|RT2860_DROP_PHY_ERR); err != nil {
		return err
	}
	return d.write(RT2860_MAC_SYS_CTRL, RT2860_MAC_RX_EN|RT2860_MAC_TX_EN)
}

func (d *Driver) stopMonitor53xx() error {
	d.channel.Store(0)
	return errors.Join(d.write(RT2860_MAC_SYS_CTRL, 0), d.write(RT2860_USB_DMA_CFG, 0))
}
