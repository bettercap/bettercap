package ar7010

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type target struct {
	rom          bool
	pending      []byte
	endpoint     byte
	services     int
	regs         map[uint32]uint32
	writes       []setting
	commands     []uint16
	firmware     []byte
	mode         int
	bulkFirm     []byte
	disconnected chan struct{}
}

func fillModalFields(e []byte, off int, is9287 bool) {
	if is9287 {
		for i := 0; i < e9287ModalLen; i++ {
			e[off+i] = 0
		}
		binary.LittleEndian.PutUint32(e[off:], 0x11111111)
		binary.LittleEndian.PutUint32(e[off+4:], 0x22222222)
		binary.LittleEndian.PutUint32(e[off+8:], 0x1234)
		e[off+14] = 5
		e[off+15], e[off+16] = 10, 11
		e[off+17], e[off+18] = 20, 21
		e[off+19] = 25
		e[off+20], e[off+21], e[off+22] = 30, 31, 32
		e[off+23] = 40
		e[off+26] = 3 // xpdGain: gains 1 and 0
		e[off+27] = 0
		e[off+28], e[off+29] = 1, 2
		e[off+30], e[off+31] = 3, 4
		e[off+32] = 6 // pdGainOverlap
		e[off+33] = 2
		e[off+34], e[off+35] = 10, 11
		e[off+36] = 2 // ht40PowerIncForPdadc
		e[off+37], e[off+38] = 12, 13
		e[off+39], e[off+40] = 14, 15
		e[off+43], e[off+44] = 5, 6
		e[off+45], e[off+46], e[off+47], e[off+48] = 17, 18, 19, 20
		for i := 0; i < 5; i++ {
			binary.LittleEndian.PutUint16(e[off+79+4*i:], arNoSpur)
		}
		return
	}
	for i := 0; i < defModalLen; i++ {
		e[off+i] = 0
	}
	binary.LittleEndian.PutUint32(e[off:], 0x11111111)
	binary.LittleEndian.PutUint32(e[off+4:], 0x22222222)
	binary.LittleEndian.PutUint32(e[off+12:], 0x1234)
	e[off+19] = 5
	e[off+20], e[off+21] = 10, 11
	e[off+23], e[off+24] = 20, 21
	e[off+26] = 25
	e[off+31], e[off+32], e[off+33] = 30, 31, 32
	e[off+34] = 40
	e[off+38], e[off+39] = 3, 0 // xpdGain, xpd
	e[off+40], e[off+41] = 1, 2
	e[off+43], e[off+44] = 3, 4
	e[off+46] = 6 // pdGainOverlap
	e[off+47], e[off+48], e[off+49] = 5, 6, 2
	e[off+50], e[off+51] = 2, 2
	e[off+52], e[off+53] = 10, 11
	e[off+54] = 2 // ht40PowerIncForPdadc
	e[off+55], e[off+56] = 12, 13
	e[off+58], e[off+59] = 14, 15
	e[off+62], e[off+63] = 16, 17
	e[off+65], e[off+66] = 18, 19
	e[off+68], e[off+69] = 7, 8
	e[off+70] = arLnaLocalBias | arLnaForceXpa
	e[off+71] = 1
	for i := 0; i < 5; i++ {
		binary.LittleEndian.PutUint16(e[off+84+4*i:], arNoSpur)
	}
}

// fillDefCalPier writes a close-loop calibration record that is also usable
// as an AR9280 open-loop record for the fields the latter needs.
func fillDefCalPier(e []byte, off int) {
	for i := 0; i < defCalPierSize; i++ {
		e[off+i] = 0
	}
	// pwrPdg[4][5]
	pwr := [4][5]byte{
		{40, 44, 48, 52, 56},
		{28, 32, 36, 40, 44},
		{16, 20, 24, 28, 32},
		{8, 12, 16, 20, 24},
	}
	for g := range pwr {
		copy(e[off+g*5:], pwr[g][:])
	}
	// vpdPdg[4][5]
	vpd := [4][5]byte{
		{20, 40, 60, 80, 100},
		{40, 70, 100, 130, 160},
		{60, 100, 140, 180, 220},
		{80, 130, 180, 230, 255},
	}
	for g := range vpd {
		copy(e[off+20+g*5:], vpd[g][:])
	}
}

