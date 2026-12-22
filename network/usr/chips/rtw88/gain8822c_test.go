package rtw88

import (
	"context"
	"encoding/binary"
	"testing"
)

func Test8822CUAdaptiveGain(t *testing.T) {
	d := testRadio(t)
	write := func(addr uint16, value uint32) { binary.LittleEndian.PutUint32(d.regs[addr:], value) }
	write(0x1d70, 0x20)
	write(0x1a2c, 1<<17)
	write(0x1ac8, 0x3a18)
	write(0x1ad0, 0x1d<<5|0x1b)
	r := registers{ctx: context.Background(), usb: d.bus()}
	var g gain8822C
	g.initialize(&r)
	if d.regs[0x1ac9] != 0x43 || (binary.LittleEndian.Uint32(d.regs[0x1ad0:])>>5)&31 != 0x1e {
		t.Fatal("dual-chain fused CCK level")
	}
	g.sample(&r)
	if g.igi != 0x1e || g.level != 0 || d.regs[0x1ac9] != 0x3a {
		t.Fatal("low noise", g)
	}
	write(0x1a5c, 6000)
	g.sample(&r)
	if g.igi != 0x20 || g.level != 1 || d.regs[0x1d71] != 0x20 || d.regs[0x1ac9] != 0x43 {
		t.Fatal("2.4 GHz noise", g)
	}
	write(0x1a14, 0x300)
	g.sample(&r)
	if g.igi != 0x1e {
		t.Fatal("counted CCK errors on 5 GHz")
	}
	write(0x2d10, 5001<<16)
	g.sample(&r)
	if g.igi != 0x20 {
		t.Fatal("ignored VHT errors")
	}
}
