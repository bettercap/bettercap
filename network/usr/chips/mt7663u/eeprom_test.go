package mt7663u

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
)

func testEEPROM() []byte {
	e := make([]byte, mt7663EepromSize)
	binary.LittleEndian.PutUint16(e, 0x7663)
	copy(e[4:], []byte{2, 1, 2, 3, 4, 5})
	return e
}

func TestMT7663HWConfig(t *testing.T) {
	e := testEEPROM()
	if stream, mask := mt7663HWConfig(e); stream != 2 || mask != 3 {
		t.Fatalf("default config streams=%d mask=%d", stream, mask)
	}
	e[mt7663EEHWConf1] = 1
	if stream, mask := mt7663HWConfig(e); stream != 1 || mask != 1 {
		t.Fatalf("1ss config streams=%d mask=%d", stream, mask)
	}
	e[mt7663EEHWConf1] = 2
	if stream, mask := mt7663HWConfig(e); stream != 2 || mask != 3 {
		t.Fatalf("2ss config streams=%d mask=%d", stream, mask)
	}
	e[mt7663EEHWConf1] = 7 // invalid > max_nss falls back to 2
	if stream, mask := mt7663HWConfig(e); stream != 2 || mask != 3 {
		t.Fatalf("invalid config streams=%d mask=%d", stream, mask)
	}
}

func TestMT7663TargetPowerParsing(t *testing.T) {
	e := testEEPROM()
	e[mt7663EEHWConf1] = 2
	e[mt7663EETx0_2GTarget] = 28
	e[mt7663EETx0_2GTarget+16] = 30
	e[mt7663EE2GRatePower] = 0xc2 // enabled, signed +2
	if got := mt7663ChannelMaxPowerDBM(e, 1); got != 16 {
		t.Fatalf("2GHz max power %d want 16 dBm", got)
	}
	// Without both enable+sign bits the delta is ignored.
	e[mt7663EE2GRatePower] = 0x82
	if got := mt7663ChannelMaxPowerDBM(e, 1); got != 15 {
		t.Fatalf("2GHz unsigned rate power %d want 15 dBm", got)
	}
	// 5GHz group 1 (channel 36) uses 0x248/0x2b8.
	e[mt7663EETx0_5GG0Target+3] = 36
	e[mt7663EETx1_5GG0Target+6] = 34
	e[mt7663EE5GRatePower] = 0xc1
	if got := mt7663ChannelMaxPowerDBM(e, 36); got != 19 {
		t.Fatalf("5GHz max power %d want 19 dBm", got)
	}
	// Channel 165 is group 6.
	e[mt7663EETx0_5GG0Target+18] = 40
	if got := mt7663ChannelMaxPowerDBM(e, 165); got != 21 {
		t.Fatalf("channel 165 max power %d want 21 dBm", got)
	}
	if idx, ok := mt7663TargetPowerIndex(1, 2); ok || idx != 0 {
		t.Fatalf("invalid chain index accepted: %d %v", idx, ok)
	}
	if mt7663ChannelGroup(196) != 0 || mt7663ChannelGroup(48) != 1 || mt7663ChannelGroup(64) != 2 ||
		mt7663ChannelGroup(114) != 3 || mt7663ChannelGroup(144) != 4 || mt7663ChannelGroup(161) != 5 {
		t.Fatal("channel group mapping wrong")
	}
	if got := mt7663PathDelta(1); got != 0 {
		t.Fatal(got)
	}
	if got := mt7663PathDelta(2); got != 6 {
		t.Fatal(got)
	}
	if got := mt7663PathDelta(0); got != 0 {
		t.Fatal(got)
	}
}

func TestMT7663ChanInfoRequestSKU(t *testing.T) {
	e := testEEPROM()
	e[mt7663EEHWConf1] = 2
	e[mt7663EETx0_2GTarget] = 28
	e[mt7663EETx0_2GTarget+16] = 30
	e[mt7663EE2GRatePower] = 0xc2
	req := chanInfoRequest(1, e)
	if len(req) != 76 || req[0] != 1 || req[1] != 1 || req[2] != mcuChanBW20 ||
		req[3] != 2 || req[4] != 3 || req[5] != mcuChanSwitchNormal || req[6] != 0 {
		t.Fatalf("channel request header %x", req[:7])
	}
	// EEPROM says 16 dBm; half-dBm 32 minus 2-chain delta 6 = 26.
	if !bytes.Equal(req[20:73], bytes.Repeat([]byte{26}, 53)) {
		t.Fatalf("2GHz SKU %x", req[20:73])
	}
	e[mt7663EETx0_5GG0Target+3] = 36
	e[mt7663EETx1_5GG0Target+6] = 34
	e[mt7663EE5GRatePower] = 0xc1
	req = chanInfoRequest(36, e)
	if !bytes.Equal(req[20:73], bytes.Repeat([]byte{32}, 53)) {
		t.Fatalf("5GHz SKU %x", req[20:73])
	}
	if req[73] != 0 || req[74] != 0 || req[75] != 0 {
		t.Fatalf("request tail %x", req[73:])
	}
	e[mt7663EEHWConf1] = 1
	req = chanInfoRequest(6, e)
	if req[3] != 1 || req[4] != 1 {
		t.Fatalf("1ss request streams %d mask %d", req[3], req[4])
	}
}

