package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// fakeBus emulates the register protocol: kick bits clear themselves, eFUSE
// reads return a byte array, BBP/RF accesses go through their CSR windows.
// That is enough to test every register sequence without hardware.
type fakeBus struct {
	regs     map[uint16]uint32
	efuse    []byte
	bbp      map[uint8]uint8
	rf       map[[2]uint8]uint8
	fwFrames [][]byte
	writes   int
}

func newFakeBus() *fakeBus {
	return &fakeBus{
		regs:  make(map[uint16]uint32),
		efuse: make([]byte, 512),
		bbp:   make(map[uint8]uint8),
		rf:    make(map[[2]uint8]uint8),
	}
}

func TestMT7601TXSuccessCounter(t *testing.T) {
	b := newFakeBus()
	d := newDriver(b)
	b.regs[MTW_TX_STA_CNT0] = 7
	b.regs[MTW_TX_STA_CNT1] = 5<<16 | 3
	if n, err := d.TXCount(); err != nil || n != 3 {
		t.Fatalf("success counter: got %d, %v", n, err)
	}
	b.regs[MTW_TX_STA_CNT1] = 1
	if n, err := d.TXCount(); err != nil || n != 4 {
		t.Fatalf("accumulated successes: got %d, %v", n, err)
	}
}

func (f *fakeBus) read(reg uint16) (uint32, error) { return f.regs[reg], nil }

func (f *fakeBus) write(reg uint16, val uint32) error {
	f.writes++

	switch reg {
	case MTW_EFUSE_CTRL:
		if val&MTW_EFSROM_KICK == 0 {
			return nil
		}
		addr := uint32(val&MTW_EFSROM_AIN_MASK) >> MTW_EFSROM_AIN_SHIFT
		for i := uint32(0); i < 4; i++ {
			var block [4]byte
			copy(block[:], f.efuse[addr+i*4:])
			f.regs[uint16(MTW_EFUSE_DATA0+i*4)] = binary.LittleEndian.Uint32(block[:])
		}
		f.regs[MTW_EFUSE_CTRL] = 0 // kick cleared, address found
	case MTW_BBP_CSR:
		if val&MTW_BBP_CSR_READ != 0 {
			r := uint8(val >> 8)
			f.regs[MTW_BBP_CSR] = uint32(f.bbp[r])
		} else {
			f.bbp[uint8(val>>8)] = uint8(val)
			f.regs[MTW_BBP_CSR] = 0
		}
	case MTW_RF_CSR:
		bank := uint8(val>>MT7601_BANK_SHIFT) & 0xf
		r := uint8(val >> 8)
		if val&MTW_RF_CSR_WRITE != 0 {
			f.rf[[2]uint8{bank, r}] = uint8(val)
			f.regs[MTW_RF_CSR] = 0
		} else {
			f.regs[MTW_RF_CSR] = uint32(f.rf[[2]uint8{bank, r}])
		}
	default:
		f.regs[reg] = val
	}
	return nil
}

func (f *fakeBus) write2(reg, val uint16) error { return f.write(reg, uint32(val)) }
func (f *fakeBus) readRegion(reg uint16, buf []byte) error {
	binary.LittleEndian.PutUint32(buf, f.regs[reg])
	return nil
}
func (f *fakeBus) writeRegion(reg uint16, buf []byte) error { return nil }
func (f *fakeBus) writeFW(payload []byte) error {
	f.fwFrames = append(f.fwFrames, payload)
	return nil
}

// setEfuseWord writes a little endian 16-bit word at eFUSE word address addr.
func (f *fakeBus) setEfuseWord(addr uint16, val uint16) {
	binary.LittleEndian.PutUint16(f.efuse[addr*2:], val)
}

func TestEFuseRead(t *testing.T) {
	f := newFakeBus()
	d := newDriver(f)

	// Word 3 lives in the first 16-byte block, second half of DATA0.
	f.setEfuseWord(3, 0xbeef)

	got, err := d.efuseRead2(3)
	if err != nil {
		t.Fatalf("efuseRead2: %v", err)
	}
	if got != 0xbeef {
		t.Errorf("word 3 = %#x, want 0xbeef", got)
	}

	// Word 8 crosses into the second block / DATA2.
	f.setEfuseWord(8, 0x1234)
	if got, err = d.efuseRead2(8); err != nil || got != 0x1234 {
		t.Errorf("word 8 = %#x (%v), want 0x1234", got, err)
	}
}

