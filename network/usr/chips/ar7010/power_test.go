package ar7010

import (
	"context"
	"encoding/binary"
	"slices"
	"testing"
)

func powerTestPHY(t *testing.T, family string, eeprom []byte) (*phy, *target) {
	t.Helper()
	var b Board
	b.family, b.eeprom = family, slices.Clone(eeprom)
	if err := b.decodeEEPROM(arEepromMagic); err != nil {
		t.Fatal(err)
	}
	tg := newTargetWithEeprom(family, eeprom)
	tg.endpoint = 1
	c := tg.control()
	c.endpoint = 1
	return &phy{c: c, ctx: context.Background(), board: &b}, tg
}

func fixChecksum(e []byte) {
	binary.LittleEndian.PutUint16(e[2:], 0)
	var sum uint16
	for i := 0; i < len(e); i += 2 {
		sum ^= binary.LittleEndian.Uint16(e[i:])
	}
	binary.LittleEndian.PutUint16(e[2:], sum^0xffff)
}

func TestAR7010PowerCalibration9280(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9280")
	p, tg := powerTestPHY(t, "AR7010+AR9280", eeprom)
	if err := p.initializePHY(1); err != nil {
		t.Fatal(err)
	}
	if (tg.regs[arPhyTPCRG1]&arPhyTpcRG1NumGain)>>14 != 1 ||
		(tg.regs[arPhyTPCRG1]&arPhyTpcRG1Gain1)>>16 != 1 {
		t.Fatalf("TPCRG1=%#x", tg.regs[arPhyTPCRG1])
	}
	tpcrg5 := tg.regs[arPhyTPCRG5]
	if tpcrg5&arPhyTpcRG5Overlap != 6 || (tpcrg5&arPhyTpcRG5Bound1)>>4 != 21 {
		t.Fatalf("TPCRG5=%#x", tpcrg5)
	}
	if _, ok := tg.regs[arPhyPDAdcBase]; !ok {
		t.Fatal("PDADC table not written")
	}
	wantRate := map[uint32]uint32{
		0x9934: 0x2c2c2c2c,
		0x9938: 0x2c2c2c2c,
		0xa234: 0x2c2c2c2c,
		0xa238: 0x26262a2a,
		0xa38c: 0x2c2c2c2c,
		0xa390: 0x282a2c2c,
		0xa3c8: 0x82,
		0x993c: 63,
	}
	for reg, want := range wantRate {
		if got := tg.regs[reg]; got != want {
			t.Fatalf("2GHz reg %#x = %#x want %#x", reg, got, want)
		}
	}
	if err := p.retune(36); err != nil {
		t.Fatal(err)
	}
	if got, want := tg.regs[0x9934], uint32(0x2c2c2c2c); got != want {
		t.Fatalf("5GHz rate1 = %#x want %#x", got, want)
	}
	if got, want := tg.regs[0x9938], uint32(0x282a2c2c); got != want {
		t.Fatalf("5GHz rate2 = %#x want %#x", got, want)
	}
	if got, want := tg.regs[0xa390], uint32(0x2426282a); got != want {
		t.Fatalf("5GHz rate6 = %#x want %#x", got, want)
	}
	// The 5GHz path must not overwrite the 2GHz-only CCK power words.
	if got, want := tg.regs[0xa238], uint32(0x26262a2a); got != want {
		t.Fatalf("5GHz touched CCK rate4: %#x", got)
	}
}

func TestAR7010PowerCalibrationOLC9280(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9280")
	binary.LittleEndian.PutUint16(eeprom[4:], 0xe013) // minor revision 19 enables OLP
	eeprom[36] = 1
	fixChecksum(eeprom)
	p, tg := powerTestPHY(t, "AR7010+AR9280", eeprom)
	if err := p.initializePHY(1); err != nil {
		t.Fatal(err)
	}
	if tg.regs[arPhyTxPwrCtrl6_0]&arPhyTxPwrCtrl6ErrMode != 3<<24 ||
		tg.regs[arPhyTxPwrCtrl6_1]&arPhyTxPwrCtrl6ErrMode != 3<<24 {
		t.Fatalf("OLPC error mode not set: %#x/%#x", tg.regs[arPhyTxPwrCtrl6_0], tg.regs[arPhyTxPwrCtrl6_1])
	}
	wantTPC := uint32(6 | 0x38<<4 | 0x38<<10 | 0x38<<16 | 0x38<<22)
	if got := tg.regs[arPhyTPCRG5]; got != wantTPC {
		t.Fatalf("OLPC TPCRG5=%#x want %#x", got, wantTPC)
	}
	if tg.regs[arPhyPDAdcBase] != 0 || tg.regs[arPhyPDAdcBase+20] != 0xffffffff {
		t.Fatalf("OLPC PDADC prefix wrong: %#x %#x", tg.regs[arPhyPDAdcBase], tg.regs[arPhyPDAdcBase+20])
	}
	st := p.board.olcState()
	if !st.gainInit || st.initPDADC != int(eeprom[defCalPier2GOff+10]) {
		t.Fatalf("OLPC state init=%v initPDADC=%d", st.gainInit, st.initPDADC)
	}
	if got := (tg.regs[arPhyTxPwrCtrl7] & arPhyTxPwrCtrl7InitGain) >> 19; got > 21 {
		t.Fatalf("OLPC initial gain index %d", got)
	}
	// Open loop uses a 2 half-dB CCK reduction relative to OFDM.
	if got, want := tg.regs[0xa234], uint32(0x2a2a2c2a); got != want {
		t.Fatalf("OLPC rate3=%#x want %#x", got, want)
	}
	if got, want := tg.regs[0xa238], uint32(0x24242828); got != want {
		t.Fatalf("OLPC rate4=%#x want %#x", got, want)
	}
	// Temperature compensation updates the gain table once.
	tg.regs[arPhyTxPwrCtrl4] = 40 << 1
	p.olcTemperatureCompensation()
	if st.pdadcDelta != 2 {
		t.Fatalf("temperature delta=%d want 2", st.pdadcDelta)
	}
	wantGain := uint32(st.originalGain[1]-2) << arPhyTxGainShift
	if got := tg.regs[ar9280TxGainTbl1+4] & arPhyTxGainMask; got != wantGain {
		t.Fatalf("temperature gain[1]=%#x want %#x", got, wantGain)
	}
}

