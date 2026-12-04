package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Extend the MT76x02 FCE emulator with the MT7612's separate CFG window,
// patch class requests, and revision-specific patch and MCU ready latches.
type emulated7612 struct {
	*emulated7610
	cfg                                        map[uint16]uint32
	class                                      [][]byte
	reset, ivbStarts, semaphoreReads, releases int
}

func emulate7612(t *testing.T, rev uint8) *emulated7612 {
	t.Helper()
	e := &emulated7612{emulated7610: emulate7610(t), cfg: make(map[uint16]uint32)}
	e.regs[MTW_MAC_VER_ID] = 0x76623000
	e.cfg[0x148] = 1<<28 | 3<<12
	read, write := e.bus.ControlIn, e.bus.ControlOut
	e.bus.ControlIn = func(req uint8, val, off uint16, p []byte) error {
		if req == 0x47 {
			putLE32(p, e.cfg[off])
			return nil
		}
		if off == 0x07bc {
			e.semaphoreReads++
		}
		return read(req, val, off, p)
	}
	e.bus.ControlOut = func(req uint8, val, off uint16, p []byte) error {
		switch req {
		case 0x46:
			e.cfg[off] = binary.LittleEndian.Uint32(p)
			return nil
		case 1:
			if off != 0 || len(p) != 0 {
				t.Fatal("unexpected device-mode payload")
			}
			switch val {
			case 1:
				e.reset++
			case 0x12:
				e.ivbStarts++
			default:
				t.Fatalf("unexpected device mode %#x", val)
			}
		case MTW_WRITE_REGION_1:
			if off == 0x07bc && binary.LittleEndian.Uint32(p) == 1 {
				e.releases++
			}
		}
		return write(req, val, off, p)
	}
	e.bus.ClassOut = func(req uint8, val, off uint16, p []byte) error {
		if req != 1 || val != 0x12 || off != 0 {
			t.Fatal("unexpected patch class request")
		}
		e.class = append(e.class, bytes.Clone(p))
		if len(e.class) == 2 {
			if rev >= 0x33 {
				e.regs[0x0708] |= 1
			} else {
				e.regs[0x0730] |= 2
			}
		}
		return nil
	}
	return e
}

func fixture7612(t *testing.T) (patch, code []byte) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	patch = make([]byte, 30+2043)
	code = make([]byte, 32+14588+7)
	for i := range patch {
		patch[i] = byte(i)
	}
	for i := range code {
		code[i] = byte(3 * i)
	}
	putLE32(code, 14588)
	putLE32(code[4:], 7)
	for name, data := range map[string][]byte{patch7612Name: patch, code7612Name: code} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return patch, code
}

func Test7612ColdAndWarmBoot(t *testing.T) {
	for _, tc := range []struct {
		name     string
		chip     uint16
		revision uint8
		dlm      uint32
		combo    bool
	}{{"E1", 0x7662, 0x22, 0x110000, true}, {"E3", 0x7612, 0x33, 0x110800, false}} {
		t.Run(tc.name, func(t *testing.T) {
			p, code := fixture7612(t)
			e := emulate7612(t, tc.revision)
			e.regs[0x07bc] = 1
			board := MT7612Board{ASIC: tc.chip, Revision: tc.revision}
			warm, err := e.bus.start7612(t.Context(), board)
			if warm || err != nil {
				t.Fatalf("cold boot: warm=%t, %v", warm, err)
			}
			if !slices.Equal(e.dest, []uint32{0x90000, 0x90000 + 2040, 0x80000, 0x80000 + 14584, tc.dlm}) ||
				!bytes.Equal(bytes.Join(e.fw[:2], nil), p[30:]) || !bytes.Equal(bytes.Join(e.fw[2:], nil), code[32:]) {
				t.Fatalf("incorrect firmware section uploads to %x", e.dest)
			}
			if e.reset != 2 || e.ivbStarts != 1 || e.cfg[0x9018] != 0xc00020 || e.regs[0x0730] != 3 || e.regs[0x09a8] != 5 ||
				e.regs[0x530]&15 != 15 || e.cfg[0x130]&0x3b3b != 0x3b3b || e.regs[MTW_MAC_SYS_CTRL] != 0 {
				t.Fatal("incorrect power, DMA or MCU state after cold boot")
			}
			if len(e.class) != 2 || !bytes.Equal(e.class[0], []byte{0x6f, 0xfc, 8, 1, 0x20, 4, 0, 0, 0, 9, 0}) ||
				!bytes.Equal(e.class[1], []byte{0x6f, 0xfc, 5, 1, 7, 1, 0, 4}) || (e.semaphoreReads == 1) != tc.combo || (e.releases == 1) != tc.combo {
				t.Fatal("incorrect patch activation or semaphore use")
			}
			t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(t.TempDir(), "missing"))
			warm, err = e.bus.start7612(t.Context(), board)
			if err != nil || !warm || e.reset != 2 || len(e.fw) != 5 {
				t.Fatalf("warm boot: %t %v", warm, err)
			}
		})
	}
}

func Test7612InterruptedPatchReleasesCombo(t *testing.T) {
	fixture7612(t)
	e := emulate7612(t, 0x33)
	e.regs[0x07bc] = 1
	e.bus.command = write7610Func(func(ctx context.Context, p []byte) (int, error) { return len(p) - 1, nil })
	_, err := e.bus.start7612(t.Context(), MT7612Board{ASIC: 0x7662, Revision: 0x33})
	if !errors.Is(err, io.ErrShortWrite) || e.ivbStarts != 0 || e.releases != 1 || len(e.class) != 0 || e.regs[MTW_WLAN_CTRL]&3 != 0 {
		t.Fatalf("partial upload escaped cleanup: %v", err)
	}
}

func Test7612PatchAlreadyApplied(t *testing.T) {
	fixture7612(t)
	e := emulate7612(t, 0x22)
	e.regs[0x07bc], e.regs[0x0730] = 1, 2
	warm, err := e.bus.start7612(t.Context(), MT7612Board{ASIC: 0x7662, Revision: 0x22})
	if err != nil || warm || len(e.class) != 0 || e.releases != 1 || e.dest[0] != 0x80000 || e.ivbStarts != 1 {
		t.Fatalf("main firmware after pre-E3 patch: %t %v", warm, err)
	}
}

func Test7612InvalidImagesBeforePower(t *testing.T) {
	_, code := fixture7612(t)
	path := filepath.Join(os.Getenv("BETTERCAP_WIFI_FIRMWARE"), code7612Name)
	for _, invalid := range [][]byte{code[:len(code)-1], append(bytes.Clone(code), 0), code[:16]} {
		if err := os.WriteFile(path, invalid, 0600); err != nil {
			t.Fatal(err)
		}
		e := emulate7612(t, 0x33)
		e.bus.ControlOut = func(uint8, uint16, uint16, []byte) error {
			t.Fatal("mutated device before validating images")
			return nil
		}
		if _, err := e.bus.start7612(t.Context(), MT7612Board{}); err == nil {
			t.Fatal("accepted invalid firmware")
		}
	}
}
