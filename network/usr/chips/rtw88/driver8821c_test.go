package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type monitorFixture8821C struct {
	*radio8822B
	usb             *usr.USB
	driver          *driver8821C
	incoming        chan []byte
	bulkIn          atomic.Bool
	boots, commands int
	armed, failTune bool
	grant           uint32
}

func monitor8821C(t *testing.T, bluetooth bool) *monitorFixture8821C {
	radio := newFirmwareFixture8821C(t).radio8822B
	f := &monitorFixture8821C{radio8822B: radio, incoming: make(chan []byte), grant: 0x7a123487}
	f.otp[9] = 0x22
	if !bluetooth {
		f.regs[0x6a] = 0
		f.otp[9] = 3
	}
	f.usb = f.bus()
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Number: 2, Class: gousb.ClassVendorSpec, Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{}}}
	for _, addr := range []gousb.EndpointAddress{5, 6, 7, 0x84} {
		f.usb.Intf.Setting.Endpoints[addr] = gousb.EndpointDesc{Address: addr, TransferType: gousb.TransferTypeBulk}
	}
	out := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x80 && len(p) == 2 && binary.LittleEndian.Uint16(p)&1 != 0 {
			f.boots++
			f.segment, f.commands, f.offs = 0, 0, 0
		}
		if reg == 0xc90 && binary.LittleEndian.Uint32(p)>>20 == 0x18 {
			if f.bulkIn.Load() {
				t.Fatal("RF tuned during a bulk read")
			}
			if f.failTune {
				f.failTune = false
				return io.ErrShortWrite
			}
		}
		if reg == 0x100 {
			if p[0]&macTX != 0 {
				t.Fatal("air TX enabled")
			}
			if p[0]&macRX != 0 && (!f.armed || f.regs[0x608] != 1 || f.regs[0x60b] != 0x90) {
				t.Fatal("RX gate opened before endpoint and filters")
			}
		}
		if reg == 0x1d0 && p[0] == 0x4c {
			if p[1] != f.otp[9] || f.commands != 2 {
				t.Fatal("invalid board information")
			}
			if f.regs[0x1a0] == 0xfd {
				f.regs[0x1a0], f.regs[0x1a6] = 0x19, 0x50
			}
		}
		if reg == 0x1700 {
			switch binary.LittleEndian.Uint32(p) {
			case 0x800f0038:
				binary.LittleEndian.PutUint32(f.regs[0x1708:], f.grant)
			case 0xc00f0038:
				f.grant = binary.LittleEndian.Uint32(f.regs[0x1704:])
			}
		}
		return out(req, reg, idx, p)
	}
	for _, id := range ids8821CU {
		dev, ok := usr.Lookup(id[0], id[1])
		if !ok || dev.InterfaceClass != gousb.ClassVendorSpec || !dev.Info.ReceiveOnly || dev.Info.ActiveMonitor != usr.ActiveMonitorNone {
			t.Fatal("wrong RTL8821CU registration", id)
		}
		f.driver = dev.New().(*driver8821C)
	}
	f.driver.firmwarePipe = func(*usr.USB) (sendFirmware, error) { return f.sendFirmware, nil }
	f.driver.receiver = func(*usr.USB) (readUSB, error) {
		if binary.LittleEndian.Uint32(f.regs[0x2860:])&0x10dff != 0xc01 {
			t.Fatal("first bulk IN before successful band prime")
		}
		f.armed = true
		return func(ctx context.Context, p []byte) (int, error) {
			f.bulkIn.Store(true)
			defer f.bulkIn.Store(false)
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case data := <-f.incoming:
				if data == nil {
					return 0, gousb.ErrorNoDevice
				}
				return copy(p, data), nil
			}
		}, nil
	}
	return f
}

func (f *monitorFixture8821C) sendFirmware(ctx context.Context, p []byte) error {
	if p[5] != 0x13 {
		return f.send(ctx, p)
	}
	if f.segment != 3 || f.ready != f.boots {
		f.t.Fatal("board command before firmware ready")
	}
	cmd := p[48:]
	switch f.commands {
	case 0:
		if cmd[2] != 0xd || cmd[10] != 48 {
			f.t.Fatal("FIFO boundary")
		}
		copy(f.regs[0x8a00:], cmd[:4])
	case 1:
		pkg := byte(0)
		if f.boots%2 == 0 {
			pkg = 5
		}
		if cmd[2] != 0x11 || cmd[8] != f.otp[9] || cmd[9] != 4 || cmd[11] != 0x11 || cmd[13] != pkg {
			f.t.Fatalf("unexpected PHY info on boot %d: %x", f.boots, cmd)
		}
	default:
		f.t.Fatal("unexpected firmware command")
	}
	f.commands++
	return nil
}

func (f *monitorFixture8821C) open() {
	f.armed = false
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		f.t.Fatal(err)
	}
	if err := f.driver.Open(context.Background()); err != nil {
		f.t.Fatal(err)
	}
}

func (f *monitorFixture8821C) capture(ch int) {
	f.t.Helper()
	data := make([]byte, 48)
	binary.LittleEndian.PutUint32(data, 9|1<<16|1<<26)
	data[24], data[25] = 1, 60
	copy(data[32:], "helloFCS!")
	select {
	case f.incoming <- data:
	case <-time.After(time.Second):
		f.t.Fatal("USB reader stopped")
	}
	select {
	case frame := <-f.driver.Frames():
		if string(frame.MPDU) != "hello" || frame.Freq != usr.ChannelFreq(ch) || frame.RSSI != -50 {
			f.t.Fatal(frame)
		}
	case <-time.After(time.Second):
		f.t.Fatal("no frame")
	}
}

