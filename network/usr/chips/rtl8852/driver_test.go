package rtl8852

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type fakeBus struct {
	usb       usr.USB
	f         family
	cut       byte
	regs      map[uint32]uint32
	phy       []byte
	efuseAddr uint32
	fwdl      bool
	fwStatus  byte
	failReads bool
	reads     []uint32
	writes    [][2]uint32
}

func newFakeBus(f family, cut byte) *fakeBus {
	macOff := efuseMAC8852A
	logSize := efuseLogSizeA
	if f == family8852B {
		macOff = efuseMAC8852B
		logSize = efuseLogSizeB
	}
	phy := encodeEFuse(logSize, map[int][]byte{
		macOff:         {0x02, 0x11, 0x22, 0x33, 0x44, 0x55},
		efuseRfeOffset: {0x07, 0xff},
	})
	fb := &fakeBus{
		f: f, cut: cut, fwStatus: 7, phy: phy,
		regs: map[uint32]uint32{
			rAxSysCfg1:     uint32(cut) << 12,
			rAxWlEfuseCtrl: bAxAutoloadSus,
			rAxSysPwCtrl:   bAxRdySyspwr,
			0x0006:         2,
		},
	}
	fb.usb.ControlIn = fb.controlIn
	fb.usb.ControlOut = fb.controlOut
	return fb
}

// encodeEFuse builds a physical eFuse image from logical map values.
func encodeEFuse(logicalSize int, values map[int][]byte) []byte {
	blocks := map[int]map[int][]byte{}
	for off, data := range values {
		for len(data) > 0 {
			blk := off / 8
			word := (off % 8) / 2
			if blocks[blk] == nil {
				blocks[blk] = map[int][]byte{}
			}
			b := make([]byte, 2)
			n := copy(b, data)
			blocks[blk][word] = b
			off += n
			data = data[n:]
		}
	}
	// Sort blocks by index for deterministic output.
	var order []int
	for blk := range blocks {
		order = append(order, blk)
	}
	slices.Sort(order)
	phy := make([]byte, efuseSecCtrl)
	for _, blk := range order {
		words := blocks[blk]
		var present uint8
		for w := range words {
			present |= 1 << w
		}
		wordEn := uint8(0xf) &^ present
		hdr1 := byte((blk >> 4) & 0x0f)
		hdr2 := byte((blk&0x0f)<<4) | wordEn
		phy = append(phy, hdr1, hdr2)
		for w := 0; w < 4; w++ {
			if b, ok := words[w]; ok {
				phy = append(phy, b...)
			}
		}
	}
	for len(phy) < efusePhySize {
		phy = append(phy, 0xff)
	}
	return phy
}

func widthMask(n int) uint32 {
	if n >= 4 {
		return 0xffffffff
	}
	if n <= 0 {
		return 0
	}
	return uint32(1<<(8*n) - 1)
}

func putWidth(p []byte, v uint32) {
	for i := range p {
		p[i] = byte(v >> (8 * i))
	}
}

func getWidth(p []byte) uint32 {
	var v uint32
	for i := range p {
		v |= uint32(p[i]) << (8 * i)
	}
	return v
}

func (f *fakeBus) controlIn(req byte, value, index uint16, p []byte) error {
	if req != rtw89VendorReq {
		return errors.New("bad vendor request")
	}
	if f.failReads {
		return errors.New("read failed")
	}
	addr := uint32(index)<<16 | uint32(value)
	f.reads = append(f.reads, addr)
	v := f.regs[addr]
	switch addr {
	case rAxEfuseCtrl:
		data := byte(0xff)
		if int(f.efuseAddr) < len(f.phy) {
			data = f.phy[f.efuseAddr]
		}
		v = bAxEfRdy | uint32(data)
	case rAxWcpuFwCtrl:
		if f.fwdl {
			v |= bAxH2cPathRdy | bAxFwdlPathRdy | uint32(f.fwStatus&7)<<5
			v &^= bAxWcpuFwdlEn
		}
	case rAxWlanXtalSiCtrl:
		v &^= bAxXtalSiCmdPoll
		f.regs[addr] = v
	case rSwsiV1:
		v |= bSwsiRDataDoneV1
	}
	putWidth(p, v)
	return nil
}