func TestReadEEPROM(t *testing.T) {
	f := newFakeBus()
	d := newDriver(f)

	f.setEfuseWord(MTW_EEPROM_CHIPID, 0x7601)
	f.setEfuseWord(MTW_EEPROM_ANTENNA, 0x11) // 1T1R
	f.setEfuseWord(MTW_EEPROM_MAC01, 0x2211)
	f.setEfuseWord(MTW_EEPROM_MAC23, 0x4433)
	f.setEfuseWord(MTW_EEPROM_MAC45, 0x6655)
	f.setEfuseWord(MTW_EEPROM_LNA, 0x2211)        // lna0=0x11, lna1=0x22
	f.setEfuseWord(MTW_EEPROM_RSSI1_2GHZ, 0x0302) // ant A=2, ant B=3

	for i := 0; i < 7; i++ {
		f.setEfuseWord(uint16(MTW_EEPROM_PWR2GHZ_BASE1)+uint16(i), 0x0f14)
		f.setEfuseWord(uint16(MTW_EEPROM_PWR2GHZ_BASE2)+uint16(i), 0x0f14)
	}

	if err := d.readEEPROM(); err != nil {
		t.Fatalf("readEEPROM: %v", err)
	}

	if d.mac.String() != "11:22:33:44:55:66" {
		t.Errorf("mac = %s", d.mac)
	}
	if d.rfRev != 0x7601 {
		t.Errorf("rf rev = %#x", d.rfRev)
	}
	if d.ntxchains != 1 || d.nrxchains != 1 {
		t.Errorf("chains = %dT%dR, want 1T1R", d.ntxchains, d.nrxchains)
	}
	if d.lna[0] != 0x11 || d.lna[1] != 0x22 {
		t.Errorf("lna = %v", d.lna[:2])
	}
	if d.txpow1[0] != 0x14 {
		t.Errorf("txpow1[0] = %d, want 20", d.txpow1[0])
	}
}

func TestSetChannelWritesRF(t *testing.T) {
	f := newFakeBus()
	d := newDriver(f)
	d.asicVer = 0x7601
	d.lna[0] = 2
	d.txpow1[0] = 10

	entry := rfChannels[0]
	if err := d.setChannel(int(entry.channel)); err != nil {
		t.Fatalf("setChannel: %v", err)
	}

	for _, kv := range [][2]uint8{{17, entry.r17}, {18, entry.r18}, {19, entry.r19}, {20, entry.r20}} {
		if got := f.rf[[2]uint8{0, kv[0]}]; got != kv[1] {
			t.Errorf("RF0/%d = %#x, want %#x", kv[0], got, kv[1])
		}
	}

	if got := f.bbp[62]; got != 0x37-2 {
		t.Errorf("BBP62 = %#x, want %#x", got, 0x37-2)
	}
	if got := f.bbp[178]; got != 0xff {
		t.Errorf("BBP178 = %#x, want 0xff", got)
	}
	if _, ok := f.rf[[2]uint8{0, 4}]; !ok {
		t.Error("VCO calibration did not touch RF0/4")
	}
	if d.chanGroup != 0 {
		t.Errorf("channel group = %d, want 0", d.chanGroup)
	}
}

func TestParseRX(t *testing.T) {
	mpdu := make([]byte, 24)
	mpdu[0] = 0x80 // beacon

	rxwi := make([]byte, rxwiSize)
	binary.LittleEndian.PutUint16(rxwi[6:8], uint16(len(mpdu)))
	binary.LittleEndian.PutUint16(rxwi[10:12], 0) // CCK
	rxwi[12] = 30

	dmaLen := rxwiSize + len(mpdu)
	buf := make([]byte, 4+dmaLen+rxdSize)
	binary.LittleEndian.PutUint32(buf, uint32(dmaLen))
	copy(buf[4:], rxwi)
	copy(buf[4+rxwiSize:], mpdu)

	frames := parseRX(buf)
	if len(frames) != 1 {
		t.Fatalf("got %d frames, want 1", len(frames))
	}
	if len(frames[0].MPDU) != len(mpdu) {
		t.Errorf("mpdu length = %d, want %d", len(frames[0].MPDU), len(mpdu))
	}
	if frames[0].RSSI[0] != 30 {
		t.Errorf("rssi = %d, want 30", frames[0].RSSI[0])
	}
	if got := phyRate(frames[0].Phy); got != 2 {
		t.Errorf("rate = %d, want 2", got)
	}

	// CRC error flag must be surfaced for the caller to drop the frame.
	binary.LittleEndian.PutUint32(buf[4:8], MTW_RX_CRCERR)
	if frames = parseRX(buf); len(frames) != 1 || !frames[0].BadCRC {
		t.Errorf("CRC error not reported: %+v", frames)
	}
}

