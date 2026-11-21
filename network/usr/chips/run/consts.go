package run

// Human readable aliases for the generated register names (regs_gen.go), so
// the ported code stays close to the C while the generated constants keep
// their upstream spelling.
const (
	rt2860ASICVerID = RT2860_ASIC_VER_ID
	rt2860RF2850    = RT2860_RF_2850
	rt2860RF2750    = RT2860_RF_2750
	rt3070RF3052    = RT3070_RF_3052
	rt3070RF3020    = RT3070_RF_3020
	rt3070RF2020    = RT3070_RF_2020

	// Control requests of the RT2870/RT3070 boot ROM.
	usbReqReset       = RT2870_RESET
	usbReqWrite2      = RT2870_WRITE_2
	usbReqReadRegion1 = RT2870_READ_REGION_1
	usbReqEEPROMRead  = RT2870_EEPROM_READ

	// RT2860_LNA_PE0_EN is a two-identifier expression upstream.
	lnaPE0En = RT2860_LNA_PE_A0_EN | RT2860_LNA_PE_G0_EN
	lnaPE1En = RT2860_LNA_PE_A1_EN | RT2860_LNA_PE_G1_EN
)

// rfName mirrors run_get_rf().
func rfName(rev uint16) string {
	switch rev {
	case RT2860_RF_2820:
		return "RT2820"
	case RT2860_RF_2850:
		return "RT2850"
	case RT2860_RF_2720:
		return "RT2720"
	case RT2860_RF_2750:
		return "RT2750"
	case RT3070_RF_3020:
		return "RT3020"
	case RT3070_RF_2020:
		return "RT2020"
	case RT3070_RF_3021:
		return "RT3021"
	case RT3070_RF_3022:
		return "RT3022"
	case RT3070_RF_3052:
		return "RT3052"
	case RT3593_RF_3053:
		return "RT3053"
	case RT5592_RF_5592:
		return "RT5592"
	case RT5390_RF_5370:
		return "RT5370"
	case RT5390_RF_5372:
		return "RT5372"
	}
	return "unknown"
}