func (f *fakeBus) controlOut(req byte, value, index uint16, p []byte) error {
	if req != rtw89VendorReq {
		return errors.New("bad vendor request")
	}
	addr := uint32(index)<<16 | uint32(value)
	mask := widthMask(len(p))
	v := getWidth(p)
	switch addr {
	case rAxEfuseCtrl:
		f.efuseAddr = (v >> 16) & 0x7ff
	case rAxWcpuFwCtrl:
		old := f.regs[addr]
		nv := old&^mask | v&mask
		if v&bAxWcpuFwdlEn != 0 {
			f.fwdl = true
		} else if old&bAxWcpuFwdlEn != 0 {
			f.fwdl = false
		}
		f.regs[addr] = nv
	case 0x0005:
		if len(p) == 1 && v&1 != 0 {
			v &^= 1 // self-clearing power-good poll bit
		}
		f.regs[addr] = f.regs[addr]&^mask | v&mask
	case rAxSysPwCtrl:
		if v&bAxApfnOnmac != 0 {
			v &^= bAxApfnOnmac
		}
		v |= bAxRdySyspwr
		f.regs[addr] = f.regs[addr]&^mask | v&mask
	case rAxWlanXtalSiCtrl:
		f.regs[addr] = v &^ bAxXtalSiCmdPoll
	default:
		f.regs[addr] = f.regs[addr]&^mask | v&mask
	}
	f.writes = append(f.writes, [2]uint32{addr, v & mask})
	return nil
}

func writeFirmwareFiles(t *testing.T, f family, data []byte) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range f.firmwareNames() {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
}

func testFirmware() []byte {
	sec := bytes.Repeat([]byte{0x5a}, 2100)
	return makeFirmware(1, []secSpec{{0x200000, 0, sec, false, 0}}, false)
}

