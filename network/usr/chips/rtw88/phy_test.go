package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Independent digest from wifit3's phy_cond.walk, in cut/RFE/table order.
func TestPHYPrograms(t *testing.T) {
	testPrograms(t, false, 102, "d63c4cc2773947800339d8213cbc56b79bd783ff1474712e503d7aece1f34930")
}

func testPrograms(t *testing.T, external bool, wantCount int, wantDigest string) {
	t.Helper()
	var buf []byte
	hash := sha256.New()
	profiles := 0
	for cut := range 6 {
		for rfe := range 20 {
			b := Board{Cut: byte(cut), RFE: byte(rfe)}
			if b.hasEmbeddedPHY() == external {
				continue
			}
			tables, err := b.radioTables()
			if err != nil {
				t.Fatal(err)
			}
			profiles++
			for _, table := range [][]phyWord{mac8822B[:], bb8822B[:], tables[0], tables[1], tables[2]} {
				buf = buf[:0]
				for row := range b.program(table) {
					buf = binary.LittleEndian.AppendUint32(buf, row.addr)
					buf = binary.LittleEndian.AppendUint32(buf, row.value)
				}
				hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(buf)/8)))
				hash.Write(buf)
			}
		}
	}
	if got := fmt.Sprintf("%x", hash.Sum(nil)); got != wantDigest || profiles != wantCount {
		t.Fatalf("%d board/cut combinations, digest %s", profiles, got)
	}
}

func TestExternalCalibration(t *testing.T) {
	dir := os.Getenv("BETTERCAP_WIFI_FIRMWARE_DIR")
	path := filepath.Join(dir, calibrationName)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("generate the optional calibration asset into BETTERCAP_WIFI_FIRMWARE_DIR")
	} else if err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	testPrograms(t, true, 18, "e4f75e891373b9d92537b1ddd16e942060a1e157e85c2a99b53ac50d6819a6ae")
	for _, rfe := range []byte{12, 18, 19} {
		t.Run(fmt.Sprint(rfe), func(t *testing.T) {
			f := newMonitorFixture(t)
			f.otp[9] = rfe
			f.open()
			defer f.driver.Close()
			f.waitRead()
			if (f.regs[reg_afe_ctrl1+1]&2 != 0) != (rfe == 12) {
				t.Fatal("incorrect board crystal trim")
			}
			if err := f.driver.SetChannel(36, false); err != nil {
				t.Fatal(err)
			}
			if f.regs[reg_cr]&macGates != macRX {
				t.Fatal("monitor receive gate closed after channel change")
			}
		})
	}
}

func TestInvalidExternalCalibration(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, calibrationName), []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, rfe := range []byte{12, 18, 19} {
		f := newMonitorFixture(t)
		f.otp[9] = rfe
		err := f.driver.Prepare(context.Background(), f.usb, nil)
		if err == nil || !strings.Contains(err.Error(), "verified profile") || f.pages != 0 || f.driver.usb != nil {
			t.Fatalf("RFE %d accepted invalid calibration: %v", rfe, err)
		}
	}
}

func TestPHYBringup(t *testing.T) {
	for _, speed := range []byte{0x20, 0x80, 0} {
		d := testRadio(t)
		d.regs[0xff] = speed
		if speed == 0x80 {
			d.regs[0xfe11] = 1
		}
		b, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, true)
		if err != nil {
			t.Fatalf("speed %#x: %v", speed, err)
		}
		rd := func(reg int) uint32 { return binary.LittleEndian.Uint32(d.regs[reg:]) }
		if rd(0x2860)&0xcff != 0xc24 || rd(0x2c60)&0xcff != 0xc24 || rd(0x24)>>25&63 != uint32(b.CrystalCap) || rd(0x28)>>1&63 != uint32(b.CrystalCap) {
			t.Fatal("RF path or crystal programming failed")
		}
		wantBurst := map[byte]byte{0: 0x2e, 0x80: 0x1e, 0x20: 0xe}[speed]
		if d.regs[0x290] != wantBurst || rd(0x11c) != 0x5eff || rd(0x248)&0x3ffff != 2044*128 || d.regs[0x205]&0x7f != 7 || d.regs[0x101]&3 != 0 || d.powerDown != 1 {
			t.Fatalf("bad FIFO or USB setup at speed %#x", speed)
		}
	}
}

func TestPHYFailuresPowerDown(t *testing.T) {
	d := testRadio(t)
	u := d.bus()
	read := u.ControlIn
	u.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x2c60 && len(p) == 4 {
			clear(p)
			return nil
		} // second chain is absent
		return read(req, reg, idx, p)
	}
	if _, err := boot8822B(context.Background(), u, d.fw, d.send, true); err == nil || d.powerDown != 1 {
		t.Fatal("missing RF path B passed", err)
	}
	d = testRadio(t)
	d.otp[9] = 20
	if _, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, true); err == nil || d.pages != 0 || d.powerDown != 0 {
		t.Fatal("unverified board reached firmware download")
	}
}