func fill9287CalPier(e []byte, off int) {
	for i := 0; i < e9287CalPierSize; i++ {
		e[off+i] = 0
	}
	// Close-loop pwrPdg[4][1] and vpdPdg[4][1].
	copy(e[off:], []byte{40, 32, 24, 16})
	copy(e[off+4:], []byte{30, 50, 80, 120})
	// Open-loop vpdPdg[0][0] and pcdac[0][0].
	e[off+10] = 40
	e[off+20] = 10
}

func fillPowerTables(e []byte, is9287 bool) {
	if is9287 {
		copy(e[e9287CalFreqOff:], []byte{112, 137, 162})
		for chain := 0; chain < 2; chain++ {
			for pier := 0; pier < ar9287Num2GCalPiers; pier++ {
				fill9287CalPier(e, e9287CalPierOff+(chain*ar9287Num2GCalPiers+pier)*e9287CalPierSize)
			}
		}
		bins := []byte{112, 137, 162}
		for i, b := range bins {
			base := e9287TargetCckOff + i*5
			e[base] = b
			copy(e[base+1:], []byte{40, 36, 32, 28})
			base = e9287Target2GOff + i*5
			e[base] = b
			copy(e[base+1:], []byte{44, 42, 40, 38})
			base = e9287Target2GHT20 + i*9
			e[base] = b
			copy(e[base+1:], []byte{44, 42, 40, 38, 36, 34, 32, 30})
		}
		e[e9287CtlIndexOff] = 0
		return
	}
	copy(e[defCalFreq5GOff:], []byte{76, 80, 84, 88, 92, 96, 100, 104})
	copy(e[defCalFreq2GOff:], []byte{112, 137, 162, 167})
	for chain := 0; chain < 3; chain++ {
		for pier := 0; pier < ar5416Num5GCalPiers; pier++ {
			fillDefCalPier(e, defCalPier5GOff+(chain*ar5416Num5GCalPiers+pier)*defCalPierSize)
		}
		for pier := 0; pier < ar5416Num2GCalPiers; pier++ {
			fillDefCalPier(e, defCalPier2GOff+(chain*ar5416Num2GCalPiers+pier)*defCalPierSize)
		}
	}
	for i, b := range []byte{76, 80, 84, 88, 92, 96, 100, 104} {
		base := defTarget5GOff + i*5
		e[base] = b
		copy(e[base+1:], []byte{36, 34, 32, 30})
		base = defTarget5GHT20Off + i*9
		e[base] = b
		copy(e[base+1:], []byte{40, 38, 36, 34, 32, 30, 28, 26})
	}
	for i, b := range []byte{112, 137, 162} {
		base := defTargetCckOff + i*5
		e[base] = b
		copy(e[base+1:], []byte{40, 36, 32, 28})
	}
	for i, b := range []byte{112, 137, 162, 167} {
		base := defTarget2GOff + i*5
		e[base] = b
		copy(e[base+1:], []byte{44, 42, 40, 38})
		base = defTarget2GHT20Off + i*9
		e[base] = b
		copy(e[base+1:], []byte{44, 42, 40, 38, 36, 34, 32, 30})
	}
	e[defCtlIndexOff] = 0
}

func makeEepromMap(family string) []byte {
	words, modals := eepromLayout(family)
	e := make([]byte, words*2)
	for i := range e {
		e[i] = 0xff
	}
	binary.LittleEndian.PutUint16(e[2:], 0)
	binary.LittleEndian.PutUint16(e[0:], uint16(len(e)))
	binary.LittleEndian.PutUint16(e[4:], 0xe00e)
	if family == "AR7010+AR9287" {
		e[6] = 2
	} else {
		e[6] = 3
	}
	e[7] = 0
	copy(e[12:18], []byte{0, 0x11, 0x22, 0x33, 0x44, 0x55})
	e[18], e[19] = 3, 3
	if family == "AR7010+AR9287" {
		e[31] = 0
		e[32] = 0xfb // pwrTableOffset -5
		fillModalFields(e, modals[0], true)
		fillPowerTables(e, true)
	} else {
		e[34] = 2 // original RX gain table
		e[36] = 0
		e[38] = 0 // original TX gain table
		e[42] = 0 // 5 GHz integer-N mode
		fillModalFields(e, defModal5G, false)
		fillModalFields(e, defModal2G, false)
		fillPowerTables(e, false)
	}
	var sum uint16
	for i := 0; i < len(e); i += 2 {
		sum ^= binary.LittleEndian.Uint16(e[i:])
	}
	binary.LittleEndian.PutUint16(e[2:], sum^0xffff)
	return e
}