func TestRTL8852PrepareAndEFuse(t *testing.T) {
	for _, tc := range []struct {
		family family
		vid    uint16
		pid    uint16
		name   string
		fw     string
	}{
		{family8852A, 0x0bda, 0x885a, "Realtek RTL8852AU", "rtw8852a_fw.bin"},
		{family8852B, 0x0bda, 0xb832, "Realtek RTL8852BU", "rtw8852b_fw-1.bin"},
	} {
		fb := newFakeBus(tc.family, 2)
		dev, ok := usr.Lookup(tc.vid, tc.pid)
		if !ok || dev.Info.ReceiveOnly || dev.Info.Name != tc.name || dev.Info.FirmwareName != tc.fw || dev.InterfaceClass != gousb.ClassVendorSpec {
			t.Fatalf("%s profile %+v", tc.name, dev)
		}
		d := dev.New().(*driver)
		progressed := false
		if err := d.Prepare(context.Background(), &fb.usb, func(float64, string) { progressed = true }); err != nil {
			t.Fatalf("%s prepare: %v", tc.name, err)
		}
		if !progressed || d.MAC().String() != "02:11:22:33:44:55" || d.cut != 2 || d.rfe != 7 || !slices.Contains(d.Channels(), 165) {
			t.Fatalf("%s board mac=%s cut=%d rfe=%d", tc.name, d.MAC(), d.cut, d.rfe)
		}
		if d.MAC()[0]&3 != 2 || len(d.Channels()) != 39 {
			t.Fatalf("bad profile data")
		}
		if fb.regs[rAxScoreboard+3]&0x7f != 0 {
			t.Fatalf("power-down notification missing: %#x", fb.regs[rAxScoreboard+3])
		}
		if err := d.Prepare(context.Background(), &fb.usb, nil); err == nil {
			t.Fatal("double prepare accepted")
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRTL8852PrepareFallbackAndErrors(t *testing.T) {
	// Invalid factory MAC falls back to a locally administered address.
	fb := newFakeBus(family8852A, 1)
	off := efuseMAC8852A
	text := encodeEFuse(efuseLogSizeA, map[int][]byte{off: {0x01, 0x11, 0x22, 0x33, 0x44, 0x55}})
	fb.phy = text
	d := &driver{f: family8852A}
	if err := d.Prepare(context.Background(), &fb.usb, nil); err != nil {
		t.Fatalf("fallback prepare: %v", err)
	}
	if d.MAC()[0]&3 != 2 || slices.Equal(d.MAC(), []byte{1, 0x11, 0x22, 0x33, 0x44, 0x55}) {
		t.Fatalf("fallback MAC %s", d.MAC())
	}
	// Missing control endpoint and bad configuration.
	if err := (&driver{f: family8852A}).Prepare(context.Background(), nil, nil); err == nil {
		t.Fatal("accepted nil USB")
	}
	bad := newFakeBus(family8852A, 0)
	bad.regs[rAxSysCfg1] = 0xffffffff
	if err := (&driver{f: family8852A}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("accepted dead hardware")
	}
	// I/O errors propagate.
	ioBad := newFakeBus(family8852A, 0)
	ioBad.failReads = true
	if err := (&driver{f: family8852A}).Prepare(context.Background(), &ioBad.usb, nil); err == nil {
		t.Fatal("lost I/O error")
	}
	// Corrupt/unprogrammed eFuse map falls back to random too.
	mal := newFakeBus(family8852A, 0)
	mal.phy = make([]byte, efusePhySize)
	for i := range mal.phy {
		mal.phy[i] = 0xff
	}
	mal.phy[4] = 0
	mal.phy[5] = 0
	// Header block 0 with all words enabled -> zeros, malformed? decode returns
	// zero-filled logical map; MAC zero triggers invalid content fallback.
	d2 := &driver{f: family8852A}
	if err := d2.Prepare(context.Background(), &mal.usb, nil); err != nil {
		t.Fatalf("unprogrammed eFuse: %v", err)
	}
	if d2.MAC()[0]&3 != 2 {
		t.Fatalf("expected random MAC, got %s", d2.MAC())
	}
}

func TestRTL8852OpenDownloadTXAndTune(t *testing.T) {
	writeFirmwareFiles(t, family8852A, testFirmware())
	fb := newFakeBus(family8852A, 2)
	dev, _ := usr.Lookup(0x0bda, 0x885a)
	d := dev.New().(*driver)
	in := make(chan []byte, 2)
	tx, fw := &txSink{}, &txSink{}
	d.open = func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
		return func(ctx context.Context, p []byte) (int, error) {
			select {
			case b := <-in:
				if b == nil {
					return 0, errors.New("unplugged")
				}
				return copy(p, b), nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}, tx.write, fw.write, nil
	}
	ctx := context.Background()
	if err := d.Open(ctx); err == nil {
		t.Fatal("opened before prepare")
	}
	if err := d.Prepare(ctx, &fb.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.InjectFrame([]byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}); err == nil {
		t.Fatal("TX before open")
	}
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if len(fw.writes) != 3 {
		t.Fatalf("firmware packets %d", len(fw.writes))
	}
	// Header packet then two FWDL chunk packets (2020 + 80 bytes).
	if binary.LittleEndian.Uint32(fw.writes[0]) != uint32(fwdlRtw89DMAH2C)<<16 {
		t.Fatalf("header body0 %#x", fw.writes[0][:4])
	}
	if binary.LittleEndian.Uint32(fw.writes[1])&(1<<20) == 0 || len(fw.writes[1])-h2cDescSize != 2020 {
		t.Fatalf("fwdl packet %d", len(fw.writes[1]))
	}
	if binary.LittleEndian.Uint32(fw.writes[2])&(1<<20) == 0 || len(fw.writes[2])-h2cDescSize != 80 {
		t.Fatalf("fwdl tail packet %d", len(fw.writes[2]))
	}
	if !slices.ContainsFunc(fb.writes, func(w [2]uint32) bool { return w[0] == rAxWcpuFwCtrl && w[1]&bAxWcpuFwdlEn != 0 }) {
		t.Fatal("WCPU firmware download enable not written")
	}
	if fb.regs[rAxScoreboard+3] != 0x81 {
		t.Fatalf("scoreboard %#x", fb.regs[rAxScoreboard+3])
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(tx.writes) != 1 || len(tx.writes[0]) != txDescSize+len(mgmt) {
		t.Fatalf("tx writes %d", len(tx.writes))
	}
	if err := d.SetChannel(15, false); err == nil {
		t.Fatal("accepted invalid channel")
	}
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal(err)
	}
	if d.channel != 36 || d.ch.Load() != 36 {
		t.Fatalf("channel %d %d", d.channel, d.ch.Load())
	}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	info0 := binary.LittleEndian.Uint32(tx.writes[1][txBodySize:])
	if (info0>>16)&0x1ff != hwRateOFDM6 {
		t.Fatalf("5 GHz rate not selected: %#x", info0)
	}
	// Disconnect / close lifecycle.
	in <- nil
	select {
	case <-d.Disconnected():
	case <-time.After(time.Second):
		t.Fatal("disconnect missed")
	}
	if err := d.SetChannel(1, false); err == nil {
		t.Fatal("tuned after disconnect")
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
	if fb.regs[rAxScoreboard+3]&0x7f != 0 {
		t.Fatalf("shutdown scoreboard %#x", fb.regs[rAxScoreboard+3])
	}
}

func TestRTL8852TurnOnBAndTuneRegisters(t *testing.T) {
	writeFirmwareFiles(t, family8852B, testFirmware())
	fb := newFakeBus(family8852B, 1)
	dev, _ := usr.Lookup(0x0bda, 0xb832)
	d := dev.New().(*driver)
	d.open = func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
		return func(ctx context.Context, p []byte) (int, error) {
			<-ctx.Done()
			return 0, ctx.Err()
		}, (&txSink{}).write, (&txSink{}).write, nil
	}
	ctx := context.Background()
	if err := d.Prepare(ctx, &fb.usb, nil); err != nil {
		t.Fatalf("B prepare: %v", err)
	}
	if d.MAC().String() != "02:11:22:33:44:55" {
		t.Fatalf("B MAC %s", d.MAC())
	}
	if err := d.Open(ctx); err != nil {
		t.Fatalf("B open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	// 8852B power-on must touch the XTAL SI and DMAC/CMAC enable registers.
	if !slices.ContainsFunc(fb.writes, func(w [2]uint32) bool { return w[0] == rAxWlanXtalSiCtrl }) {
		t.Fatal("B power-on did not program XTAL SI")
	}
	if !slices.ContainsFunc(fb.writes, func(w [2]uint32) bool {
		return w[0] == rSwsiDataV1 && (w[1]>>20)&0xff == rrCfgCh
	}) {
		t.Fatal("B tune did not write SWSI RF CFGCH")
	}
	if err := d.SetChannel(6, false); err != nil {
		t.Fatal(err)
	}
	// 2.4 GHz channel check sets BAND_MODE and CCK enable.
	if fb.regs[rAxTxrateChk]&bAxBandMode == 0 {
		t.Fatalf("BAND_MODE not set: %#x", fb.regs[rAxTxrateChk])
	}
	if fb.regs[rMacPinSel+phyCRBase]&bChIdxSeg0 != uint32(6)<<16 {
		t.Fatalf("2G channel index %#x", fb.regs[rMacPinSel+phyCRBase])
	}
	for _, path := range []uint32{0xe000, 0xf000} {
		if v := fb.regs[path+(rrCfgCh&0xff)*4]; v&0xff != 6 || v&rrCfgChBand1 != 0 || v&rrCfgChBand0 != 0 || v&rrCfgChBw != cfgChBw20M<<10 || v&rrCfgChBw2 == 0 {
			t.Fatalf("2G RF CFGCH path %#x = %#x", path, v)
		}
	}
	if err := d.SetChannel(149, false); err != nil {
		t.Fatal(err)
	}
	if fb.regs[rAxTxrateChk]&bAxCheckCckEn == 0 || fb.regs[rAxTxrateChk]&bAxBandMode != 0 {
		t.Fatalf("5GHz channel check config: %#x", fb.regs[rAxTxrateChk])
	}
	if fb.regs[rMacPinSel+phyCRBase]&bChIdxSeg0 != 5<<4<<16 {
		t.Fatalf("5G channel index %#x", fb.regs[rMacPinSel+phyCRBase])
	}
	for _, path := range []uint32{0xe000, 0xf000} {
		if v := fb.regs[path+(rrCfgCh&0xff)*4]; v&0xff != 149 || v&rrCfgChBand1 == 0 || v&rrCfgChBand0 == 0 {
			t.Fatalf("5G RF CFGCH path %#x = %#x", path, v)
		}
	}
	// A verification failure is propagated by SetChannel and keeps state.
	fb.failReads = true
	if err := d.SetChannel(6, false); err == nil {
		t.Fatal("lost tune I/O error")
	}
	if d.channel != 149 || d.ch.Load() != 149 {
		t.Fatalf("channel changed after failed tune: %d/%d", d.channel, d.ch.Load())
	}
	fb.failReads = false
}

func TestRTL8852PowerAndFirmwareErrors(t *testing.T) {
	// Cancelled context propagates through the power sequence.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fbA := newFakeBus(family8852A, 0)
	r := registers{ctx: ctx, u: &fbA.usb}
	if err := r.powerOn(family8852A, 0); err == nil {
		t.Fatal("power-on ignored cancelled context")
	}
	if err := r.tune(family8852A, 15); err == nil {
		t.Fatal("accepted 15 MHz channel 15")
	}
	if err := (&registers{ctx: context.Background(), u: &fbA.usb}).tune(family8852B, 200); err == nil {
		t.Fatal("accepted unsupported channel 200")
	}
	// B XTAL SI timeout is reported by power-on.
	fbB := newFakeBus(family8852B, 0)
	fbB.usb.ControlIn = func(req byte, value, index uint16, p []byte) error {
		addr := uint32(index)<<16 | uint32(value)
		if addr == rAxWlanXtalSiCtrl {
			putWidth(p, bAxXtalSiCmdPoll)
			return nil
		}
		return fbB.controlIn(req, value, index, p)
	}
	fbB.regs[rAxWlanXtalSiCtrl] = bAxXtalSiCmdPoll
	if err := (&registers{ctx: context.Background(), u: &fbB.usb}).powerOn(family8852B, 0); err == nil {
		t.Fatal("accepted XTAL SI timeout")
	}
	// eFuse decode errors.
	if _, err := decodeLogicalEFuse(make([]byte, 4), efuseLogSizeA); err == nil {
		t.Fatal("accepted short physical map")
	}
	badPhy := make([]byte, efusePhySize)
	for i := range badPhy {
		badPhy[i] = 0xff
	}
	badPhy[4] = 0x0f
	badPhy[5] = 0xf0
	if _, err := decodeLogicalEFuse(badPhy, efuseLogSizeA); err == nil || !errors.Is(err, errInvalidEFuse) {
		t.Fatalf("malformed logical map error: %v", err)
	}
	// Firmware failure statuses.
	writeFirmwareFiles(t, family8852A, testFirmware())
	for status, want := range map[byte]string{2: "checksum", 3: "security", 4: "cut version", 0: "did not become ready"} {
		fbFail := newFakeBus(family8852A, 2)
		fbFail.fwStatus = status
		d := &driver{f: family8852A, open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
			return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, (&txSink{}).write, (&txSink{}).write, nil
		}}
		if err := d.Prepare(context.Background(), &fbFail.usb, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.Open(context.Background()); err == nil || !bytes.Contains([]byte(err.Error()), []byte(want)) {
			t.Fatalf("status %d: error %v want %q", status, err, want)
		}
	}
	// Missing firmware.
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(t.TempDir(), "absent"))
	d2 := &driver{f: family8852A}
	fb2 := newFakeBus(family8852A, 2)
	if err := d2.Prepare(context.Background(), &fb2.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d2.Open(context.Background()); err == nil {
		t.Fatal("opened without firmware")
	}
	// BU firmware fallback order.
	if names := family8852B.firmwareNames(); len(names) != 2 || names[0] != "rtw8852b_fw-1.bin" || names[1] != "rtw8852b_fw.bin" {
		t.Fatalf("BU firmware names %v", names)
	}
}