func TestBuildTXFrame(t *testing.T) {
	mpdu := make([]byte, 24)
	mpdu[0] = 0x80

	buf := buildTXFrame(mpdu, true)

	if len(buf) != txdSize+txwiSize+len(mpdu) {
		t.Fatalf("frame length = %d", len(buf))
	}
	if got := binary.LittleEndian.Uint16(buf[0:2]); int(got) != txwiSize+len(mpdu) {
		t.Errorf("txd len = %d, want %d", got, txwiSize+len(mpdu))
	}
	flags := binary.LittleEndian.Uint16(buf[2:4])
	if flags&MTW_TXD_80211 == 0 || flags&MTW_TXD_WIV == 0 {
		t.Errorf("management flags missing: %#x", flags)
	}
	if got := buf[txdSize+5]; got != 0xff {
		t.Errorf("wcid = %#x, want 0xff", got)
	}
	if got := binary.LittleEndian.Uint16(buf[txdSize+6 : txdSize+8]); int(got) != len(mpdu) {
		t.Errorf("txwi len = %d, want %d", got, len(mpdu))
	}

	// Data frames must not set the 802.11/WIV bits.
	if flags = binary.LittleEndian.Uint16(buildTXFrame(mpdu, false)[2:4]); flags&MTW_TXD_80211 != 0 {
		t.Errorf("data frame set management flags: %#x", flags)
	}
}

func TestParseUcode(t *testing.T) {
	payload := make([]byte, mcuIVBLen+16)
	buf := make([]byte, 32+len(payload))
	binary.LittleEndian.PutUint32(buf[0:4], uint32(mcuIVBLen+16)) // ILM
	binary.LittleEndian.PutUint32(buf[4:8], 0)                    // DLM
	binary.LittleEndian.PutUint16(buf[10:12], 0x1234)             // FW ver
	copy(buf[32:], payload)

	hdr, got, err := parseUcode(buf)
	if err != nil {
		t.Fatalf("parseUcode: %v", err)
	}
	if hdr.FWVer != 0x1234 {
		t.Errorf("fw ver = %#x", hdr.FWVer)
	}
	if len(got) != len(payload) {
		t.Errorf("payload = %d bytes, want %d", len(got), len(payload))
	}

	if _, _, err := parseUcode(buf[:16]); err == nil {
		t.Error("a truncated header should be rejected")
	}
	if _, _, err := parseUcode(append(buf, 0)[:len(buf)-8]); err == nil {
		t.Error("a truncated payload should be rejected")
	}
}

func Test7601DescriptorOrderedEndpoints(t *testing.T) {
	var ins, outs []int
	u := &usr.USB{
		In:  func(n int) (*gousb.InEndpoint, error) { ins = append(ins, n); return &gousb.InEndpoint{}, nil },
		Out: func(n int) (*gousb.OutEndpoint, error) { outs = append(outs, n); return &gousb.OutEndpoint{}, nil },
	}
	_, err := open7601Endpoints(u, []int{7, 2}, []int{9, 3, 4, 2, 6, 1})
	if err != nil || !slices.Equal(ins, []int{7, 2}) || !slices.Equal(outs, []int{9, 4}) {
		t.Fatalf("endpoints %v/%v, err %v", ins, outs, err)
	}
	if _, err := open7601Endpoints(u, []int{7}, []int{9, 3}); err == nil {
		t.Fatal("accepted incomplete endpoint descriptors")
	}
}

