// Ralink RT5370 (RT5390 MAC/RF). Register sequencing follows FreeBSD run(4).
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
	info := deviceInfo
	info.Name = "Ralink RT5370"
	info.ReceiveOnly = true
	usr.Register(usr.Device{VID: vendorRalink, PID: 0x5370, Info: info, New: func() usr.Driver { return &Driver{monitorMAC: 0x5390} }})
}

// RT53xx stores the full RF ID in word zero. Its calibration offsets
// are EEPROM word indices on both the EEPROM and eFUSE transports.
func (d *Driver) readBoard5370() error {
	ctrl, err := d.read(RT3070_EFUSE_CTRL)
	if err != nil {
		return err
	}
	read := d.eepromRead2
	if ctrl&RT3070_SEL_EFUSE != 0 {
		read = d.efuseRead2
	}
	id, err := read(0)
	if err != nil {
		return err
	}
	if id != RT5390_RF_5370 {
		return fmt.Errorf("rt5370: unexpected EEPROM RF ID %#04x", id)
	}
	antenna, err := read(RT2860_EEPROM_ANTENNA)
	if err != nil {
		return err
	}
	if antenna&0xff != 0x11 {
		return fmt.Errorf("rt5370: unexpected antenna configuration %#04x", antenna)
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
		return fmt.Errorf("rt5370: invalid factory MAC %s", mac)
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
	d.mac, d.rfRev, d.ntxchains, d.nrxchains = mac, id, 1, 1
	d.ext2ghzLNA = byte(conf) != 0xff && conf&4 != 0
	if byte(freq) != 0xff {
		d.freq = byte(freq)
	}
	if byte(lna) != 0xff {
		d.lna[0] = byte(lna)
	}
	if offset := int8(rssi); offset >= -10 && offset <= 10 && byte(rssi) != 0xff {
		d.rssi2ghz[0] = offset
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

func (d *Driver) bbp5370() error {
	if err := d.updateBBP(4, 0, RT5390_MAC_IF_CTRL); err != nil {
		return err
	}
	for _, p := range defBBP5390 {
		if err := d.bbpWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if err := d.updateBBP(152, 0, 0x80); err != nil {
		return err
	} // main antenna
	for _, p := range []bbpEntry{{154, 0}, {142, 1}, {143, 57}} {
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

func (d *Driver) rfInit5370() error {
	if err := d.rescal5370(); err != nil {
		return err
	}
	for _, p := range defRF5390 {
		if err := d.rfWrite(p.reg, p.val); err != nil {
			return err
		}
	}
	if d.macRev >= 0x0502 {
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

func (d *Driver) rfSetup5370() error {
	if d.macRev >= 0x0211 {
		if err := d.bbpWrite(103, 0xc0); err != nil {
			return err
		}
		if err := d.updateBBP(31, 3, 0); err != nil {
			return err
		}
	}
	if err := d.updateBBP(138, 2, 0x20); err != nil {
		return err
	} // single ADC, DAC1 off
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

func (d *Driver) tune5370(channel int) error {
	if channel < 1 || channel > 14 {
		return fmt.Errorf("rt5370: unsupported channel %d", channel)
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
	if err := d.updateRF(1, 0, RT3070_RF_BLOCK|RT3070_PLL_PD|RT3070_RX0_PD); err != nil {
		return err
	}
	if err := d.rescal5370(); err != nil {
		return err
	}
	old, err := d.rfRead(17)
	if err != nil {
		return err
	}
	trim := min(old&0x80|d.freq&0x7f, 0x5f)
	if old != trim {
		if err := d.mcuCmd(0x74, uint16(old)<<8|uint16(trim)); err != nil {
			return err
		}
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
	if err := d.write(RT2860_TX_PIN_CFG, RT2860_RFTR_EN|RT2860_TRSW_EN|lnaPE0En); err != nil {
		return err
	}
	if err := d.setAGC(0x1c + 2*d.lna[0]); err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	d.channel.Store(int32(channel))
	return nil
}

func (d *Driver) enableMonitor5370() error {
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
			if err := d.write(RT2860_WPDMA_GLO_CFG, cfg&^RT2860_TX_DMA_EN|RT2860_RX_DMA_EN); err != nil {
				return err
			}
			break
		}
		if time.Now().After(deadline) {
			return errors.New("rt5370: DMA engine did not become idle")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := d.write(RT2860_USB_DMA_CFG, RT2860_USB_RX_EN|RT2860_USB_RX_AGG_EN|usbRxAggTo128|usbRxAggLmt2); err != nil {
		return err
	}
	if err := d.write(RT2860_RX_FILTR_CFG, RT2860_DROP_CRC_ERR|RT2860_DROP_PHY_ERR); err != nil {
		return err
	}
	return d.write(RT2860_MAC_SYS_CTRL, RT2860_MAC_RX_EN)
}

func (d *Driver) stopMonitor5370() error {
	d.channel.Store(0)
	return errors.Join(d.write(RT2860_MAC_SYS_CTRL, 0), d.write(RT2860_USB_DMA_CFG, 0))
}
