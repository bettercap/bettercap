package mt76

import (
	"fmt"
	"time"
)

// selectChanGroup ports mtw_select_chan_group(): switch the band, force 20MHz,
// run the fixed BBP calibration block and set the initial AGC.
func (d *Driver) selectChanGroup(group int) error {
	tmp, err := d.read(MTW_TX_BAND_CFG)
	if err != nil {
		return err
	}
	tmp &^= MTW_TX_BAND_SEL_2G | MTW_TX_BAND_SEL_5G | MTW_TX_BAND_UPPER_40M
	if group == 0 {
		tmp |= MTW_TX_BAND_SEL_2G
	} else {
		tmp |= MTW_TX_BAND_SEL_5G
	}
	if err := d.write(MTW_TX_BAND_CFG, tmp); err != nil {
		return err
	}

	bbp, err := d.bbpRead(4)
	if err != nil {
		return err
	}
	bbp = (bbp &^ 0x18) | 0x40
	if err := d.bbpWrite(4, bbp); err != nil {
		return err
	}

	for _, kv := range [][2]uint8{
		{69, 0x12}, {91, 0x07},
		{195, 0x23}, {196, 0x17},
		{195, 0x24}, {196, 0x06},
		{195, 0x81}, {196, 0x12},
		{195, 0x83}, {196, 0x17},
	} {
		if err := d.bbpWrite(kv[0], kv[1]); err != nil {
			return err
		}
	}

	if err := d.rfWrite(5, 8, 0x00); err != nil {
		return err
	}

	return d.setAGC(0x14)
}

// setAGC ports mt7601_set_agc().
func (d *Driver) setAGC(agc uint8) error {
	if err := d.bbpWrite(66, agc); err != nil {
		return err
	}
	if err := d.bbpWrite(195, 0x87); err != nil {
		return err
	}
	return d.bbpWrite(196, (agc&0xf0)|0x08)
}

// setChannel ports mtw_set_chan(): pick the group, recalibrate when it changes
// and tune the RF for the channel.
func (d *Driver) setChannel(channel int) error {
	if channel < 1 || channel > len(d.txpow1) {
		return fmt.Errorf("mt7601: unsupported channel %d", channel)
	}
	d.channel.Store(nil)
	const group = 0 // MT7601U supports only 2.4 GHz.
	if group != d.chanGroup || !d.bwCalibrated {
		if err := d.selectChanGroup(group); err != nil {
			return err
		}
		d.chanGroup = group
		d.bwCalibrated = true
	}

	if err := d.tune7601(channel); err != nil {
		return err
	}

	time.Sleep(time.Millisecond)
	d.channel.Store(&channel)
	return nil
}

// tune7601 ports mt7601_set_chan().
func (d *Driver) tune7601(channel int) error {
	idx := -1
	for i, c := range rfChannels {
		if int(c.channel) == channel {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("mt76: channel %d is not in the RF table", channel)
	}

	entry := rfChannels[idx]
	for _, kv := range [][2]uint8{{17, entry.r17}, {18, entry.r18}, {19, entry.r19}, {20, entry.r20}} {
		if err := d.rfWrite(0, kv[0], kv[1]); err != nil {
			return err
		}
	}

	// TX automatic level control from the ROM power table.
	txpow := uint32(uint8(d.txpow1[idx]))
	tmp, err := d.read(MTW_TX_ALC_CFG0)
	if err != nil {
		return err
	}
	tmp = (tmp &^ 0x3f3f) | txpow&0x3f
	if err := d.write(MTW_TX_ALC_CFG0, tmp); err != nil {
		return err
	}

	// LNA.
	for _, reg := range []uint8{62, 63, 64} {
		if err := d.bbpWrite(reg, 0x37-d.lna[0]); err != nil {
			return err
		}
	}

	// VCO calibration.
	if err := d.rfWrite(0, 4, 0x0a); err != nil {
		return err
	}
	if err := d.rfWrite(0, 5, 0x20); err != nil {
		return err
	}
	rf, err := d.rfRead(0, 4)
	if err != nil {
		return err
	}
	if err := d.rfWrite(0, 4, rf|0x80); err != nil {
		return err
	}

	// 20MHz bandwidth.
	bbp, err := d.bbpRead(4)
	if err != nil {
		return err
	}
	bbp = (bbp &^ 0x18) | 0x40
	if err := d.bbpWrite(4, bbp); err != nil {
		return err
	}

	return d.bbpWrite(178, 0xff)
}