func newTarget(family string) *target {
	eeprom := makeEepromMap(family)
	words, _ := eepromLayout(family)
	rom := &target{rom: true, regs: map[uint32]uint32{arEepromStatusData: arEepromMagic, arRTCStatus: arRTCStatusOn}, services: 0}
	for i := 0; i < words; i++ {
		addr := uint32(arEepromOffset + uint32(eepromStartLoc+i)<<arEepromShift)
		rom.regs[addr] = uint32(binary.LittleEndian.Uint16(eeprom[2*i:]))
	}
	return rom
}

func hasWrite(writes []setting, reg, mask, want uint32) bool {
	for _, w := range writes {
		if w.addr == reg && w.value&mask == want {
			return true
		}
	}
	return false
}

func (d *target) read(ctx context.Context, b []byte) (int, error) {
	if d.pending == nil {
		return 0, gousb.TransferStall
	}
	n := copy(b, d.pending)
	d.pending = nil
	return n, nil
}

func (d *target) send(ctx context.Context, b []byte) (int, error) {
	if d.rom {
		return 0, gousb.TransferStall
	}
	if b[0] == 0 {
		id := be.Uint16(b[8:])
		p := make([]byte, 8)
		switch id {
		case htcMsgConnect:
			d.services++
			p = append(p, 0, 3, b[10], b[11], 0, byte(d.services), 6, 0, 0, 0)
			if d.services == 1 {
				d.endpoint = 1
			}
		case htcMsgCfgPipe:
			p = append(p, 0, htcMsgCfgResp, 1, 0)
		case htcMsgSetup:
			return len(b), nil
		default:
			return 0, errors.New("bad HTC message")
		}
		be.PutUint16(p[2:], uint16(len(p)-8))
		d.pending = p
		return len(b), nil
	}
	if b[0] != d.endpoint {
		return 0, errors.New("wrong HTC endpoint")
	}
	cmd := be.Uint16(b[8:])
	d.commands = append(d.commands, cmd)
	rsp := slices.Clone(b[:12])
	switch cmd {
	case wmiGetVersion:
		rsp = append(rsp, 0, 1, 0, 4)
	case wmiRegRead:
		for pos := 12; pos < len(b); pos += 4 {
			reg := be.Uint32(b[pos:])
			val := d.regs[reg]
			if reg == arPhyAGCControl {
				val &^= arPhyAGCControlCal | arPhyAGCControlNF
			}
			if reg == arPhyTimingCtrl4 || reg == arPhyTimingCtrl4+0x1000 {
				val &^= arPhyTimingCtrl4DoCal
			}
			if reg == arPhyRFBusGrant {
				val |= 1
			}
			rsp = be.AppendUint32(rsp, val)
		}
	case wmiRegWrite:
		for pos := 12; pos < len(b); pos += 8 {
			reg, val := be.Uint32(b[pos:]), be.Uint32(b[pos+4:])
			d.regs[reg] = val
			d.writes = append(d.writes, setting{reg, val})
		}
	case wmiRegRMW:
		reg, set, clear := be.Uint32(b[12:]), be.Uint32(b[16:]), be.Uint32(b[20:])
		d.regs[reg] = d.regs[reg]&^clear | set
		d.writes = append(d.writes, setting{reg, d.regs[reg]})
	case wmiDisableInt, wmiEnableInt, wmiAthInit, wmiStartRecv, wmiStopRecv, wmiFlushRecv, wmiSetMode, wmiVAPCreate, wmiNodeCreate, wmiVAPRemove, wmiNodeRemove:
	default:
		return 0, errors.New("unexpected WMI command")
	}
	be.PutUint16(rsp[2:], uint16(len(rsp)-8))
	d.pending = rsp
	return len(b), nil
}

func (d *target) control() *control {
	return &control{read: d.read, write: d.send}
}

func (d *target) download(req byte, value, index uint16, data []byte) error {
	switch req {
	case downloadReq:
		d.firmware = append(d.firmware, data...)
	case downloadComplete:
		if value != uint16(firmwareText7010>>8) {
			return errors.New("bad firmware jump")
		}
		d.rom = false
		// Queue the one-shot HTC READY message.
		wire := make([]byte, 16)
		be.PutUint16(wire[2:], 8)
		be.PutUint16(wire[8:], htcMsgReadyID)
		be.PutUint16(wire[10:], htcCredits)
		be.PutUint16(wire[12:], 1)
		wire[14] = 16
		d.pending = wire
	default:
		return errors.New("unexpected vendor request")
	}
	return nil
}

type fakeWrite struct {
	writes [][]byte
	err    error
	short  bool
}