func TestAR7010PowerCalibration9287OLC(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9287")
	eeprom[31] = 1 // open loop
	eeprom[33] = 2 // temperature slope
	fixChecksum(eeprom)
	p, tg := powerTestPHY(t, "AR7010+AR9287", eeprom)
	if err := p.initializePHY(1); err != nil {
		t.Fatal(err)
	}
	if tg.regs[arPhyTxPwrCtrl9]&arPhyTxPwrCtrl9ResDcRm == 0 {
		t.Fatal("AR9287 open-loop DC removal not enabled")
	}
	if (tg.regs[ar9287AnTxpc0] & ar9287AnTxpc0ModeMask) != ar9287AnTxpc0TempSense<<14 {
		t.Fatalf("AR9287 TXPC0=%#x", tg.regs[ar9287AnTxpc0])
	}
	if tg.regs[arPhyTxPwrCtrl6_0]&arPhyTxPwrCtrl6ErrMode != 3<<24 ||
		tg.regs[arPhyTxPwrCtrl6_1]&arPhyTxPwrCtrl6ErrMode != 3<<24 {
		t.Fatalf("AR9287 OLPC mode %#x/%#x", tg.regs[arPhyTxPwrCtrl6_0], tg.regs[arPhyTxPwrCtrl6_1])
	}
	if got := (tg.regs[arPhyCh0TxPwrCtrl11] >> 16) & 0xff; got != 40 {
		t.Fatalf("AR9287 chain0 OLPC power %d", got)
	}
	if got := (tg.regs[arPhyCh1TxPwrCtrl11] >> 16) & 0xff; got != 40 {
		t.Fatalf("AR9287 chain1 OLPC power %d", got)
	}
	st := p.board.olcState()
	if st.initPDADC != 40 {
		t.Fatalf("AR9287 initPDADC=%d", st.initPDADC)
	}
	tg.regs[arPhyTxPwrCtrl4] = 50 << 1
	p.olcTemperatureCompensation()
	wantDelta := uint32((50-40)*4/2) << 10
	if got := tg.regs[arPhyCh0TxPwrCtrl11] & arPhyTxPwrCtrl11Temp; got != wantDelta {
		t.Fatalf("AR9287 chain0 temp comp %#x want %#x", got, wantDelta)
	}
	if got := tg.regs[arPhyCh1TxPwrCtrl11] & arPhyTxPwrCtrl11Temp; got != wantDelta {
		t.Fatalf("AR9287 chain1 temp comp %#x want %#x", got, wantDelta)
	}
	wantRate := map[uint32]uint32{
		0x9934: 0x2c2c2c2c,
		0x9938: 0x2c2c2c2c,
		0xa234: 0x2c2c2c2c,
		0xa238: 0x26262a2a,
		0xa38c: 0x2c2c2c2c,
		0xa390: 0x282a2c2c,
		0x993c: 63,
	}
	for reg, want := range wantRate {
		if got := tg.regs[reg]; got != want {
			t.Fatalf("AR9287 reg %#x = %#x want %#x", reg, got, want)
		}
	}
	count := 0
	for _, w := range tg.writes {
		if w.addr == 0xa3c8 {
			count++
		}
	}
	if count != 1 || tg.regs[0xa3c8] != 0x246 {
		t.Fatalf("AR9287 power decrease writes=%d value=%#x", count, tg.regs[0xa3c8])
	}
}

func TestAR7010PowerCalibration9287CloseLoop(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9287")
	p, tg := powerTestPHY(t, "AR7010+AR9287", eeprom)
	if err := p.initializePHY(1); err != nil {
		t.Fatal(err)
	}
	if tg.regs[arPhyTPCRG5]&arPhyTpcRG5Overlap != 6 {
		t.Fatalf("AR9287 close-loop TPCRG5=%#x", tg.regs[arPhyTPCRG5])
	}
	if _, ok := tg.regs[arPhyPDAdcBase]; !ok {
		t.Fatal("AR9287 close-loop PDADC not written")
	}
	if got := tg.regs[0x9934]; got != 0x2c2c2c2c {
		t.Fatalf("AR9287 close-loop rate1=%#x", got)
	}
}
