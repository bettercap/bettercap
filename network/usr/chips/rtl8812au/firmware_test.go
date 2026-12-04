package rtl8812au

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type fake8812 struct {
	usb                   usr.USB
	reg                   [65536]byte
	fuse                  [512]byte
	ram                   [32768]byte
	pages                 [256]byte
	expected              []byte
	offset, attempts      int
	blockSize             int
	fwBase                uint16
	interruptAt           int
	resetMask             byte
	checksum, initialized bool
	cancel                context.CancelFunc
}

func new8812() *fake8812 {
	f := &fake8812{expected: nicImage[32:], interruptAt: -1, resetMask: 8, blockSize: 196, fwBase: 0x1000}
	for i := range f.fuse {
		f.fuse[i] = 0xff
	}
	// Reserved extended section, a disabled record, and four programmed sections.
	// The last word is an OTP correction to the tail of the MAC.
	copy(f.fuse[:], []byte{
		0x6f, 0x8e, 0xde, 0xad, 0x2f, 0x2f,
		0xef, 0x20, 0, 0x28, 0, 0, 0x33, 0x88, 0, 0x88,
		0x2f, 0x3d, 3, 0, 0x4f, 0x37, 0, 2,
		0x6f, 0x38, 0xaa, 0xbb, 0xcc, 0xdd, 0, 0,
		0x6f, 0x3b, 0xee, 0,
	})
	binary.LittleEndian.PutUint32(f.reg[0xf0:], 0x04411137)
	f.reg[0x0a] = 0x20
	f.reg[0x06] = 2
	f.usb.ControlIn = f.read
	f.usb.ControlOut = f.write
	return f
}

func (f *fake8812) read(req byte, reg, idx uint16, p []byte) error {
	if req != 5 || idx != 0 {
		return fmt.Errorf("bad read request %d page %d", req, idx)
	}
	copy(p, f.reg[int(reg):])
	return nil
}

func (f *fake8812) write(req byte, reg, idx uint16, p []byte) error {
	if req != 5 || idx != 0 {
		return fmt.Errorf("bad write request %d page %d", req, idx)
	}
	if reg >= f.fwBase && reg < f.fwBase+4096 {
		if f.reg[0x80]&1 == 0 {
			return errors.New("firmware bank closed")
		}
		off := int(f.reg[0x82]&7)*4096 + int(reg-f.fwBase)
		validWidth := len(p) == 1 || len(p) == 8 || len(p) == f.blockSize
		if f.blockSize == 128 || f.blockSize == 254 {
			validWidth = len(p) == min(f.blockSize, 4096-off%4096, len(f.expected)-off)
		}
		if off != f.offset || int(reg-f.fwBase)+len(p) > 4096 || !validWidth {
			return fmt.Errorf("bad chunk at %d/%d size %d", off, f.offset, len(p))
		}
		if off == f.interruptAt {
			f.interruptAt = -1
			return io.ErrShortWrite
		}
		copy(f.ram[off:], p)
		f.offset += len(p)
		if f.cancel != nil {
			f.cancel()
		}
		if f.offset == len(f.expected) && bytes.Equal(f.expected, f.ram[:f.offset]) && f.checksum {
			f.reg[0x80] |= 4
		}
		return nil
	}
	old := f.reg[reg]
	copy(f.reg[int(reg):], p)
	switch reg {
	case 0x33:
		if p[0]&0x80 != 0 || f.reg[0xcf] != 0x69 || f.reg[3]&0x10 == 0 || f.reg[8]&0x22 != 0x22 {
			return errors.New("invalid eFuse read cycle")
		}
		addr := int(f.reg[0x31]) | int(f.reg[0x32]&3)<<8
		if addr >= 512 {
			return errors.New("read beyond physical eFuse")
		}
		f.reg[0x30] = f.fuse[addr]
		f.reg[0x33] |= 0x80
	case 0x05:
		f.reg[5] &^= 1 // automatic power-on request completed
	case 0x100:
		if p[0]&0xc0 != 0 {
			return errors.New("unexpected active data path during firmware boot")
		}
	case 0x1e0:
		v := binary.LittleEndian.Uint32(p)
		if v>>30 != 1 {
			return errors.New("bad LLT opcode")
		}
		f.pages[byte(v>>8)] = byte(v)
		f.reg[0x1e3] = 0
	case 0x80:
		// CHKSUM is W1C. Read-only status is produced by the silicon.
		if len(p) == 1 && p[0]&1 != 0 && p[0]&4 != 0 {
			f.attempts++
			f.offset = 0
			f.reg[0x80] &^= 4
		}
	case 0x03:
		if old&4 == 0 && p[0]&4 != 0 && f.reg[0x80]&2 != 0 && f.reg[0x1d]&f.resetMask != 0 && f.initialized {
			f.reg[0x80] |= 0xc0
		}
	}
	return nil
}

