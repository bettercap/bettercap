package rtl8812au

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func mirrorRF8814(f *fake8812, reg uint16, p []byte) {
	if len(p) != 4 {
		return
	}
	for path, port := range [...]uint16{0xc90, 0xe90, 0x1890, 0x1a90} {
		if reg == port {
			bases := [...]uint16{0x2800, 0x2c00, 0x3800, 0x3c00}
			v := binary.LittleEndian.Uint32(p)
			binary.LittleEndian.PutUint32(f.reg[bases[path]+4*uint16(v>>20):], v&0xfffff)
		}
	}
}

func Test8814MonitorChannelProfile(t *testing.T) {
	h := sha256.New()
	for _, rfe := range []byte{0, 1, 2, 6, 7, 11, 127} {
		f := new8812()
		f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
			copy(f.reg[reg:], p)
			mirrorRF8814(f, reg, p)
			return nil
		}
		for _, reg := range []uint16{0x2860, 0x2c60, 0x3860, 0x3c60} {
			binary.LittleEndian.PutUint32(f.reg[reg:], 0x13124)
		}
		r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8814}
		b := Board{chip: rtl8814, RFE: rfe}
		prev := 0
		for _, ch := range append(slices.Clone(channels), 1) {
			b.tune(&r, ch, prev == 0 || (prev > 14) != (ch > 14))
			if r.err != nil {
				t.Fatal(r.err)
			}
			for _, reg := range []uint16{0x1002, 0x454, 0xa80, 0x808, 0xa04, 0x958, 0xcb0, 0xeb0, 0x18b4, 0x1ab4, 0x1abc, 0x860, 0x668, 0x483, 0x8ac, 0x82c, 0x87c, 0x874, 0x880, 0x884, 0x898, 0x89c, 0x2860, 0x2c60, 0x3860, 0x3c60} {
				h.Write(f.reg[reg : reg+4])
			}
			prev = ch
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "f11b6c040ab9c6e96384f4feefcd9a981299ec58ba7470ce38455ba273a081cd" {
		t.Fatalf("channel register digest %s", got)
	}
}

func Test8814USBSpeedAndGain(t *testing.T) {
	for _, tc := range []struct {
		link      byte
		packet    int
		burst     byte
		threshold uint16
	}{
		{0x80, 64, 0x2e, 0x2005}, {0x80, 512, 0x1e, 0x2005}, {0, 1024, 0xe, 0xa05},
	} {
		f := new8812()
		f.reg[0xff], f.reg[0xf008] = tc.link, 0xff
		f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{2: {MaxPacketSize: tc.packet}}}}
		f.usb.ControlOut = func(_ byte, reg, _ uint16, p []byte) error { copy(f.reg[reg:], p); return nil }
		r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8814}
		r.rxDMA8814()
		if r.err != nil || f.reg[0x290] != tc.burst || r.read16(0x280) != tc.threshold || (f.reg[0xf008]&0x18 == 0) != (tc.link == 0) {
			t.Fatalf("USB burst mismatch for %+v", tc)
		}
		r.write32(0x808, 1<<28)
		r.write32(0xc50, 0x20)
		r.write16(0xf48, 4200)
		r.write16(0xa5c, 1100)
		r.write8(0xa0a, 0x40)
		avg := r.adjustGain8814(-1)
		if avg != -1 || r.read8(0xa0a) != 0x83 || r.read16(0x8a4) != 0x2830 {
			t.Fatal("noisy channel detection")
		}
		for _, reg := range []uint16{0xc50, 0xe50, 0x1850, 0x1a50} {
			if r.read8(reg) != 0x22 {
				t.Fatalf("gain at %#x", reg)
			}
		}
		r.write16(0xa5c, 0)
		r.write16(0xf48, 0)
		if r.adjustGain8814(avg) != -1 || r.read8(0xa0a) != 0x40 {
			t.Fatal("quiet channel detection")
		}
	}
}

