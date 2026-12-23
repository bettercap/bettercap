package rtl8852

import (
	"context"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func testPhycap() []byte {
	m := make([]byte, phycapSize)
	for i := range m {
		m[i] = 0xff
	}
	set := func(addr int, v byte) { m[addr-phycapAddr] = v }
	set(0x5d6, 0x11) // TSSI path A group 0
	set(0x5ab, 0x22) // TSSI path B group 0
	set(0x5df, 0x1f) // thermal path A
	set(0x5dc, 0x03) // thermal path B
	set(0x5de, 0x23) // PA bias path A: 2G=3, 5G=2
	set(0x5db, 0x45) // PA bias path B: 2G=5, 5G=4
	set(0x5e9, 0xaa) // power_k valid marker
	return m
}

func TestRTL8852PhycapParsing(t *testing.T) {
	m := testPhycap()
	for _, f := range []family{family8852A, family8852B} {
		info := parsePhycap(m, f)
		if !info.pgThermalTrim || !info.pgPABiasTrim ||
			info.thermalTrim != [2]byte{0x1f, 0x03} ||
			info.paBiasTrim != [2]byte{0x23, 0x45} ||
			info.tssiTrim[0][0] != 0x11 || info.tssiTrim[1][0] != 0x22 {
			t.Fatalf("%s phycap %+v", f, info)
		}
		if info.powerKValid != (f == family8852B) {
			t.Fatalf("%s power_k_valid=%v", f, info.powerKValid)
		}
	}
	empty := make([]byte, phycapSize)
	for i := range empty {
		empty[i] = 0xff
	}
	info := parsePhycap(empty, family8852B)
	if info.pgThermalTrim || info.pgPABiasTrim || info.powerKValid || info.tssiTrim != [2][8]byte{} {
		t.Fatalf("unprogrammed phycap %+v", info)
	}
	if got := parsePhycap(nil, family8852A); got.pgThermalTrim || got.pgPABiasTrim {
		t.Fatalf("short phycap %+v", got)
	}
}

func TestRTL8852PowerTrimWrites(t *testing.T) {
	info := parsePhycap(testPhycap(), family8852A)
	fb := newFakeBus(family8852A, 2)
	r := registers{ctx: context.Background(), u: &fb.usb}
	if err := r.applyPowerTrim(family8852A, info); err != nil {
		t.Fatal(err)
	}
	for path, want := range []struct {
		tm2, biasa uint32
	}{
		{0xf0000, 3<<12 | 2<<16},
		{9 << 16, 5<<12 | 4<<16},
	} {
		base := uint32(0xc000 + path*0x1000)
		if got := fb.regs[base+rrTm2*4] & rrTm2Off; got != want.tm2 {
			t.Fatalf("A path %d TM2 trim %#x want %#x", path, got, want.tm2)
		}
		if got := fb.regs[base+rrBiasA*4] & (rrBiasATxg | rrBiasATxa); got != want.biasa {
			t.Fatalf("A path %d PA bias %#x want %#x", path, got, want.biasa)
		}
	}

	infoB := parsePhycap(testPhycap(), family8852B)
	fbB := newFakeBus(family8852B, 2)
	rB := registers{ctx: context.Background(), u: &fbB.usb}
	if err := rB.applyPowerTrim(family8852B, infoB); err != nil {
		t.Fatal(err)
	}
	// Last write is path B 5G PA bias (data 4) through SWSI.
	wantLast := uint32(4)<<16 | uint32(rrBiasA)<<20 | uint32(1)<<28 | bSwsiDataBitMaskEnV1
	if got := fbB.regs[rSwsiDataV1]; got != wantLast {
		t.Fatalf("B last SWSI data %#x want %#x", got, wantLast)
	}
	if got := fbB.regs[rSwsiBitMaskV1]; got != rrBiasATxa {
		t.Fatalf("B SWSI bitmask %#x", got)
	}
}

func TestRTL8852RCKAndRXDck(t *testing.T) {
	fb := newFakeBus(family8852A, 2)
	fb.regs[0xc000+rrRcks*4] = 1 << 3
	fb.regs[0xd000+rrRcks*4] = 1 << 3
	oldOut := fb.usb.ControlOut
	fb.usb.ControlOut = func(req byte, val, idx uint16, p []byte) error {
		addr := uint32(idx)<<16 | uint32(val)
		if err := oldOut(req, val, idx, p); err != nil {
			return err
		}
		// Model the RCK latch: triggering RCKC=0x240 updates the CA result.
		if getWidth(p) == 0x240 {
			switch addr {
			case 0xc000 + rrRckc*4:
				fb.regs[addr] = 5 << 10
			case 0xd000 + rrRckc*4:
				fb.regs[addr] = 7 << 10
			}
		}
		return nil
	}
	r := registers{ctx: context.Background(), u: &fb.usb}
	if err := r.calibrateInit(family8852A); err != nil {
		t.Fatal(err)
	}
	if got := fb.regs[0xc000+rrRckc*4]; got != 5 {
		t.Fatalf("RCK A path0 result %#x", got)
	}
	if got := fb.regs[0xd000+rrRckc*4]; got != 7 {
		t.Fatalf("RCK A path1 result %#x", got)
	}
	if got := fb.regs[0xc000+0x94*4] & rrDck2Cycle; got != 0xfc {
		t.Fatalf("DCK2 cycle %#x", got)
	}
	if got := fb.regs[phyCRBase+rS0RxDc2] & 0xf0; got != 0xf0 {
		t.Fatalf("RX DCK2 AFE setup %#x", got)
	}
	if got := fb.regs[phyCRBase+rP0NrBw] & bP0NrBwDbg; got != 0 {
		t.Fatalf("NRBW debug left set %#x", got)
	}

	fbB := newFakeBus(family8852B, 2)
	rB := registers{ctx: context.Background(), u: &fbB.usb}
	if err := rB.calibrateInit(family8852B); err != nil {
		t.Fatal(err)
	}
	if len(fbB.writes) == 0 {
		t.Fatal("B calibration wrote no registers")
	}
	if err := rB.calibrateChannel(family8852A); err != nil {
		t.Fatal(err)
	}
}

func TestRTL8852PrepareParsesPhycapAndOpenAppliesTrim(t *testing.T) {
	writeFirmwareFiles(t, family8852A, testFirmware())
	fb := newFakeBus(family8852A, 2)
	for len(fb.phy) < phycapAddr+phycapSize {
		fb.phy = append(fb.phy, 0xff)
	}
	copy(fb.phy[phycapAddr:phycapAddr+phycapSize], testPhycap())
	d := &driver{f: family8852A}
	d.open = func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
		return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() },
			(&txSink{}).write, (&txSink{}).write, nil
	}
	if err := d.Prepare(context.Background(), &fb.usb, nil); err != nil {
		t.Fatal(err)
	}
	if !d.trim.pgThermalTrim || !d.trim.pgPABiasTrim || d.trim.paBiasTrim != [2]byte{0x23, 0x45} {
		t.Fatalf("prepared trim %+v", d.trim)
	}
	if err := d.Open(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if got := fb.regs[0xc000+rrTm2*4] & rrTm2Off; got != 0xf0000 {
		t.Fatalf("open did not apply thermal trim: %#x", got)
	}
	if got := fb.regs[0xd000+rrBiasA*4] & (rrBiasATxg | rrBiasATxa); got != 5<<12|4<<16 {
		t.Fatalf("open did not apply PA bias trim: %#x", got)
	}
	// Channel changes rerun RX DCK.
	before := len(fb.writes)
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal(err)
	}
	if len(fb.writes) <= before {
		t.Fatal("channel calibration wrote nothing")
	}
}
