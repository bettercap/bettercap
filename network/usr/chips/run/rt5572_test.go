package run

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func rt5572Board(t *testing.T, antenna uint16) (*Driver, *usb5370) {
	t.Helper()
	e := emulate5370(t)
	e.regs[rt2860ASICVerID] = 0x55920221
	e.regs[RT3070_EFUSE_CTRL] = RT3070_SEL_EFUSE
	put := func(word, v uint16) { binary.LittleEndian.PutUint16(e.rom[2*word:], v) }
	put(RT2860_EEPROM_ANTENNA, antenna)
	put(RT2860_EEPROM_CONFIG, 8)
	put(RT2860_EEPROM_LNA, 0x0602)
	put(RT2860_EEPROM_RSSI2_2GHZ, 0x0700)
	put(RT2860_EEPROM_RSSI1_5GHZ, 0x02fd)
	put(RT2860_EEPROM_RSSI2_5GHZ, 0x0900)
	put(RT5390_EEPROM_RF_IQ_COMPENSATION_CTL/2, 0xff39)
	profile, ok := usr.Lookup(vendorRalink, 0x5572)
	if !ok || profile.Info.ReceiveOnly || !slices.Equal(profile.Info.Bands, []int{2, 5}) {
		t.Fatal("missing dual-band monitor/transmit profile")
	}
	d := profile.New().(*Driver)
	if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
		t.Fatal(err)
	}
	return d, e
}

