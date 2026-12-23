// SPDX-License-Identifier: ISC
// MT7663 eFuse power limits and hardware capability parsing follow Linux
// mt7615/eeprom.c and mt7615/eeprom.h.
package mt7663u

import "encoding/binary"

const (
	mt7663EEHWConf1         = 0x1b0
	mt7663EECalDataFlash    = 0x052
	mt7663EETx0_2GTarget    = 0x0e3
	mt7663EETx0_5GG0Target  = 0x245
	mt7663EETx1_5GG0Target  = 0x2b5
	mt7663EE5GRatePower     = 0x089
	mt7663EE2GRatePower     = 0x070 // Linux uses MT_EE_TX0_5G_G0_TARGET_POWER for MT7663 2G
	mt7663EERatePowerMask   = 0x3f
	mt7663EERatePowerSign   = 1 << 6
	mt7663EERatePowerEn     = 1 << 7
	mt7663EECalFlashTXDPD   = 1 << 0
	mt7663EECalFlashRXCal   = 1 << 1
	mt7663EEHWConf1TxMask   = 0x7
	mt7663MaxNSS            = 2
	mt7663DefaultPowerLevel = 20 // dBm
	mt7663EEPROMDCOCOff     = 1024
	mt7663EEPROMDCOCSize    = 256
	mt7663EEPROMTXDPDOff    = 1024 + 34*256
	mt7663EEPROMTXDPDSize   = 216
)

func eepromByte(e []byte, off int) byte {
	if off < 0 || off >= len(e) {
		return 0
	}
	return e[off]
}

func eepromU16(e []byte, off int) uint16 {
	if off < 0 || off+2 > len(e) {
		return 0
	}
	return binary.LittleEndian.Uint16(e[off:])
}

func mt7663HWConfig(e []byte) (txStreams byte, chainmask byte) {
	txMask := int(eepromByte(e, mt7663EEHWConf1) & mt7663EEHWConf1TxMask)
	if txMask == 0 || txMask > mt7663MaxNSS {
		txMask = mt7663MaxNSS
	}
	return byte(txMask), byte((1 << uint(txMask)) - 1)
}

func mt7663ChannelGroup(ch int) int {
	switch {
	case ch >= 184 && ch <= 196:
		return 0 // 5 GHz Japan
	case ch <= 48:
		return 1 // UNII-1
	case ch <= 64:
		return 2 // UNII-2A
	case ch <= 114:
		return 3 // UNII-2C/2E-1
	case ch <= 144:
		return 4 // UNII-2E-2
	case ch <= 161:
		return 5 // UNII-2E-3
	default:
		return 6 // UNII-3
	}
}

func mt7663TargetPowerIndex(ch, chain int) (int, bool) {
	if chain < 0 || chain > 1 {
		return 0, false
	}
	if ch <= 14 {
		return mt7663EETx0_2GTarget + (chain << 4), true
	}
	group := mt7663ChannelGroup(ch)
	if chain == 1 {
		return mt7663EETx1_5GG0Target + group*3, true
	}
	return mt7663EETx0_5GG0Target + group*3, true
}

func mt7663PowerDeltaIndex(ch int) int {
	if ch <= 14 {
		return mt7663EE2GRatePower
	}
	return mt7663EE5GRatePower
}

func mt7663RateDelta(e []byte, ch int) int {
	rateVal := eepromByte(e, mt7663PowerDeltaIndex(ch))
	if rateVal&^byte(mt7663EERatePowerMask) == mt7663EERatePowerSign|mt7663EERatePowerEn {
		return int(rateVal & mt7663EERatePowerMask)
	}
	return 0
}

func mt7663PathDelta(paths int) int {
	table := [...]int{0, 6, 9, 12, 14}
	if paths < 1 {
		paths = 1
	}
	if paths > len(table) {
		return 0
	}
	return table[paths-1]
}

// channelMaxPowerDBM implements mt7615_init_txpower for MT7663: target power
// is the maximum of the enabled chains' EEPROM target-power bytes, plus an
// optional signed EEPROM rate-power delta, rounded up from half-dBm units.
func mt7663ChannelMaxPowerDBM(e []byte, ch int) int {
	streams, _ := mt7663HWConfig(e)
	target := 0
	for chain := 0; chain < int(streams); chain++ {
		if idx, ok := mt7663TargetPowerIndex(ch, chain); ok {
			if v := int(eepromByte(e, idx)); v > target {
				target = v
			}
		}
	}
	if target == 0 {
		return mt7663DefaultPowerLevel
	}
	target += mt7663RateDelta(e, ch)
	power := (target + 1) / 2
	if power < 0 {
		return 0
	}
	if power > 127 {
		return 127
	}
	return power
}

// txPowerSKU mirrors mt7615_mcu_set_txpower_sku for MT7663: the effective
// power level (half dBm) minus the per-path delta is written to all 53 SKU
// bytes of the channel request.
func mt7663TxPowerSKU(e []byte, ch int) byte {
	streams, _ := mt7663HWConfig(e)
	level := mt7663DefaultPowerLevel
	if eepromMax := mt7663ChannelMaxPowerDBM(e, ch); eepromMax < level {
		level = eepromMax
	}
	power := level*2 - mt7663PathDelta(int(streams))
	if power < 0 {
		power = 0
	}
	if power > 127 {
		power = 127
	}
	return byte(power)
}

func mt7663CalData(e []byte, off, size int) []byte {
	out := make([]byte, size)
	if off >= 0 && off < len(e) {
		copy(out, e[off:])
	}
	return out
}