func (w *fakeWrite) WriteContext(_ context.Context, b []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	w.writes = append(w.writes, slices.Clone(b))
	if w.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}

type fakeRead struct {
	ch chan []byte
}

func (r *fakeRead) ReadContext(ctx context.Context, b []byte) (int, error) {
	select {
	case data := <-r.ch:
		if data == nil {
			return 0, io.EOF
		}
		return copy(b, data), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func makeFirmware() []byte {
	fw := make([]byte, 0x3000)
	binary.BigEndian.PutUint32(fw, 1)
	binary.BigEndian.PutUint32(fw[len(fw)-4:], 1)
	return fw
}

func TestAR7010TXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	data := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame    []byte
		data     bool
		endpoint byte
		hdr      int
	}{{mgmt, false, 5, 8}, {data, true, 6, 12}, {mgmt, false, 0, 8}, {data, true, 0, 12}} {
		buf, err := buildTXFrame(tc.frame, tc.endpoint, tc.data)
		if err != nil {
			t.Fatal(err)
		}
		wantEP := tc.endpoint
		if wantEP == 0 {
			wantEP = map[bool]byte{true: 6, false: 5}[tc.data]
		}
		if len(buf) != 4+8+tc.hdr+len(tc.frame) || binary.LittleEndian.Uint16(buf[2:]) != htcTXStreamTag || buf[4] != wantEP || !bytes.Equal(buf[4+8+tc.hdr:], tc.frame) {
			t.Fatalf("wire %x", buf)
		}
		if binary.LittleEndian.Uint16(buf) != uint16(len(buf)-4) || be.Uint16(buf[6:]) != uint16(tc.hdr+len(tc.frame)) {
			t.Fatalf("lengths %x", buf[:12])
		}
		if !tc.data && (buf[16] != athTxKeyClear || buf[17] != athTxKeyInvalid) {
			t.Fatalf("mgmt header %x", buf[12:20])
		}
		if tc.data && (buf[12] != athDataTypeNorm || buf[20] != athTxKeyClear || buf[21] != athTxKeyInvalid) {
			t.Fatalf("data header %x", buf[12:24])
		}
	}
	if _, err := buildTXFrame(nil, 5, false); err == nil {
		t.Fatal("accepted empty TX")
	}
	if _, err := buildTXFrame(make([]byte, athMaxFrame+1), 5, false); err == nil {
		t.Fatal("accepted oversized TX")
	}
}