func TestBootAndReload(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	f := new8812()
	f.checksum, f.initialized = true, true
	f.interruptAt = 4096 + 196
	for run := range 2 {
		board, major, minor, err := Boot(context.Background(), &f.usb)
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		if board.MAC.String() != "02:aa:bb:cc:dd:ee" || board.Cut != 2 || board.RFE != 3 || board.CrystalCap != 0x28 ||
			!board.Amplifier2G.ExternalPA || !board.Amplifier5G.ExternalLNA || major != 52 || minor != 14 {
			t.Fatalf("run %d board=%+v firmware=%d.%d", run, board, major, minor)
		}
		if !bytes.Equal(f.expected, f.ram[:f.offset]) || f.reg[0x80]&0xc3 != 0xc2 || f.reg[0xcf] != 0 || f.reg[0x1cc] != 15 {
			t.Fatalf("run %d incomplete boot: %d bytes MCUFWDL=%x", run, f.offset, f.reg[0x80])
		}
		for i, v := range f.pages {
			want := byte(i + 1)
			switch i {
			case 0xf6:
				want = 0xff
			case 255:
				want = 0xf7
			}
			if v != want {
				t.Errorf("page %d points to %d, want %d", i, v, want)
			}
		}
		if run == 0 && f.attempts != 2 {
			t.Fatalf("short transfer resulted in %d downloads", f.attempts)
		}
	}
}

func TestFailedBootCanRetry(t *testing.T) {
	for _, failure := range []string{"checksum", "ready", "cancel", "invalid MAC", "truncated eFuse"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			f := new8812()
			f.checksum = failure != "checksum"
			f.initialized = failure != "ready"
			switch failure {
			case "cancel":
				f.cancel = cancel
			case "invalid MAC":
				f.fuse[0] = 0xff
			case "truncated eFuse":
				for i := range f.fuse {
					f.fuse[i] = 0x1f
				} // empty, single-byte section
				f.fuse[511] = 0x12
			}
			_, _, _, err := Boot(ctx, &f.usb)
			if err == nil || f.reg[0xcf] != 0 || f.reg[0x80] != 0 || f.reg[0x100] != 0 {
				t.Fatalf("failure=%s err=%v MCUFWDL=%x CR=%x gate=%x", failure, err, f.reg[0x80], f.reg[0x100], f.reg[0xcf])
			}
			if failure == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation: %v", err)
			}
			f.fuse = new8812().fuse
			f.cancel = nil
			f.checksum, f.initialized = true, true
			if _, _, _, err = Boot(context.Background(), &f.usb); err != nil {
				t.Fatalf("retry: %v", err)
			}
		})
	}
}

func TestImage(t *testing.T) {
	if hash := fmt.Sprintf("%x", sha256.Sum256(nicImage)); hash != "abdcca4e8bf76ebfba23d433de310ffefebd0ff9d01990639d4cd9602b32b71a" {
		t.Fatalf("embedded image sha256 %s", hash)
	}
	for _, data := range [][]byte{nil, make([]byte, 33), nicImage[:100], make([]byte, 33+32768)} {
		if _, err := rtl8812.parseFirmware(data); err == nil {
			t.Errorf("accepted invalid %d byte image", len(data))
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/"+firmwareName, []byte("bad image"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", dir)
	f := new8812()
	calls := 0
	f.usb.ControlIn = func(byte, uint16, uint16, []byte) error { calls++; return nil }
	f.usb.ControlOut = f.usb.ControlIn
	if _, _, _, err := Boot(context.Background(), &f.usb); err == nil || calls != 0 {
		t.Fatalf("invalid image touched USB %d times: %v", calls, err)
	}
}

func TestRFE(t *testing.T) {
	for _, tc := range []struct{ option, pa, lna2, lna5, want byte }{
		{0x80, 0x33, 0x88, 0x88, 3}, {0x80, 0x03, 0, 0x88, 0}, {0x80, 0, 0, 0x88, 2},
		{0x80, 0, 0, 0, 4}, {4, 0x30, 0, 0, 0}, {4, 0, 0, 0, 4}, {0xff, 0xff, 0xff, 0xff, 0},
	} {
		b := Board{Amplifier2G: amplifiers(tc.pa, tc.lna2, 0x30), Amplifier5G: amplifiers(tc.pa, tc.lna5, 3)}
		if got := b.frontEnd(tc.option, true); got != tc.want || b.frontEnd(tc.option, false) != 0 {
			t.Errorf("%+v returned %d", tc, got)
		}
	}
}

func TestProfiles(t *testing.T) {
	if len(usbIDs) != 34 || !Matches(0x0bda, 0x8812) || !Matches(0x2357, 0x010d) || Matches(0x0bda, 0x8821) {
		t.Fatal("unexpected RTL8812AU profile set")
	}
}
