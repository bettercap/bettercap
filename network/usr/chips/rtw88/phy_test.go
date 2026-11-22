package rtw88

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

// Independent digest from wifit3's phy_cond.walk, in cut/RFE/table order.
func TestPHYPrograms(t *testing.T) {
	hash := sha256.New()
	var buf []byte
	tables := [][]phyWord{mac8822B[:], bb8822B[:], agc8822B[:], rfA8822B[:], rfB8822B[:]}
	profiles := 0
	for cut := range 6 {
		for rfe := range 256 {
			b := Board{Cut: byte(cut), RFE: byte(rfe)}
			if !b.hasPHYProgram() {
				continue
			}
			profiles++
			for _, table := range tables {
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
	if got := fmt.Sprintf("%x", hash.Sum(nil)); got != "d63c4cc2773947800339d8213cbc56b79bd783ff1474712e503d7aece1f34930" || profiles != 102 {
		t.Fatalf("%d board/cut combinations, digest %s", profiles, got)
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
	d.otp[8] = 18
	if _, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, true); err == nil || d.pages != 0 || d.powerDown != 0 {
		t.Fatal("unverified board reached firmware download")
	}
}