func TestMT7663CalibrationRequests(t *testing.T) {
	if mt7663DCOCFreqIndex(2412) != 30 || mt7663DCOCFreqIndex(2437) != 31 ||
		mt7663DCOCFreqIndex(2462) != 33 || mt7663DCOCFreqIndex(5180) != 3 {
		t.Fatalf("DCOC indices: %d %d %d %d", mt7663DCOCFreqIndex(2412), mt7663DCOCFreqIndex(2437), mt7663DCOCFreqIndex(2462), mt7663DCOCFreqIndex(5180))
	}
	if mt7663DCOCFreqIndex(5000) != -1 {
		t.Fatal("unexpected DCOC index")
	}
	if mt7663DPDFreqIndex(2412) != 44 || mt7663DPDFreqIndex(2437) != 45 ||
		mt7663DPDFreqIndex(2462) != 46 || mt7663DPDFreqIndex(5180) != 7 ||
		mt7663DPDFreqIndex(5000) != -1 {
		t.Fatalf("DPD indices: %d %d %d %d %d", mt7663DPDFreqIndex(2412), mt7663DPDFreqIndex(2437), mt7663DPDFreqIndex(2462), mt7663DPDFreqIndex(5180), mt7663DPDFreqIndex(5000))
	}
	e := make([]byte, mt7663EEPROMTXDPDOff+47*mt7663EEPROMTXDPDSize)
	dcocIdx := mt7663DCOCFreqIndex(2412)
	for i := 0; i < mt7663EEPROMDCOCSize; i++ {
		e[mt7663EEPROMDCOCOff+dcocIdx*mt7663EEPROMDCOCSize+i] = byte(i + 1)
	}
	dpdIdx := mt7663DPDFreqIndex(2412)
	for i := 0; i < mt7663EEPROMTXDPDSize; i++ {
		e[mt7663EEPROMTXDPDOff+dpdIdx*mt7663EEPROMTXDPDSize+i] = byte(255 - i)
	}
	dcoc := buildDCOCRequest(e, 1)
	if len(dcoc) != 268 || dcoc[0] != 1 || dcoc[1] != 0 ||
		binary.LittleEndian.Uint16(dcoc[4:]) != 2412 || dcoc[6] != mcuChanBW20 || dcoc[7] != 0 {
		t.Fatalf("DCOC header %x", dcoc[:12])
	}
	if dcoc[12] != 1 || dcoc[12+255] != 0 {
		t.Fatal("DCOC calibration data not copied")
	}
	dpd := buildDPDRequest(e, 1)
	if len(dpd) != 228 || dpd[0] != 1 || dpd[1] != 0 ||
		binary.LittleEndian.Uint16(dpd[4:]) != 2412 || dpd[7] != 0 {
		t.Fatalf("DPD header %x", dpd[:12])
	}
	if dpd[12] != 255 || dpd[12+215] != 40 {
		t.Fatal("DPD calibration data not copied")
	}
	// A channel missing from the calibration table asks firmware to run a
	// runtime calibration with zeroed data.
	miss := buildDCOCRequestForFreq(e, 5000)
	if miss[1] != 1 || !bytes.Equal(miss[12:], make([]byte, 256)) {
		t.Fatal("missing DCOC entry did not request runtime calibration")
	}
	miss = buildDPDRequestForFreq(e, 5000)
	if miss[1] != 1 || !bytes.Equal(miss[12:], make([]byte, 216)) {
		t.Fatal("missing DPD entry did not request runtime calibration")
	}
	// Short eFuse maps are zero padded instead of reading out of bounds.
	short := testEEPROM()
	short[mt7663EECalDataFlash] = mt7663EECalFlashRXCal | mt7663EECalFlashTXDPD
	dcoc = buildDCOCRequest(short, 1)
	if dcoc[1] != 0 || !bytes.Equal(dcoc[12:], make([]byte, 256)) {
		t.Fatal("short map DCOC data")
	}
	dpd = buildDPDRequest(short, 1)
	if dpd[1] != 0 || !bytes.Equal(dpd[12:], make([]byte, 216)) {
		t.Fatal("short map DPD data")
	}
}

func TestMT7663CalibrationCommandFlow(t *testing.T) {
	e := testEEPROM()
	target := newFakeTarget()
	d := &driver{eeprom: e, usb: &target.bus.usb, cmd: target.writeCommand, cmdRead: target.readResponse}
	if err := d.applyRXCalibration(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := d.applyTXDPD(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(target.commands) != 0 {
		t.Fatalf("calibration commands sent without flags: %d", len(target.commands))
	}
	e[mt7663EECalDataFlash] = mt7663EECalFlashRXCal | mt7663EECalFlashTXDPD
	if err := d.tuneMCU(context.Background(), 36); err != nil {
		t.Fatal(err)
	}
	var cmds []uint32
	for _, c := range target.commands {
		cmds = append(cmds, c.cmd)
	}
	want := []uint32{mcuExtCmd(mcuExtRXDCOCCal), mcuExtCmd(mcuExtTXDPDCal), mcuExtCmd(mcuExtChannelSwitch), mcuExtCmd(mcuExtTxPowerFeat)}
	if len(cmds) != len(want) {
		t.Fatalf("commands %x want %x", cmds, want)
	}
	for i := range want {
		if cmds[i] != want[i] {
			t.Fatalf("command %d = %#x want %#x", i, cmds[i], want[i])
		}
	}
	if len(target.commands[0].payload) != 268 || len(target.commands[1].payload) != 228 ||
		len(target.commands[2].payload) != 76 {
		t.Fatalf("payload lengths %d %d %d", len(target.commands[0].payload), len(target.commands[1].payload), len(target.commands[2].payload))
	}
	if binary.LittleEndian.Uint16(target.commands[0].payload[4:]) != 5180 || target.commands[0].payload[7] != 1 {
		t.Fatalf("DCOC channel payload %x", target.commands[0].payload[:12])
	}
	if binary.LittleEndian.Uint16(target.commands[1].payload[4:]) != 5180 || target.commands[1].payload[7] != 1 {
		t.Fatalf("DPD channel payload %x", target.commands[1].payload[:12])
	}
}
