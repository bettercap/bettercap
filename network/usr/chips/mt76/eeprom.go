package mt76

import (
	"fmt"
	"net"
)

// readEEPROM ports mtw_read_eeprom(): everything the driver needs from the
// eFUSE, in the same order as the reference implementation.
func (d *Driver) readEEPROM() error {
	read := d.srom
	var err error
	word := func(addr uint16) uint16 {
		if err != nil {
			return 0xffff
		}
		var val uint16
		val, err = read(addr)
		return val
	}

	// RF revision and chain counts.
	d.rfRev = word(MTW_EEPROM_CHIPID)
	val := word(MTW_EEPROM_ANTENNA)
	d.ntxchains = uint8((val >> 4) & 0xf)
	d.nrxchains = uint8(val & 0xf)

	// MAC address.
	mac := make(net.HardwareAddr, 6)
	for i := 0; i < 3; i++ {
		w := word(uint16(MTW_EEPROM_MAC01) + uint16(i))
		mac[i*2] = byte(w & 0xff)
		mac[i*2+1] = byte(w >> 8)
	}
	if err != nil {
		return err
	}
	d.mac = mac

	// Configuration flags.
	val = word(MTW_EEPROM_CONFIG)
	if val&0xff != 0xff {
		d.ext2ghzLNA = (val>>2)&1 != 0
		d.calib2ghz = (val>>1)&1 != 0
		d.rfswitch = val&1 != 0
	}

	// Frequency offset.
	if val = word(MTW_EEPROM_FREQ_OFFSET); val&0xff != 0xff {
		d.freqOffset = uint8(val & 0xff)
	}

	if err := d.readTxPower(); err != nil {
		return err
	}

	// RSSI offsets, mixer gain and LNA per channel group.
	val = word(MTW_EEPROM_RSSI1_2GHZ)
	d.rssi2ghz[0] = int8(val & 0xff)
	d.rssi2ghz[1] = int8(val >> 8)

	val = word(MTW_EEPROM_RSSI2_2GHZ)
	if val&0xff != 0xff {
		d.txmixgain = uint8(val & 0x7)
	}
	d.lna[2] = uint8(val >> 8)
	d.lna[3] = uint8(word(MTW_EEPROM_RSSI2_5GHZ) >> 8)

	val = word(MTW_EEPROM_LNA)
	d.lna[0] = uint8(val & 0xff)
	d.lna[1] = uint8(val >> 8)

	if d.lna[2] == 0 || d.lna[2] == 0xff {
		d.lna[2] = d.lna[1]
	}
	if d.lna[3] == 0 || d.lna[3] == 0xff {
		d.lna[3] = d.lna[1]
	}

	// Clamp broken RSSI offsets the reference driver also normalizes.
	for ant := 0; ant < 3; ant++ {
		if d.rssi2ghz[ant] < -10 || d.rssi2ghz[ant] > 10 {
			d.rssi2ghz[ant] = 0
		}
	}

	return err
}

// readTxPower ports mtw_get_txpower() plus the per-rate power words.
func (d *Driver) readTxPower() error {
	for i := 0; i < 14; i += 2 {
		val, err := d.srom(uint16(MTW_EEPROM_PWR2GHZ_BASE1) + uint16(i/2))
		if err != nil {
			return fmt.Errorf("mt76: could not read 2GHz TX power: %w", err)
		}
		d.txpow1[i+0] = int8(val & 0xff)
		d.txpow1[i+1] = int8(val >> 8)

		if val, err = d.srom(uint16(MTW_EEPROM_PWR2GHZ_BASE2) + uint16(i/2)); err != nil {
			return fmt.Errorf("mt76: could not read 2GHz TX power: %w", err)
		}
		d.txpow2[i+0] = int8(val & 0xff)
		d.txpow2[i+1] = int8(val >> 8)
	}

	// Fix broken entries (valid range for this chip is 0..27).
	for i := 0; i < 14; i++ {
		if d.txpow1[i] < 0 || d.txpow1[i] > 27 {
			d.txpow1[i] = 5
		}
		if d.txpow2[i] < 0 || d.txpow2[i] > 27 {
			d.txpow2[i] = 5
		}
	}

	for ridx := 0; ridx < 5; ridx++ {
		lo, err := d.srom(uint16(MTW_EEPROM_RPWR) + uint16(ridx*2))
		if err != nil {
			return fmt.Errorf("mt76: could not read per-rate TX power: %w", err)
		}
		hi, err := d.srom(uint16(MTW_EEPROM_RPWR) + uint16(ridx*2+1))
		if err != nil {
			return fmt.Errorf("mt76: could not read per-rate TX power: %w", err)
		}
		d.txpow20[ridx] = uint32(lo) | uint32(hi)<<16
	}

	return nil
}