func Test5572MonitorCaptureAndHop(t *testing.T) {
	d, e := rt5572Board(t, 0x0f22)
	if d.nrxchains != 2 || len(d.Channels()) != 38 || slices.Contains(d.Channels(), 144) || d.lna != [4]byte{2, 6, 7, 9} || d.rfRev != RT5592_RF_5592 {
		t.Fatalf("unexpected board: %d chains, gains %v, channels %v", d.nrxchains, d.lna, d.Channels())
	}
	reads := make(chan chan []byte)
	err := d.openReceiver(t.Context(), func() (readBulk, error) {
		return func(ctx context.Context, p []byte) (int, error) {
			reply := make(chan []byte)
			select {
			case reads <- reply:
			case <-ctx.Done():
				return 0, ctx.Err()
			}
			select {
			case data := <-reply:
				return copy(p, data), nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.channel.Load() != 1 || e.rf[8] != 0xe2 || e.rf[9]&0x9f != 0x14 || e.rf[17] != 43 || e.bbp[254]&0x80 == 0 || e.regs[RT2860_MAC_SYS_CTRL] != RT2860_MAC_RX_EN|RT2860_MAC_TX_EN {
		t.Fatal("20 MHz crystal cold-start sequence")
	}
	// Hold one read across a hop. It must be discarded, even if it completes
	// with a structurally valid packet.
	pending := <-reads
	e.regs[RT5592_DEBUG_INDEX] = RT5592_SEL_XTAL
	for _, tc := range []struct {
		ch             int
		n, k, r12, agc byte
	}{
		{36, 0x56, 4, 0x2e, 0x30}, {100, 0x5b, 8, 0x0e, 0x32}, {136, 0x5e, 8, 0x0e, 0x36}, {165, 0x61, 1, 0x0e, 0x36},
	} {
		if err := d.SetChannel(tc.ch, true); err != nil {
			t.Fatal(err)
		}
		if e.rf[8] != tc.n || e.rf[9]&0x9f != 0x80|tc.k || e.rf[12] != tc.r12 || e.bbp[66] != tc.agc || e.bbp[75] != 0x46 || e.rf[1] != (RT3070_RF_BLOCK|RT3070_PLL_PD|RT3070_RX0_PD|RT3070_RX1_PD) || e.regs[RT2860_TX_BAND_CFG]&7 != RT2860_5G_BAND_SEL_P {
			t.Fatalf("wrong 5 GHz setup for channel %d: RF8=%x RF9=%x RF12=%x AGC=%x", tc.ch, e.rf[8], e.rf[9], e.rf[12], e.bbp[66])
		}
	}
	if err := d.SetChannel(144, true); err == nil || d.channel.Load() != 165 {
		t.Fatal("retuned on invalid channel")
	}

	// An HT QoS data header, its two hardware padding bytes and a three-byte body.
	mpdu := make([]byte, 31)
	mpdu[0] = 0x88
	copy(mpdu[28:], []byte{0x01, 0x02, 0x03})
	record := make([]byte, 64)
	binary.LittleEndian.PutUint32(record, 56)
	binary.LittleEndian.PutUint16(record[6:], 29)
	record[12], record[13] = 50, 24
	copy(record[20:28], bytes.Repeat([]byte{0xdd}, 8)) // extra two RXWI words
	copy(record[28:], mpdu)
	binary.LittleEndian.PutUint32(record[60:], RT2860_RX_L2PAD)
	// Return to the original channel before completing the initial read.
	if err := d.SetChannel(1, true); err != nil {
		t.Fatal(err)
	}
	pending <- record
	pending = <-reads
	select {
	case <-d.Frames():
		t.Fatal("received stale channel")
	default:
	}
	if err := d.SetChannel(165, true); err != nil {
		t.Fatal(err)
	}
	pending <- nil
	pending = <-reads
	pending <- record
	f := <-d.Frames()
	if !bytes.Equal(f.MPDU, mpdu) || !f.L2Pad || f.Freq != 5825 || f.RSSI != -47 {
		t.Fatalf("bad 24-byte RXWI or chain RSSI: %+v", f)
	}
	if err := d.Close(); err != nil || e.regs[RT2860_MAC_SYS_CTRL] != 0 || e.regs[RT2860_USB_DMA_CFG] != 0 {
		t.Fatalf("close: %v", err)
	}
	if _, ok := <-d.Frames(); ok {
		t.Fatal("receiver remained open")
	}
}

func Test5572ReferenceAntennaAndCrystal(t *testing.T) {
	d, e := rt5572Board(t, 0x0f0f)
	if d.nrxchains != 1 || d.ntxchains != 1 {
		t.Fatal("PAU09 factory antenna fallback")
	}
	e.regs[RT5592_DEBUG_INDEX] = RT5592_SEL_XTAL
	unplug := errors.New("endpoint unplugged")
	err := d.openReceiver(t.Context(), func() (readBulk, error) {
		if e.rf[8] != 0xf1 || e.rf[9]&0x9f != 2 || e.rf[1]&RT3070_RX1_PD != 0 || e.regs[RT2860_TX_PIN_CFG]&lnaPE1En != 0 {
			t.Fatal("single-chain 40 MHz crystal setup")
		}
		return nil, unplug
	})
	if !errors.Is(err, unplug) || d.channel.Load() != 0 || e.regs[RT2860_MAC_SYS_CTRL] != 0 {
		t.Fatalf("failed endpoint cleanup: %v", err)
	}
	e.regs[rt2860ASICVerID] = 0x53920221
	if err := d.Prepare(t.Context(), &e.usb, nil); err == nil {
		t.Fatal("RT5572 USB profile accepted an RT5392 MAC")
	}
}

func Test5572TransmitRateFollowsBand(t *testing.T) {
	d, _ := rt5572Board(t, 0x0f22)
	w := &recordWriter{}
	d.out = w
	d.open.Store(true)
	mpdu := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	for _, tc := range []struct {
		channel int
		phy     uint16
	}{
		{1, RT2860_PHY_CCK},
		{36, RT2860_PHY_OFDM},
		{165, RT2860_PHY_OFDM},
	} {
		d.channel.Store(int32(tc.channel))
		if err := d.InjectFrame(mpdu); err != nil {
			t.Fatal(err)
		}
		last := w.writes[len(w.writes)-1]
		if got := binary.LittleEndian.Uint16(last[4+2 : 4+4]); got != tc.phy {
			t.Fatalf("channel %d PHY field %#x want %#x", tc.channel, got, tc.phy)
		}
	}
}
