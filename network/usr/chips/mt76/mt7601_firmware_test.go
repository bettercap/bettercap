package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func Test7601MonitorFirmware(t *testing.T) {
	image := make([]byte, 32+64+0x3803+5)
	putLE32(image, 64+0x3803)
	putLE32(image[4:], 5)
	for i := 32; i < len(image); i++ {
		image[i] = byte(i)
	}
	check7601Boot(t, image)
	if root := os.Getenv("BETTERCAP_TEST_WIFIT3_CHIPS"); root != "" {
		image, err := os.ReadFile(filepath.Join(root, "mt7601u", "assets", firmwareFileName))
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		check7601Boot(t, image)
	}
}

func check7601Boot(t *testing.T, image []byte) {
	t.Helper()
	var regs, fce [1 << 16]byte
	ilmEnd := int(binary.LittleEndian.Uint32(image))
	want := make(map[uint32][]byte)
	for _, s := range []struct {
		addr uint32
		data []byte
	}{{64, image[32+64 : 32+ilmEnd]}, {0x80000, image[32+ilmEnd:]}} {
		for len(s.data) > 0 {
			n := min(0x3800, len(s.data))
			want[s.addr] = s.data[:n]
			s.data = s.data[n:]
			s.addr += uint32(n)
		}
	}
	var reset, vector int
	u := &usr.USB{}
	u.ControlIn = func(req uint8, _ uint16, reg uint16, p []byte) error {
		if req != 7 {
			t.Fatalf("register read %#x", req)
		}
		copy(p, regs[reg:])
		return nil
	}
	u.ControlOut = func(req uint8, v, reg uint16, p []byte) error {
		switch req {
		case 2:
			binary.LittleEndian.PutUint16(regs[reg:], v)
		case 0x42:
			binary.LittleEndian.PutUint16(fce[reg:], v)
		case 1:
			switch v {
			case 1:
				reset++
			case 0x12:
				if len(want) != 0 || !bytes.Equal(p, image[32:96]) {
					t.Fatal("early or incorrect reset vector")
				}
				regs[MTW_MCU_COM_REG0] = 1
				vector++
			default:
				t.Fatal(v)
			}
		default:
			t.Fatal(req)
		}
		return nil
	}
	chunks := len(want)
	pipe := write7610Func(func(_ context.Context, p []byte) (int, error) {
		addr := binary.LittleEndian.Uint32(fce[MTW_MCU_DMA_ADDR:])
		chunk, ok := want[addr]
		aligned := (len(chunk) + 3) &^ 3
		if !ok || len(p) != 8+aligned || binary.LittleEndian.Uint32(p) != 0x10000000|uint32(len(chunk)) ||
			binary.LittleEndian.Uint32(fce[MTW_MCU_DMA_LEN:]) != uint32(aligned)<<16 ||
			!bytes.Equal(p[4:4+len(chunk)], chunk) || !bytes.Equal(p[4+len(chunk):], make([]byte, 4+aligned-len(chunk))) {
			t.Fatalf("bad firmware DMA at %#x", addr)
		}
		delete(want, addr)
		regs[MTW_MCU_COM_REG1+3] = 0x80
		return len(p), nil
	})
	b := &usbBus{usb: u}
	path := filepath.Join(t.TempDir(), firmwareFileName)
	if err := os.WriteFile(path, image, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", path)
	if err := b.startFirmware(t.Context(), pipe); err != nil {
		t.Fatal(err)
	}
	if len(want) != 0 || int(binary.LittleEndian.Uint32(regs[MTW_MCU_FW_IDX:])) != chunks || reset != 1 || vector != 1 {
		t.Fatal("incomplete boot")
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(t.TempDir(), "absent"))
	if err := b.startFirmware(t.Context(), pipe); err != nil || reset != 1 || vector != 1 {
		t.Fatal("warm reload", err)
	}
	if err := b.boot7601(t.Context(), image[:len(image)-1], pipe); err == nil || reset != 1 {
		t.Fatal("accepted truncated image")
	}
}

func Test7601ReceiveGain(t *testing.T) {
	d := &Driver{lna: [4]uint8{3}, rssi2ghz: [3]int8{-2}}
	for _, tc := range []struct {
		ant, gain byte
		rate      uint16
		want      int8
	}{
		{0, 0xc0 | 41, 0, -67}, {0x80, 0x40 | 41, 0x80, -32}, {0, 0x80 | 41, 0x80, -50},
	} {
		rec := make([]byte, rxwiSize+24)
		binary.LittleEndian.PutUint16(rec[6:], 24)
		binary.LittleEndian.PutUint16(rec[10:], tc.rate)
		rec[17], rec[18] = tc.ant, tc.gain
		f, ok := parseRecord(rec, nil)
		if !ok || d.signal7601(f) != tc.want {
			t.Fatalf("gain %#x: %d, want %d", tc.gain, d.signal7601(f), tc.want)
		}
	}
}

func TestShared760aSilicon(t *testing.T) {
	for _, chip := range []uint16{0x7601, 0x7610, 0x7630, 0x7650, 0x9999} {
		u := &usr.USB{ControlIn: func(req uint8, _ uint16, reg uint16, p []byte) error {
			if req != 7 || reg != 0 {
				t.Fatalf("unexpected read %#x %#x", req, reg)
			}
			putLE32(p, uint32(chip)<<16|1)
			return nil
		}}
		d, err := identify760a(t.Context(), u)
		if chip == 0x9999 {
			if err == nil {
				t.Fatal("accepted unrelated chip")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		switch v := d.(type) {
		case *Driver:
			if chip != 0x7601 {
				t.Fatal(chip)
			}
		case *mt7610:
			if chip == 0x7601 || v.combo7630 != (chip == 0x7630) {
				t.Fatal(chip)
			}
		default:
			t.Fatalf("unexpected driver %T", d)
		}
	}
}

func Test7630ComboMonitor(t *testing.T) {
	p, ok := usr.Lookup(0x0e8d, 0x7630)
	if !ok || p.Info.ReceiveOnly || !slices.Equal(p.Info.Bands, []int{2}) {
		t.Fatal(p)
	}
	if shared, ok := usr.Lookup(0x148f, 0x760a); !ok || shared.Info.ReceiveOnly {
		t.Fatal("shared 148f:760a profile is receive-only")
	}
	d := p.New().(*mt7610)
	e := emulate7610(t)
	d.usb7610, d.rom = e.bus, e.rom
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.SetChannel(11, true); err != nil {
		t.Fatal(err)
	}
	if err := d.SetChannel(36, true); err == nil {
		t.Fatal("accepted 5 GHz")
	}
	if e.regs[mcuRF+0x50002] != 0x1d || slices.Contains(e.commands, 31) {
		t.Fatal("MT7630 RF and calibration settings", e.regs[mcuRF+0x50002], e.commands)
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil || len(e.probe) == 0 || !bytes.Equal(e.probe[24:24+len(mgmt)], mgmt) {
		t.Fatalf("MT7630 transmit: %v, %x", err, e.probe)
	}
}
