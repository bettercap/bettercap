package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type usb5370 struct {
	regs    map[uint16]uint32
	rf, bbp [256]byte
	rom     [512]byte
	fw      [4096]byte
	usb     usr.USB
}

func emulate5370(t *testing.T) *usb5370 {
	t.Helper()
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join("firmware", firmwareFile))
	e := &usb5370{regs: map[uint16]uint32{rt2860ASICVerID: 0x53900502}}
	e.bbp[0] = 0x12
	put := func(addr, v uint16) { binary.LittleEndian.PutUint16(e.rom[2*addr:], v) }
	put(0, 0x5370)
	put(RT2860_EEPROM_ANTENNA, 0x11)
	put(RT2860_EEPROM_FREQ_LEDS, 43)
	put(RT2860_EEPROM_LNA, 2)
	put(RT2860_EEPROM_RSSI1_2GHZ, 1)
	copy(e.rom[4:], []byte{2, 3, 4, 5, 6, 7})
	e.usb.ControlIn = func(req uint8, val, off uint16, p []byte) error {
		switch req {
		case usbReqEEPROMRead:
			copy(p, e.rom[off:off+2])
		case usbReqReadRegion1:
			binary.LittleEndian.PutUint32(p, e.regs[off])
		default:
			t.Fatalf("unexpected read %#x", req)
		}
		return nil
	}
	e.usb.ControlOut = func(req uint8, val, off uint16, p []byte) error {
		if req == usbReqReset {
			if val == 8 {
				e.regs[RT2860_SYS_CTRL] |= RT2860_MCU_READY
			}
			return nil
		}
		if req != usbReqWrite2 {
			t.Fatalf("unexpected write %#x", req)
		}
		if off >= RT2870_FW_BASE && int(off) < RT2870_FW_BASE+len(e.fw) {
			binary.LittleEndian.PutUint16(e.fw[off-RT2870_FW_BASE:], val)
			return nil
		}
		base := off &^ 3
		if off == base {
			e.regs[base] = e.regs[base]&0xffff0000 | uint32(val)
			return nil
		}
		v := e.regs[base]&0xffff | uint32(val)<<16
		reg := byte(v >> 8)
		switch base {
		case RT3070_EFUSE_CTRL:
			if v&RT3070_EFSROM_KICK != 0 {
				// Hardware addresses 16-byte blocks by an aligned u16 word index.
				word := int(v >> 17 & 0x1ff)
				if word%8 != 0 || word*2+16 > len(e.rom) {
					t.Fatalf("bad eFUSE word index %#x", word)
				}
				for i := range 4 {
					e.regs[RT3070_EFUSE_DATA3-uint16(4*i)] = binary.LittleEndian.Uint32(e.rom[word*2+4*i:])
				}
				v &^= RT3070_EFSROM_KICK
			}
		case RT2860_BBP_CSR_CFG:
			if v&RT2860_BBP_CSR_READ != 0 {
				v = v&^0xff | uint32(e.bbp[reg])
			} else {
				e.bbp[reg] = byte(v)
			}
			v &^= RT2860_BBP_CSR_KICK
		case RT3070_RF_CSR_CFG:
			if v&RT3070_RF_WRITE != 0 {
				e.rf[reg] = byte(v)
			} else {
				v = v&^0xff | uint32(e.rf[reg])
			}
			v &^= RT3070_RF_KICK
		case RT2860_HOST_CMD:
			if v == 0x74 {
				e.rf[17] = byte(e.regs[RT2860_H2M_MAILBOX])
			}
			e.regs[RT2860_H2M_MAILBOX] = 0
		}
		e.regs[base] = v
		return nil
	}
	return e
}