func Test7601ReceiveRetune(t *testing.T) {
	d := newDriver(newFakeBus())
	d.ctx = t.Context()
	d.frames, d.done = make(chan usr.Frame, 3), make(chan struct{})
	if err := d.setChannel(1); err != nil {
		t.Fatal(err)
	}
	i := 0
	d.rxLoop(read7610Func(func(_ context.Context, b []byte) (int, error) {
		i++
		switch i {
		case 1:
			if err := d.SetChannel(6, false); err != nil {
				t.Fatal(err)
			}
		case 2:
			// Even a read that starts and ends on 6 spans two different tunes.
			for _, ch := range []int{11, 6} {
				if err := d.SetChannel(ch, false); err != nil {
					t.Fatal(err)
				}
			}
		case 4:
			return 0, io.EOF
		}
		const size = rxwiSize + 24
		binary.LittleEndian.PutUint32(b, size)
		binary.LittleEndian.PutUint16(b[4+6:], 24)
		b[4+rxwiSize] = byte(i)
		return 4 + size + rxdSize, nil
	}))
	f, ok := <-d.frames
	if !ok || f.Freq != 2437 || f.MPDU[0] != 3 {
		t.Fatalf("frame %+v", f)
	}
	if _, ok := <-d.frames; ok {
		t.Fatal("delivered a read across a retune")
	}
}

func TestBuildTXFrame02(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	data := []byte{0x08, 0, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame   []byte
		channel int
		qsel    uint32
		rate    uint16
	}{
		{mgmt, 1, 0, 0},
		{mgmt, 36, 0, 1 << 13},
		{data, 1, 2 << 25, 0},
		{data, 149, 2 << 25, 1 << 13},
	} {
		buf, err := buildTXFrame02(tc.frame, tc.channel)
		if err != nil {
			t.Fatal(err)
		}
		h := binary.LittleEndian.Uint32(buf)
		if h&0xffff != uint32((20+len(tc.frame)+3)&^3) || h&(1<<19) == 0 || h&(1<<24) == 0 || h&(3<<25) != tc.qsel {
			t.Fatalf("chan %d header %#08x", tc.channel, h)
		}
		if binary.LittleEndian.Uint16(buf[6:8]) != tc.rate || binary.LittleEndian.Uint16(buf[10:12]) != uint16(len(tc.frame)) || buf[9] != 0xff {
			t.Fatalf("chan %d txwi %x", tc.channel, buf[4:24])
		}
		if !bytes.Equal(buf[24:24+len(tc.frame)], tc.frame) || !bytes.Equal(buf[len(buf)-4:], make([]byte, 4)) {
			t.Fatalf("chan %d payload/footer mismatch %x", tc.channel, buf)
		}
	}
	if _, err := buildTXFrame02(nil, 1); err == nil {
		t.Fatal("accepted empty frame")
	}
	if _, err := buildTXFrame02(make([]byte, 4097), 1); err == nil {
		t.Fatal("accepted oversized frame")
	}
}

func TestMT7601MonitorTXEnable(t *testing.T) {
	f := newFakeBus()
	d := newDriver(f)
	if err := d.txrxEnable(); err != nil {
		t.Fatal(err)
	}
	if f.regs[MTW_AUTO_RSP_CFG] != 0 || f.regs[MTW_MAC_SYS_CTRL] != MTW_MAC_RX_EN|MTW_MAC_TX_EN ||
		f.regs[MTW_USB_DMA_CFG]&MTW_USB_TX_EN == 0 || f.regs[MTW_WPDMA_GLO_CFG]&MTW_TX_DMA_EN == 0 {
		t.Fatalf("monitor TX/RX state auto_rsp=%x mac=%x usb=%x wpdma=%x",
			f.regs[MTW_AUTO_RSP_CFG], f.regs[MTW_MAC_SYS_CTRL], f.regs[MTW_USB_DMA_CFG], f.regs[MTW_WPDMA_GLO_CFG])
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit without USB endpoint succeeded")
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX frame")
	}
}

func TestAllMT76ProfilesTransmit(t *testing.T) {
	counts := map[string]int{}
	for _, dev := range usr.Devices() {
		switch dev.Info.Name {
		case "MediaTek MT7601U", "MediaTek MT7610U":
			counts[dev.Info.Name]++
			if dev.Info.ReceiveOnly || dev.Info.ProbeRequestsOnly {
				t.Fatalf("%s %04x:%04x is not transmit-capable: %+v", dev.Info.Name, dev.VID, dev.PID, dev.Info)
			}
		}
	}
	if counts["MediaTek MT7601U"] != 16 || counts["MediaTek MT7610U"] != 23 {
		t.Fatalf("profile counts: %+v", counts)
	}
	shared, ok := usr.Lookup(0x148f, 0x760a)
	if !ok || shared.Info.ReceiveOnly || shared.Info.ProbeRequestsOnly {
		t.Fatalf("shared 148f:760a profile: %+v", shared.Info)
	}
}
