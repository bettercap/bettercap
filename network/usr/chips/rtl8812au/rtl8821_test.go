package rtl8812au

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Test8821Programs(t *testing.T) {
	// SHA-256 of the selected MAC, BB, AGC, and path-A RF writes emitted by
	// the pinned wifit3 reference, encoded as little-endian u32 pairs.
	for _, tc := range []struct {
		amp, bluetooth bool
		want           string
	}{
		{false, false, "c41b54dded4bfae86e77fda379b4123dba1c1053694f5c6c991586c019bb7e9e"},
		{true, false, "03d7eb3bf1344630b05c7d995443ac1acea7fad838b48277fc49d550abe1e610"},
		{true, true, "2321e27b8f43e007258412410aed5b9cb1b57982e152188de90a4718bc6e0540"},
	} {
		a := Amplifiers{ExternalLNA: tc.amp, ExternalPA: tc.amp}
		b := Board{chip: rtl8821, Amplifier2G: a, Amplifier5G: a, btCoexist: tc.bluetooth}
		h := sha256.New()
		cfg := chips[rtl8821]
		for _, table := range [][]tableRow{cfg.mac, cfg.bb, cfg.agc, cfg.radios[0]} {
			b.selector().apply(table, func(addr uint16, v uint32) {
				p := binary.LittleEndian.AppendUint32(nil, uint32(addr))
				h.Write(binary.LittleEndian.AppendUint32(p, v))
			})
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != tc.want {
			t.Fatalf("amp=%t BT=%t: %s", tc.amp, tc.bluetooth, got)
		}
	}
}

func Test8821Firmware(t *testing.T) {
	if sum := fmt.Sprintf("%x", sha256.Sum256(nicImage8821)); sum != "9fe1dc338df75253c434821033f66c32024da019e1fb64529e5b9bd1533e96db" {
		t.Fatalf("firmware SHA-256: %s", sum)
	}
	fw, err := rtl8821.parseFirmware(nicImage8821)
	if err != nil || fw.version != 42 || fw.subversion != 4 || len(fw.body) != 30848 {
		t.Fatalf("firmware %d.%d, %d bytes, %v", fw.version, fw.subversion, len(fw.body), err)
	}
	if _, err := rtl8821.parseFirmware(nicImage); err == nil {
		t.Fatal("accepted a firmware image for the sibling chip")
	}
	if _, err := rtl8812.parseFirmware(nicImage8821); err == nil {
		t.Fatal("accepted 8821 firmware in the 8812 diagnostic")
	}
}

func Test8821Receive(t *testing.T) {
	for _, id := range usbIDs8821 {
		profile, ok := usr.Lookup(id.vid, id.pid)
		if !ok || Matches(id.vid, id.pid) || profile.Info.Name != "Realtek RTL8821AU" || profile.InterfaceClass != gousb.ClassVendorSpec ||
			profile.Info.ReceiveOnly || profile.Info.FirmwareName != "rtl8821au_fw.bin" {
			t.Fatalf("profile %04x:%04x: %+v", id.vid, id.pid, profile)
		}
	}
	if len(usbIDs8821) != 26 {
		t.Fatal("incomplete USB profile list")
	}
	profile, _ := usr.Lookup(0x0bda, 0x0811)
	d := profile.New().(*driver)
	f := monitorFixture()
	f.resetMask = 1
	f.expected = nicImage8821[32:]
	// Sections 0, 0x17, 0x20 and 0x21 encode the EEPROM ID, trim,
	// amplifiers and the MAC at 0x107. No MAC is burned at the 8812 offset.
	copy(f.fuse[:], []byte{0x0e, 0x29, 0x81, 0xef, 0x20, 0, 0x27, 0, 0, 0x11, 8, 0, 8,
		0x0f, 0x47, 0, 2, 0x2f, 0x48, 1, 2, 3, 4, 5, 0, 0xff})
	binary.LittleEndian.PutUint32(f.reg[0xf0:], 0x01000000)
	f.reg[0x6a] = 4 // Bluetooth present
	d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
	d.openTX = nil
	ctx := context.Background()
	for run := range 2 {
		if err := d.Prepare(ctx, &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = d.Close() })
		if d.MAC().String() != "02:01:02:03:04:05" || !d.board.btCoexist || !d.board.Amplifier2G.ExternalLNA ||
			!d.board.Amplifier5G.ExternalPA || d.board.Cut != 0 {
			t.Fatalf("wrong board %+v", d.board)
		}
		if run == 0 {
			f.fail = 0xc90
			if err := d.Open(ctx); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100] != 0 || f.reg[0x80] != 0 {
				t.Fatalf("RF setup failure: %v", err)
			}
		}
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		waitFor(t, f.reads)
		if !bytes.Equal(f.ram[:f.offset], f.expected) || f.reg[0x1d]&9 != 1 || f.reg[0x7c]&0x40 == 0 || f.pages[0xf7] != 0xff || f.pages[255] != 0xf8 ||
			f.reg[0x114] != 0xf8 || binary.LittleEndian.Uint32(f.reg[0x2c:])>>12&0xfff != 0x9e7 {
			t.Fatal("wrong firmware, packet memory, LDO or crystal setup")
		}
		if f.rf[0][0x31] != 0x2f || f.rf[0][0x32] != 0xfb0bb || f.rf[1][0x32] != 0 {
			t.Fatal("wrong RF gain page")
		}
		frame := rxRecord(1, 0, false, 0)
		frame[29] = 5<<5 | 9
		f.packets <- frame
		decoded := waitFor(t, d.Frames())
		if decoded.RSSI != -56 || decoded.Freq != 2412 || len(decoded.MPDU) != 10 {
			t.Fatalf("channel 1 %+v", decoded)
		}
		waitFor(t, f.reads)
		if len(d.Channels()) != 39 {
			t.Fatal("channel list")
		}
		for _, ch := range d.Channels() {
			if err := d.SetChannel(ch, true); err != nil {
				t.Fatal(err)
			}
			band, pins, polarity := uint32(1), uint32(0x7272), uint32(1<<20)
			if ch > 14 {
				band, pins, polarity = 2, 0x5747, 0
			}
			dpdt := binary.LittleEndian.Uint32(f.reg[0xcb4:])
			if dpdt&0x305000ff != band<<28|polarity|0x77 || binary.LittleEndian.Uint32(f.reg[0xcb0:])&0xf7f7 != pins ||
				f.rf[0][0x18]&0xcff != uint32(ch)|0xc00 || f.rf[1][0x18]&0xcff != 0xc00 {
				t.Fatalf("channel %d DPDT=%x RF18=%x/%x", ch, dpdt, f.rf[0][0x18], f.rf[1][0x18])
			}
		}
		f.packets <- frame // outstanding read from channel 1
		waitFor(t, f.reads)
		f.packets <- rxRecord(2, 0, false, 4)
		decoded = waitFor(t, d.Frames())
		if decoded.Freq != 5825 || decoded.Rate != 12 || decoded.RSSI != -50 {
			t.Fatalf("channel 165 %+v", decoded)
		}
		waitFor(t, f.reads)
		if run == 0 {
			f.packets <- nil
			select {
			case <-d.Disconnected():
			case <-time.After(time.Second):
				t.Fatal("missing disconnect")
			}
		}
		if err := d.Close(); err != nil || f.reg[0x1f] != 0 || f.reg[0x100] != 0 {
			t.Fatalf("close: %v", err)
		}
	}
}