func Test5370BootAndTune(t *testing.T) {
	profile, ok := usr.Lookup(vendorRalink, 0x5370)
	if !ok || profile.Info.ReceiveOnly || profile.Info.ProbeRequestsOnly {
		t.Fatal("missing transmit-capable RT5370 profile")
	}
	d := profile.New().(*Driver)
	e := emulate5370(t)
	if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
		t.Fatal(err)
	}
	if d.MAC().String() != "02:03:04:05:06:07" || len(d.Channels()) != 14 || d.rfRev != 0x5370 || d.freq != 43 {
		t.Fatalf("board %s, RF %x, trim %d, channels %v", d.MAC(), d.rfRev, d.freq, d.Channels())
	}
	removed := errors.New("unplugged while opening bulk endpoint")
	e.usb.In = func(n int) (*gousb.InEndpoint, error) {
		if n != 1 || e.regs[RT2860_MAC_SYS_CTRL] != RT2860_MAC_RX_EN|RT2860_MAC_TX_EN || e.regs[RT2860_AUTO_RSP_CFG] != 0 || e.regs[RT2860_USB_DMA_CFG]&RT2860_USB_TX_EN == 0 || e.regs[RT2860_WPDMA_GLO_CFG]&RT2860_TX_DMA_EN == 0 {
			t.Fatal("incorrect monitor transmit configuration")
		}
		if sum := fmt.Sprintf("%x", sha256.Sum256(e.fw[:])); sum != "b94fcb60065735d18709096cbe0e5345833fc15832e950669e2c9a2d838ae1b9" {
			t.Fatalf("uploaded firmware %s", sum)
		}
		if e.bbp[66] != 0x20 || e.bbp[152]&0x80 == 0 || e.rf[17] != 43 || e.rf[6] != 0xe0 || e.rf[55] != 0x43 || e.rf[59] != 0x0f {
			t.Fatal("factory gain, antenna or revision-specific RF setup missing")
		}
		return nil, removed
	}
	if err := d.Open(t.Context()); !errors.Is(err, removed) || d.channel.Load() != 0 || e.regs[RT2860_MAC_SYS_CTRL] != 0 || e.regs[RT2860_USB_DMA_CFG] != 0 {
		t.Fatalf("partial open: %v", err)
	}
	d.open.Store(true)
	for _, tc := range []struct {
		ch       int
		r55, r59 byte
	}{{11, 0x43, 0xf}, {12, 0x23, 0xd}, {14, 0x23, 0xb}} {
		if err := d.SetChannel(tc.ch, false); err != nil || e.rf[55] != tc.r55 || e.rf[59] != tc.r59 || int(d.channel.Load()) != tc.ch {
			t.Fatalf("channel %d: %v", tc.ch, err)
		}
	}
	if err := d.SetChannel(36, true); err == nil || d.channel.Load() != 14 {
		t.Fatal("accepted unsupported channel")
	}
	w := &recordWriter{}
	d.out = w
	mpdu := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 3, 4, 5, 6, 7, 2, 3, 4, 5, 6, 7, 0, 0}
	if err := d.InjectFrame(mpdu); err != nil {
		t.Fatalf("transmit: %v", err)
	}
	if len(w.writes) != 1 || len(w.writes[0]) != (4+txwiSize+len(mpdu)+3)&^3 || binary.LittleEndian.Uint16(w.writes[0][4+6:4+8]) != uint16(len(mpdu)) || !bytes.Equal(w.writes[0][4+txwiSize:4+txwiSize+len(mpdu)], mpdu) {
		t.Fatalf("bad TX descriptor: %x", w.writes)
	}
	before := len(w.writes)
	if err := d.InjectFrame(nil); err == nil || len(w.writes) != before {
		t.Fatalf("empty frame: %v", err)
	}
	if err := d.Close(); err != nil || e.regs[RT2860_MAC_SYS_CTRL] != 0 {
		t.Fatalf("close: %v", err)
	}
}

func Test5370IdentityAndReceive(t *testing.T) {
	e := emulate5370(t)
	d := &Driver{monitorMAC: 0x5390}
	e.regs[rt2860ASICVerID] = 0x53920223
	if err := d.Prepare(t.Context(), &e.usb, nil); err == nil {
		t.Fatal("accepted different silicon")
	}
	e.regs[rt2860ASICVerID] = 0x53900502
	binary.LittleEndian.PutUint16(e.rom[:], 0x5372)
	if err := d.Prepare(t.Context(), &e.usb, nil); err == nil {
		t.Fatal("accepted wrong RF ID")
	}

	d.ctx = context.Background()
	d.frames = make(chan usr.Frame, 1)
	d.nrxchains = 1
	d.lna[0], d.rssi2ghz[0] = 2, 1
	buf := make([]byte, 4+16+24+4)
	binary.LittleEndian.PutUint32(buf, 40)
	binary.LittleEndian.PutUint16(buf[6:], 24)
	buf[4+8] = 30
	buf[4+16] = 0x80
	d.handleRX(buf, 13)
	f := <-d.frames
	clear(buf)
	if f.Freq != 2472 || f.RSSI != -45 || len(f.MPDU) != 24 || !bytes.Equal(f.MPDU[:2], []byte{0x80, 0}) {
		t.Fatalf("receive record %+v", f)
	}
}

type recordWriter struct{ writes [][]byte }

func (w *recordWriter) Write(p []byte) (int, error) {
	w.writes = append(w.writes, bytes.Clone(p))
	return len(p), nil
}

func Test5370TXErrorPaths(t *testing.T) {
	e := emulate5370(t)
	d := &Driver{usb: &e.usb, monitorMAC: 0x5390}
	if err := d.InjectFrame([]byte{0x80}); err == nil {
		t.Fatal("transmit before open")
	}
	d.open.Store(true)
	d.out = &recordWriter{}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty frame")
	}
	if err := d.InjectFrame(make([]byte, 4097)); err == nil {
		t.Fatal("accepted oversized frame")
	}
	if _, err := d.TXCount(); err != nil {
		t.Fatal(err)
	}
}

func TestDLinkProfilesTransmit(t *testing.T) {
	for _, pid := range []uint16{0x3c16, 0x3c0a} {
		profile, ok := usr.Lookup(0x07d1, pid)
		if !ok || profile.Info.ReceiveOnly || profile.Info.ProbeRequestsOnly {
			t.Fatalf("missing transmit D-Link profile %#04x: %+v", pid, profile)
		}
		d := profile.New().(*Driver)
		if d.monitorMAC != 0 {
			t.Fatalf("D-Link %#04x should use the RT30xx path, got monitor MAC %#04x", pid, d.monitorMAC)
		}
	}
}