func TestAR7010Driver(t *testing.T) {
	dir := t.TempDir()
	fw := makeFirmware()
	if err := os.WriteFile(filepath.Join(dir, firmwareName), fw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	tg := newTarget("AR7010+AR9280")
	u := &usr.USB{ControlOut: tg.download}
	rx := &fakeRead{ch: make(chan []byte, 4)}
	d := &driver{family: "AR7010+AR9280", openCtrl: func(*usr.USB) (*control, error) { return tg.control(), nil }, openRX: func(*usr.USB) (readPipe, error) { return rx, nil }, openTX: func(*usr.USB) (writePipe, error) { return &fakeWrite{}, nil }}
	ctx := context.Background()
	if err := d.Prepare(ctx, u, nil); !errors.Is(err, usr.ErrUSBRestart) {
		t.Fatalf("cold boot: %v", err)
	}
	if !bytes.Equal(tg.firmware, fw) || !d.awaitingBoot {
		t.Fatalf("firmware upload %d", len(tg.firmware))
	}
	if err := d.Prepare(ctx, u, nil); err != nil {
		t.Fatal(err)
	}
	if d.MAC().String() != "00:11:22:33:44:55" || d.adapter.FirmwareMajor != 1 || d.adapter.FirmwareMinor != 4 || !slices.Contains(d.Channels(), 165) {
		t.Fatalf("board %+v", d.adapter)
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit before open")
	}
	sink := &fakeWrite{}
	d.openTX = func(*usr.USB) (writePipe, error) { return sink, nil }
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if !slices.Contains(tg.commands, wmiVAPCreate) || !slices.Contains(tg.commands, wmiNodeCreate) || tg.regs[arCfg]&(arCfgSWRB|arCfgSWTB) == 0 || tg.regs[arDiagSW]&(arDiagRxDis|arDiagRxAbort) != 0 {
		t.Fatalf("monitor setup %x", tg.commands)
	}
	// AR9280 init tables, gain selection, chain masks and channel 1 synth.
	if tg.regs[ar9280Mode2G[0][0]] != ar9280Mode2G[0][4] || tg.regs[ar9280Common[0].addr] != ar9280Common[0].value {
		t.Fatalf("2 GHz init tables not applied")
	}
	if tg.regs[arPhyRXChainmask] != 3 || tg.regs[arPhyCalChainmask] != 3 || tg.regs[arSelfGenMask] != 3 || tg.regs[arPhyMode] != arPhyModeDynamic {
		t.Fatalf("chain/mode state rx=%x cal=%x self=%x mode=%x", tg.regs[arPhyRXChainmask], tg.regs[arPhyCalChainmask], tg.regs[arSelfGenMask], tg.regs[arPhyMode])
	}
	if !hasWrite(tg.writes, arPhyAGCControl, arPhyAGCControlCal, arPhyAGCControlCal) || !hasWrite(tg.writes, arPhyTimingCtrl4, arPhyTimingCtrl4DoCal, arPhyTimingCtrl4DoCal) {
		t.Fatal("calibration was not started")
	}
	if tg.regs[arPhySwitchCom] != 0x1234 || tg.regs[arPhyTimingCtrl4]&arPhyTimingCtrl4IQCorrI == 0 {
		t.Fatalf("board values not programmed %x %x", tg.regs[arPhySwitchCom], tg.regs[arPhyTimingCtrl4])
	}
	want2G := uint32(0x30000000) | uint32(usr.ChannelFreq(1)*65536/15)
	if tg.regs[arPhySynth]&0x3fffffff != want2G || d.tuned.Load() != 1 {
		t.Fatalf("2 GHz synth %#x want %#x", tg.regs[arPhySynth], want2G)
	}
	// A received HTC stream is delivered with the tuned frequency.
	chunk := rxChunkForTest(mgmt)
	rx.ch <- chunk
	select {
	case frame := <-d.Frames():
		if !bytes.Equal(frame.MPDU, mgmt) || frame.Freq != 2412 {
			t.Fatalf("frame %+v", frame)
		}
	case <-time.After(time.Second):
		t.Fatal("no frame delivered")
	}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != 44 {
		t.Fatalf("TX write %d", len(sink.writes))
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	if err := d.SetChannel(15, false); err == nil {
		t.Fatal("accepted invalid channel")
	}
	if err := d.SetChannel(14, false); err != nil {
		t.Fatal(err)
	}
	if tg.regs[arPhyCCKTx]&arPhyCCKJapan == 0 || d.tuned.Load() != 14 {
		t.Fatal("channel 14 tune failed")
	}
	if err := d.SetChannel(6, false); err != nil {
		t.Fatal(err)
	}
	if tg.regs[arPhyCCKTx]&arPhyCCKJapan != 0 {
		t.Fatal("channel 14 selector not cleared")
	}
	if err := d.SetChannel(36, false); err != nil {
		t.Fatalf("5 GHz tune failed: %v", err)
	}
	freq36 := usr.ChannelFreq(36)
	ndiv := uint32(freq36) * 3 / 60
	chansel := ((ndiv & 0x1ff) << 17) | ((ndiv & 0xfffffe00) * 2)
	want5G := uint32(3<<26) | chansel
	if tg.regs[arPhySynth]&0x3fffffff != want5G || d.tuned.Load() != 36 {
		t.Fatalf("5 GHz synth %#x want %#x", tg.regs[arPhySynth], want5G)
	}
	if tg.regs[ar9280Mode5G[0][0]] != ar9280Mode5G[0][1] {
		t.Fatal("5 GHz init tables not reloaded")
	}
	if tg.regs[arPhyMode] != 0 {
		t.Fatalf("5 GHz PHY mode %#x", tg.regs[arPhyMode])
	}
	if err := d.SetChannel(149, false); err != nil {
		t.Fatalf("fractional 5 GHz tune failed: %v", err)
	}
	freq149 := usr.ChannelFreq(149)
	want149 := uint32(1<<28) | uint32(freq149*0x8000/15)
	if tg.regs[arPhySynth]&0x3fffffff != want149 || tg.regs[arAnSynth9]&arAnSynth9RefDivA != 1<<27 {
		t.Fatalf("fractional synth %#x refdiv %#x want %#x", tg.regs[arPhySynth], tg.regs[arAnSynth9], want149)
	}
	sink.err = errors.New("failed")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short TX write: %v", err)
	}
	sink.short = false
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
}

func rxChunkForTest(mpdu []byte) []byte {
	data := append(slices.Clone(mpdu), 1, 2, 3, 4)
	status := make([]byte, rxStatusSize)
	be.PutUint16(status[8:], uint16(len(data)))
	status[12] = 54
	status[19] = 0xff
	status[20] = 0x0b
	htc := make([]byte, 8+rxStatusSize+len(data))
	htc[0] = rxEndpoint
	be.PutUint16(htc[2:], uint16(rxStatusSize+len(data)))
	copy(htc[8:], status)
	copy(htc[8+rxStatusSize:], data)
	stream := make([]byte, 4+len(htc))
	binary.LittleEndian.PutUint16(stream, uint16(len(htc)))
	binary.LittleEndian.PutUint16(stream[2:], rxStreamTag)
	copy(stream[4:], htc)
	return stream
}

func TestAR7010EEPROMAndRegistration(t *testing.T) {
	if len(usbIDs) != 8 {
		t.Fatal(len(usbIDs))
	}
	for _, id := range usbIDs {
		dev, ok := usr.Lookup(id.vid, id.pid)
		if !ok || dev.Info.ReceiveOnly || !dev.Info.Reenumerates || dev.Info.FirmwareName != firmwareName {
			t.Fatalf("profile %#04x:%#04x %+v", id.vid, id.pid, dev)
		}
	}
	for _, family := range []string{"AR7010+AR9280", "AR7010+AR9287"} {
		eeprom := makeEepromMap(family)
		b := Board{family: family, eeprom: slices.Clone(eeprom)}
		if err := b.decodeEEPROM(arEepromMagic); err != nil || b.MAC.String() != "00:11:22:33:44:55" || b.EEPROMVersion != 0xe00e {
			t.Fatalf("%s decode %v %+v", family, err, b.MAC)
		}
		if b.RXMask != 3 || b.TXMask != 3 {
			t.Fatalf("%s masks %d/%d", family, b.RXMask, b.TXMask)
		}
		if err := b.decodeEEPROM(0x1234); err == nil {
			t.Fatal("accepted bad magic")
		}
		bad := slices.Clone(eeprom)
		bad[2] ^= 0xff
		b.eeprom = bad
		if err := b.decodeEEPROM(arEepromMagic); err == nil {
			t.Fatal("accepted bad checksum")
		}
	}
	// AR9287 registration is 2.4 GHz only.
	for _, id := range usbIDs {
		if id.family == "AR7010+AR9287" {
			d := &driver{family: id.family}
			if slices.Contains(d.Channels(), 36) {
				t.Fatal("AR9287 advertised 5 GHz")
			}
		}
	}
	// Big-endian maps normalize base/header fields without losing the MAC.
	for _, big := range []bool{false, true} {
		for _, swap := range []bool{false, true} {
			e := makeEepromMap("AR7010+AR9280")
			var order binary.ByteOrder = binary.LittleEndian
			if big {
				order = binary.BigEndian
				e[7] = 1
			}
			order.PutUint16(e, uint16(len(e)))
			order.PutUint16(e[4:], 0xe00e)
			binary.LittleEndian.PutUint16(e[2:], 0)
			var sum uint16
			for i := 0; i < len(e); i += 2 {
				sum ^= binary.LittleEndian.Uint16(e[i:])
			}
			binary.LittleEndian.PutUint16(e[2:], sum^0xffff)
			magic := uint16(arEepromMagic)
			if swap {
				magic = bits.ReverseBytes16(arEepromMagic)
				for i := 0; i < len(e); i += 2 {
					e[i], e[i+1] = e[i+1], e[i]
				}
			}
			var b Board
			b.family, b.eeprom = "AR7010+AR9280", e
			if err := b.decodeEEPROM(magic); err != nil || b.MAC.String() != "00:11:22:33:44:55" || b.EEPROMVersion != 0xe00e {
				t.Fatalf("big=%v swap=%v decode %v %s", big, swap, err, b.MAC)
			}
		}
	}

	// Invalid firmware images.
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", t.TempDir())
	if err := Download(context.Background(), &usr.USB{}); err == nil {
		t.Fatal("loaded missing firmware")
	}
	path := filepath.Join(t.TempDir(), firmwareName)
	if err := os.WriteFile(path, make([]byte, 32), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Dir(path))
	if err := Download(context.Background(), &usr.USB{}); err == nil || err.Error() == "" {
		t.Fatal("accepted short firmware")
	}
	fw := makeFirmware()
	fw[len(fw)-1] ^= 1
	if err := os.WriteFile(path, fw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Download(context.Background(), &usr.USB{ControlOut: func(uint8, uint16, uint16, []byte) error { return nil }}); err == nil {
		t.Fatal("accepted bad firmware checksum")
	}
}

func TestAR7010RXDecoder(t *testing.T) {
	mpdu := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	data := append(slices.Clone(mpdu), 1, 2, 3, 4)
	status := make([]byte, rxStatusSize)
	be.PutUint16(status[8:], uint16(len(data)))
	status[12] = 54
	status[19] = 0xff
	status[20] = 0x0b
	htc := make([]byte, 8+rxStatusSize+len(data))
	htc[0] = rxEndpoint
	be.PutUint16(htc[2:], uint16(rxStatusSize+len(data)))
	copy(htc[8:], status)
	copy(htc[8+rxStatusSize:], data)
	stream := make([]byte, 4+len(htc))
	binary.LittleEndian.PutUint16(stream, uint16(len(htc)))
	binary.LittleEndian.PutUint16(stream[2:], rxStreamTag)
	copy(stream[4:], htc)
	// Transfer with padding after the record.
	wire := append(stream, 0, 0)
	var got []usr.Frame
	var s rxStream
	s.decode(wire, 2412, func(f usr.Frame) { got = append(got, f) })
	if len(got) != 1 || !bytes.Equal(got[0].MPDU, mpdu) || got[0].Freq != 2412 || got[0].RSSI != -95+54 || got[0].Rate != 12 {
		t.Fatalf("decoded %+v", got)
	}
	// Corrupt status is rejected.
	htc[8+10] = 1
	if _, ok := decodeRX(htc, 2412); ok {
		t.Fatal("accepted bad RX status")
	}
	// Split record is retained and completed by the next chunk.
	s = rxStream{}
	s.decode(stream[:10], 2412, func(f usr.Frame) { t.Fatal("premature frame") })
	htc[8+10] = 0
	s.decode(stream[10:], 2412, func(f usr.Frame) { got = append(got, f) })
	if len(got) != 2 {
		t.Fatal("split record lost")
	}
}

func fixEepromChecksum(e []byte) {
	binary.LittleEndian.PutUint16(e[2:], 0)
	var sum uint16
	for i := 0; i < len(e); i += 2 {
		sum ^= binary.LittleEndian.Uint16(e[i:])
	}
	binary.LittleEndian.PutUint16(e[2:], sum^0xffff)
}

func newTargetWithEeprom(family string, eeprom []byte) *target {
	words, _ := eepromLayout(family)
	rom := &target{rom: false, regs: map[uint32]uint32{arEepromStatusData: arEepromMagic, arRTCStatus: arRTCStatusOn}, services: 0}
	for i := 0; i < words; i++ {
		addr := uint32(arEepromOffset + uint32(eepromStartLoc+i)<<arEepromShift)
		rom.regs[addr] = uint32(binary.LittleEndian.Uint16(eeprom[2*i:]))
	}
	return rom
}

func TestAR7010PHY9287(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9287")
	tg := newTargetWithEeprom("AR7010+AR9287", eeprom)
	tg.endpoint = 1
	c := tg.control()
	c.endpoint = 1
	var b Board
	b.family, b.eeprom = "AR7010+AR9287", slices.Clone(eeprom)
	if err := b.decodeEEPROM(arEepromMagic); err != nil {
		t.Fatal(err)
	}
	p := &phy{c: c, ctx: context.Background(), board: &b}
	if err := p.initializePHY(1); err != nil {
		t.Fatal(err)
	}
	if tg.regs[ar9287Mode[0][0]] != ar9287Mode[0][4] || tg.regs[ar9287Common[0].addr] != ar9287Common[0].value {
		t.Fatal("AR9287 init tables not applied")
	}
	if tg.regs[ar9287CCKFirNormal[0].addr] != ar9287CCKFirNormal[0].value {
		t.Fatal("AR9287 normal CCK FIR not applied")
	}
	if tg.regs[arPhyRXChainmask] != 3 || tg.regs[arPhyCalChainmask] != 3 || tg.regs[arSelfGenMask] != 3 {
		t.Fatalf("AR9287 chain masks rx=%x cal=%x self=%x", tg.regs[arPhyRXChainmask], tg.regs[arPhyCalChainmask], tg.regs[arSelfGenMask])
	}
	if tg.regs[ar9287AnRF2G3Ch0]&^0x0001c000 == 0 || tg.regs[ar9287AnTop2]&arAnTop2XpaBias == 0 || tg.regs[arPhyTimingCtrl4]&arPhyTimingCtrl4IQCorrI == 0 {
		t.Fatalf("AR9287 board values missing: rf2g3=%x top2=%x timing4=%x", tg.regs[ar9287AnRF2G3Ch0], tg.regs[ar9287AnTop2], tg.regs[arPhyTimingCtrl4])
	}
	want := uint32(0x30000000) | uint32(usr.ChannelFreq(1)*65536/15)
	if tg.regs[arPhySynth]&0x3fffffff != want {
		t.Fatalf("AR9287 synth %#x want %#x", tg.regs[arPhySynth], want)
	}
	if err := p.initializePHY(36); err == nil {
		t.Fatal("AR9287 accepted a 5 GHz channel")
	}
	// Channel 14 selects the Japan CCK FIR table.
	if err := p.tuneSynth(14); err != nil {
		t.Fatal(err)
	}
	if tg.regs[ar9287CCKFirJapan[0].addr] != ar9287CCKFirJapan[0].value {
		t.Fatal("AR9287 Japan CCK FIR not applied")
	}
}

func TestAR7010PHYSpurAndIQ(t *testing.T) {
	eeprom := makeEepromMap("AR7010+AR9280")
	binary.LittleEndian.PutUint16(eeprom[defModal2G+84:], 1470) // 2447 MHz spur (10 MHz offset)
	fixEepromChecksum(eeprom)
	var b Board
	b.family, b.eeprom = "AR7010+AR9280", slices.Clone(eeprom)
	if err := b.decodeEEPROM(arEepromMagic); err != nil {
		t.Fatal(err)
	}
	tg := newTargetWithEeprom("AR7010+AR9280", eeprom)
	tg.endpoint = 1
	c := tg.control()
	c.endpoint = 1
	p := &phy{c: c, ctx: context.Background(), board: &b}
	p.mitigateSpur(6)
	if p.err != nil {
		t.Fatal(p.err)
	}
	if tg.regs[arPhyTimingCtrl4]&arPhyTimingCtrl4SpurRSSI == 0 ||
		tg.regs[arPhySpurReg]&arPhySpurEnableMaskPpm == 0 ||
		tg.regs[arPhyTiming11]&arPhyTiming11SpurAGC == 0 ||
		tg.regs[arPhyPilotMask1] == 0 || tg.regs[arPhyChannelMask1] == 0 {
		t.Fatalf("spur programming incomplete: timing4=%x spur=%x timing11=%x pilot=%x/%x",
			tg.regs[arPhyTimingCtrl4], tg.regs[arPhySpurReg], tg.regs[arPhyTiming11], tg.regs[arPhyPilotMask0], tg.regs[arPhyPilotMask1])
	}
	// Far-away spur leaves the mitigation register alone.
	binary.LittleEndian.PutUint16(eeprom[defModal2G+84:], 24000) // 4700 MHz
	fixEepromChecksum(eeprom)
	b.eeprom = slices.Clone(eeprom)
	if err := b.decodeEEPROM(arEepromMagic); err != nil {
		t.Fatal(err)
	}
	tg2 := newTargetWithEeprom("AR7010+AR9280", eeprom)
	tg2.endpoint = 1
	c2 := tg2.control()
	c2.endpoint = 1
	p2 := &phy{c: c2, ctx: context.Background(), board: &b}
	p2.mitigateSpur(1)
	if p2.err != nil {
		t.Fatal(p2.err)
	}
	if tg2.regs[arPhyTiming11]&arPhyTiming11SpurAGC != 0 {
		t.Fatal("far spur was enabled")
	}

	// One-chain IQ calibration coefficient calculation and enable bit.
	b.RXMask = 1
	tg3 := newTargetWithEeprom("AR7010+AR9280", eeprom)
	tg3.endpoint = 1
	tg3.regs[arPhyCalMeas0] = 8192
	tg3.regs[arPhyCalMeas0+4] = 4096
	tg3.regs[arPhyCalMeas0+8] = 256
	c3 := tg3.control()
	c3.endpoint = 1
	p3 := &phy{c: c3, ctx: context.Background(), board: &b}
	p3.iqCalibration()
	if p3.err != nil {
		t.Fatal(p3.err)
	}
	got := tg3.regs[arPhyTimingCtrl4]
	if got&arPhyTimingCtrl4IQCorrEn == 0 || (got&arPhyTimingCtrl4IQCorrI)>>5 != 59 || got&arPhyTimingCtrl4IQCorrQ != 15 || (got&arPhyTimingCtrl4IQCalLog)>>12 != 10 {
		t.Fatalf("IQ calibration timing_ctrl4=%#x", got)
	}
}
