package run

import (
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Test5372DualChainEFuseMonitor(t *testing.T) {
	profile, ok := usr.Lookup(vendorRalink, 0x5372)
	if !ok || profile.Info.ReceiveOnly || profile.Info.ProbeRequestsOnly {
		t.Fatal("missing transmit-capable RT5372 profile")
	}
	e := emulate5370(t)
	e.regs[rt2860ASICVerID] = 0x53920223
	e.regs[RT3070_EFUSE_CTRL] = RT3070_SEL_EFUSE
	binary.LittleEndian.PutUint16(e.rom[:], 0x5372)
	binary.LittleEndian.PutUint16(e.rom[RT2860_EEPROM_ANTENNA*2:], 0xff22)
	binary.LittleEndian.PutUint16(e.rom[RT2860_EEPROM_FREQ_LEDS*2:], 59)
	binary.LittleEndian.PutUint16(e.rom[RT2860_EEPROM_RSSI1_2GHZ*2:], 0x0201)
	binary.LittleEndian.PutUint16(e.rom[0x13c:], 0x5634)
	d := profile.New().(*Driver)
	if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
		t.Fatal(err)
	}
	if d.macVer != 0x5392 || d.rfRev != 0x5372 || d.ntxchains != 2 || d.nrxchains != 2 || d.freq != 59 || d.iqControl != 0x5634 {
		t.Fatalf("wrong board or eFUSE addressing: RF %x paths %d/%d freq %d IQ %x", d.rfRev, d.ntxchains, d.nrxchains, d.freq, d.iqControl)
	}
	unplug := errors.New("test bulk endpoint disconnect")
	e.usb.In = func(int) (*gousb.InEndpoint, error) {
		if e.bbp[3]&0x18 != 8 || e.bbp[88] != 0x90 || e.rf[1]&RT3070_RX1_PD == 0 || e.rf[56] != 0xc1 || e.regs[RT2860_TX_PIN_CFG]&lnaPE1En != lnaPE1En || e.regs[RT2860_MAC_SYS_CTRL] != RT2860_MAC_RX_EN|RT2860_MAC_TX_EN || e.regs[RT2860_AUTO_RSP_CFG] != 0 || e.bbp[158] != 3 || e.bbp[159] != 0x56 {
			t.Fatal("missing second receive chain, factory calibration or passive MAC setup")
		}
		return nil, unplug
	}
	if err := d.Open(t.Context()); !errors.Is(err, unplug) {
		t.Fatalf("bring-up: %v", err)
	}
	d.open.Store(true)
	for _, tc := range []struct {
		ch       int
		r23, r59 byte
	}{{1, 0xf, 0xc}, {5, 0xe, 0xb}, {7, 0xe, 0xa}, {10, 0xd, 9}, {14, 0xd, 8}} {
		if err := d.SetChannel(tc.ch, true); err != nil || e.rf[23] != tc.r23 || e.rf[59] != tc.r59 {
			t.Fatalf("channel %d RF23=%x RF59=%x: %v", tc.ch, e.rf[23], e.rf[59], err)
		}
	}
	d.macRev = 0x0222
	if err := d.SetChannel(12, false); err != nil || e.rf[59] != 0xb {
		t.Fatalf("pre-C trim: %v", err)
	}
	d.ctx = context.Background()
	d.frames = make(chan usr.Frame, 1)
	buf := make([]byte, 48)
	binary.LittleEndian.PutUint32(buf, 40)
	binary.LittleEndian.PutUint16(buf[6:], 24)
	buf[12], buf[13] = 50, 20
	buf[20] = 0x80
	d.handleRX(buf, 12)
	if f := <-d.frames; f.Freq != 2467 || f.RSSI != -36 || len(f.MPDU) != 24 {
		t.Fatalf("dual-chain RX %+v", f)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}