func Test8814MonitorLifecycle(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	for _, id := range ids8814AU {
		entry, ok := usr.Lookup(id.vid, id.pid)
		if !ok || entry.Info.Name != "Realtek RTL8814AU" || !entry.Info.ReceiveOnly {
			t.Fatalf("missing %04x:%04x", id.vid, id.pid)
		}
	}
	f := fixture8814(t, 0xee, 1, 0x2a, gousb.SpeedHigh)
	f.reg[0xff] = 0x80
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{2: {Address: 2, TransferType: gousb.TransferTypeBulk, MaxPacketSize: 512}}}}
	efuse := f.usb.ControlOut
	var armed, failHop bool
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		switch reg {
		case 0xcf, 0x31, 0x32, 0x33, 0x34:
			return efuse(req, reg, idx, p)
		case 0x1a90:
			if failHop && binary.LittleEndian.Uint32(p)>>20 == 0x18 {
				failHop = false
				return io.ErrShortWrite
			}
		case 0x100:
			if p[0]&0x40 != 0 || (p[0]&0x80 != 0 && (!armed || binary.LittleEndian.Uint32(f.reg[0x608:]) != 0x90003b2f)) {
				t.Fatal("unexpected MAC gate")
			}
		}
		copy(f.reg[reg:], p)
		mirrorRF8814(f, reg, p)
		switch reg {
		case 5:
			f.reg[5] &^= 3
		case 0x208:
			f.reg[0x208] &^= 1
		case 0x205:
			f.reg[reg] &^= 0x80
		case 0x1208:
			f.reg[reg+3] &^= 0x80
		case 3:
			if p[0]&4 != 0 {
				f.reg[0x81] |= 0x80
			}
		}
		return nil
	}
	entry, _ := usr.Lookup(0x2357, 0x0106)
	d := entry.New().(*driver)
	d.openFW8814 = func(*usr.USB) (send8814, error) {
		return func(context.Context, []byte) error { f.reg[0x205] |= 0x80; return nil }, nil
	}
	reads := make(chan struct{}, 1)
	data := make(chan []byte)
	d.openRX = func(*usr.USB) (bulkRead, error) {
		armed = true
		return func(ctx context.Context, p []byte) (int, error) {
			select {
			case reads <- struct{}{}:
			case <-ctx.Done():
				return 0, ctx.Err()
			}
			select {
			case block := <-data:
				if block == nil {
					return 0, io.EOF
				}
				return copy(p, block), nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}, nil
	}
	waitRead := func() {
		t.Helper()
		select {
		case <-reads:
		case <-time.After(time.Second):
			t.Fatal("bulk reader stopped")
		}
	}
	for pass := range 2 {
		armed = false
		if err := d.Prepare(context.Background(), &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.Open(context.Background()); err != nil {
			t.Fatal(err)
		}
		if f.reg[0x290] != 0x1e || f.reg[0x100]&0xc0 != 0x80 || len(d.Channels()) != 39 {
			t.Fatal("monitor configuration")
		}
		waitRead()
		data <- rxRecord(4, 0, false, 4)
		select {
		case fr := <-d.Frames():
			if fr.Freq != 2412 || fr.RSSI != -50 {
				t.Fatal(fr)
			}
		case <-time.After(time.Second):
			t.Fatal("no channel 1 frame")
		}
		waitRead()
		if err := d.SetChannel(36, false); err != nil {
			t.Fatal(err)
		}
		data <- rxRecord(1, 0, false, 4) // outstanding transfer from the channel 1 dwell
		waitRead()
		data <- rxRecord(2, 0, false, 4)
		select {
		case fr := <-d.Frames():
			if fr.MPDU[0] != 2 || fr.Freq != 5180 {
				t.Fatal(fr)
			}
		case <-time.After(time.Second):
			t.Fatal("no 5 GHz frame")
		}
		waitRead()
		if pass == 0 {
			failHop = true
			if err := d.SetChannel(6, false); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0xc0 != 0 {
				t.Fatalf("failed hop %v", err)
			}
			if err := d.SetChannel(6, false); err != nil {
				t.Fatal(err)
			}
		}
		data <- nil
		select {
		case <-d.Disconnected():
		case <-time.After(time.Second):
			t.Fatal("missed disconnect")
		}
		if err := d.Close(); err != nil || f.reg[0x100]&0xc0 != 0 || f.reg[3]&4 != 0 {
			t.Fatalf("power off: %v", err)
		}
	}
}