func TestMonitor8821CU(t *testing.T) {
	for _, bt := range []bool{false, true} {
		f := monitor8821C(t, bt)
		f.open()
		f.capture(1)
		if f.driver.board.PackageType != 5 || len(f.driver.Channels()) != 39 || f.pages != 70 || f.boots != 2 {
			t.Fatal("incomplete startup", f.boots, f.pages)
		}
		if err := f.driver.SetChannel(153, true); err != nil {
			t.Fatal(err)
		}
		f.capture(153)
		if err := f.driver.SetChannel(47, false); err == nil {
			t.Fatal("invalid 20 MHz channel")
		}
		if err := f.driver.InjectFrame(nil); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatal(err)
		}
		f.failTune = true
		if err := f.driver.SetChannel(1, false); !errors.Is(err, io.ErrShortWrite) {
			t.Fatal(err)
		}
		if f.driver.channel != 0 || f.regs[0x100]&macGates != 0 {
			t.Fatal("failed retune left capture enabled")
		}
		if err := f.driver.SetChannel(36, false); err != nil {
			t.Fatal(err)
		}
		f.capture(36)
		f.incoming <- nil
		select {
		case <-f.driver.Disconnected():
		case <-time.After(time.Second):
			t.Fatal("disconnect missed")
		}
		if err := f.driver.Close(); err != nil || f.grant != 0x7a123487 || f.regs[0x100] != 0xea {
			t.Fatal("shutdown", err)
		}
		f.open()
		f.capture(1)
		if err := f.driver.Close(); err != nil || f.boots != 4 || f.powerDown != 4 {
			t.Fatal("warm reopen", err, f.boots, f.powerDown)
		}
	}
}

func TestMonitor8821CUFailedPrime(t *testing.T) {
	f := monitor8821C(t, true)
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		t.Fatal(err)
	}
	out := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0xc90 && f.regs[0xaa] == 3 && binary.LittleEndian.Uint32(p)>>20 == 0x18 {
			return io.ErrShortWrite
		}
		return out(req, reg, idx, p)
	}
	if err := f.driver.Open(context.Background()); !errors.Is(err, io.ErrShortWrite) || f.armed || f.powerDown != 2 || f.grant != 0x7a123487 {
		t.Fatal("bad failed prime", err, f.armed, f.powerDown)
	}
	if err := f.driver.Close(); err != nil {
		t.Fatal(err)
	}
}

func Test8821CUAntennaRouting(t *testing.T) {
	// Shared BTG, alternate antenna, PTA, no switch and WLAN-only boards.
	for _, tc := range []struct {
		bt                       bool
		rfe                      byte
		pins2, pol2, pins5, pol5 byte
	}{
		{true, 0x22, 0x77, 1, 0x77, 1}, {true, 4, 0x77, 2, 0x77, 2},
		{true, 3, 0x66, 1, 0x77, 2}, {true, 0, 0x66, 2, 0x77, 1},
		{true, 13, 0, 0, 0, 0}, {false, 3, 0x77, 1, 0x77, 2}, {false, 11, 0x77, 2, 0x77, 1},
		{false, 5, 0, 0, 0, 0}, {false, 2, 0x77, 1, 0x77, 1},
	} {
		f := monitor8821C(t, tc.bt)
		r := registers{ctx: context.Background(), usb: f.usb}
		b := Board8821CU{Board: Board{RFE: tc.rfe}, Bluetooth: tc.bt}
		c := coex8821C{}
		c.setup(&r, b)
		for _, five := range []bool{false, true} {
			c.route(&r, b, five)
			pins, pol := tc.pins2, tc.pol2
			grant := uint32(0x7700)
			if tc.bt {
				grant = c.grant &^ 0xff80
			}
			if five {
				pins, pol = tc.pins5, tc.pol5
				if tc.bt {
					grant |= 0x3300
				}
			}
			if r.err != nil || f.regs[0xcb4] != pins || f.regs[0xcb7]>>4&3 != pol || f.grant != grant {
				t.Fatalf("board %+v 5GHz %t, pins %#x polarity %d grant %#x, %v", tc, five, f.regs[0xcb4], f.regs[0xcb7]>>4&3, f.grant, r.err)
			}
		}
	}
}

func Test8821CUReceiverGain(t *testing.T) {
	d := testRadio(t)
	r := registers{ctx: context.Background(), usb: d.bus()}
	d.regs[0xaaa] = 8
	d.regs[0xc50] = 0x1c
	g := gain8821C{}
	g.initialize(&r)
	if d.regs[0xa0a] != 7 || d.regs[0xaaa] != 10 {
		t.Fatal("initial CCK gain")
	}
	g.sample(&r)
	if d.regs[0xa0a] != 3 || d.regs[0xaaa] != 8 || d.regs[0xc50] != 0x1c {
		t.Fatal("quiet sensitivity")
	}
	binary.LittleEndian.PutUint32(d.regs[0xf48:], 5040)
	binary.LittleEndian.PutUint32(d.regs[0xa5c:], 2000)
	g.sample(&r)
	if r.err != nil || d.regs[0xa0a] != 7 || d.regs[0xaaa] != 10 || d.regs[0xc50] != 0x1e {
		t.Fatal("false-alarm gain", r.err)
	}
}
