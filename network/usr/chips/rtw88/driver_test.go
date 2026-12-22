package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type monitorFixture struct {
	*radio8822B
	usb                  *usr.USB
	driver               *driver
	reading              chan struct{}
	incoming             chan []byte
	armed, refuseChannel bool
	commands             int
}

func newMonitorFixture(t *testing.T) *monitorFixture {
	f := &monitorFixture{radio8822B: testRadio(t), reading: make(chan struct{}, 1), incoming: make(chan []byte)}
	f.usb = f.bus()
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{}}}
	for _, addr := range []gousb.EndpointAddress{0x84, 5, 6, 7} {
		f.usb.Intf.Setting.Endpoints[addr] = gousb.EndpointDesc{Address: addr, TransferType: gousb.TransferTypeBulk}
	}
	out, in := f.usb.ControlOut, f.usb.ControlIn
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x100 {
			if p[0]&0x40 != 0 {
				t.Fatal("enabled MAC TX during monitor bring-up")
			}
			if p[0]&0x80 != 0 && (!f.armed || binary.LittleEndian.Uint32(f.regs[0x608:]) != 0x90000001) {
				t.Fatal("opened monitor gate before posting RX and configuring filters")
			}
		}
		if reg == 0xe90 && f.refuseChannel && binary.LittleEndian.Uint32(p)>>20 == 0x18 {
			f.refuseChannel = false
			return io.ErrShortWrite
		}
		return out(req, reg, idx, p)
	}
	f.usb.ControlIn = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0xfa0 && len(p) == 4 {
			value := uint32(0)
			switch binary.LittleEndian.Uint32(f.regs[0x8fc:]) {
			case 0x200:
				value = 0x34567
			case 0x202:
				value = 0x12345
			}
			binary.LittleEndian.PutUint32(p, value)
			return nil
		}
		return in(req, reg, idx, p)
	}
	dev, ok := usr.Lookup(0x2357, 0x138)
	if !ok || !dev.Info.ReceiveOnly || dev.Info.ActiveMonitor != usr.ActiveMonitorNone {
		t.Fatal("RTL8822BU monitor registration")
	}
	f.driver = dev.New().(*driver)
	f.driver.firmwarePipe = func(*usr.USB) (sendFirmware, error) { return f.firmware, nil }
	f.driver.receiver = func(*usr.USB) (readUSB, error) {
		f.armed = true
		return func(ctx context.Context, p []byte) (int, error) {
			select {
			case f.reading <- struct{}{}:
			case <-ctx.Done():
				return 0, ctx.Err()
			}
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
func (f *monitorFixture) firmware(ctx context.Context, p []byte) error {
	if p[5] != 0x13 {
		return f.send(ctx, p)
	}
	if len(p) != 80 || p[0] != 32 || p[2] != 0 || binary.LittleEndian.Uint16(p[28:]) != 0x1320 {
		f.t.Fatal("bad firmware command descriptor")
	}
	cmd := p[48:]
	if cmd[0] != 1 || cmd[1] != 0xff || cmd[6] != byte(f.commands) {
		f.t.Fatal("bad firmware command header")
	}
	switch cmd[2] {
	case 0xd:
		if cmd[4] != 12 || cmd[10] != 48 {
			f.t.Fatal("bad FIFO boundary")
		}
		copy(f.regs[0x8a00:], cmd[:4])
	case 0x11:
		if cmd[4] != 16 || cmd[8] != f.otp[9] || cmd[9] != 2 || cmd[10] != 3 || cmd[11] != 0x33 || cmd[13] != 7 {
			f.t.Fatal("bad firmware board profile", cmd)
		}
	default:
		f.t.Fatal("unexpected firmware command")
	}
	f.commands++
	return nil
}

func (f *monitorFixture) open() {
	f.t.Helper()
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		f.t.Fatal(err)
	}
	if err := f.driver.Open(context.Background()); err != nil {
		f.t.Fatal(err)
	}
}
func (f *monitorFixture) waitRead() {
	f.t.Helper()
	select {
	case <-f.reading:
	case <-time.After(time.Second):
		f.t.Fatal("RX read did not start")
	}
}

func TestMonitorLifecycle(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	f := newMonitorFixture(t)
	f.open()
	defer f.driver.Close()
	f.waitRead()
	if len(f.driver.Channels()) != 39 || f.driver.MAC().String() != "02:11:22:33:44:55" || f.regs[0x100]&0xc0 != 0x80 || f.commands != 2 {
		t.Fatal("unexpected monitor state")
	}
	if err := f.driver.InjectFrame(nil); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatal(err)
	}
	packet := make([]byte, 24+14)
	binary.LittleEndian.PutUint32(packet, 14)
	copy(packet[24:], "0123456789")
	f.incoming <- packet
	select {
	case frame := <-f.driver.Frames():
		if frame.Freq != 2412 || string(frame.MPDU) != "0123456789" {
			t.Fatal(frame)
		}
	case <-time.After(time.Second):
		t.Fatal("initial frame missing")
	}
	f.waitRead()
	if err := f.driver.SetChannel(36, true); err != nil {
		t.Fatal(err)
	}
	f.incoming <- packet // this read started on channel 1
	f.waitRead()
	select {
	case <-f.driver.Frames():
		t.Fatal("stale frame leaked across band switch")
	default:
	}
	f.incoming <- packet
	select {
	case frame := <-f.driver.Frames():
		if frame.Freq != 5180 {
			t.Fatal(frame)
		}
	case <-time.After(time.Second):
		t.Fatal("5 GHz frame missing")
	}
	f.waitRead()
	for _, ch := range f.driver.Channels() {
		if err := f.driver.SetChannel(ch, true); err != nil {
			t.Fatalf("channel %d: %v", ch, err)
		}
		synth := binary.LittleEndian.Uint32(f.regs[0x2860:])
		mux := binary.LittleEndian.Uint32(f.regs[0xcbc:]) >> 8 & 3
		if int(synth&255) != ch || synth&(3<<10) != 3<<10 || (synth&0x10100 != 0) != (ch > 14) || (mux == 2) != (ch <= 14) {
			t.Fatalf("channel %d: synth=%x mux=%d", ch, synth, mux)
		}
	}
	if err := f.driver.SetChannel(38, true); err == nil {
		t.Fatal("accepted invalid channel")
	}
	f.refuseChannel = true
	if err := f.driver.SetChannel(6, true); !errors.Is(err, io.ErrShortWrite) || f.driver.tuned.Load() != nil || f.regs[0x100]&0xc0 != 0 {
		t.Fatalf("failed tune left gate open: %v", err)
	}
	if err := f.driver.SetChannel(6, true); err != nil {
		t.Fatal(err)
	}
	f.incoming <- nil
	select {
	case <-f.driver.Disconnected():
	case <-time.After(time.Second):
		t.Fatal("unplug not reported")
	}
	if err := f.driver.Close(); err != nil || f.powerDown != 1 {
		t.Fatal("close", err)
	}
	f.offs, f.segment, f.pages, f.commands = 0, 0, 0, 0
	f.armed = false
	f.open()
	f.waitRead()
	if err := f.driver.Close(); err != nil || f.powerDown != 2 {
		t.Fatal("reopen/close", err)
	}
}

func TestMonitorStartupFailure(t *testing.T) {
	f := newMonitorFixture(t)
	f.driver.receiver = func(*usr.USB) (readUSB, error) { return nil, io.ErrUnexpectedEOF }
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.driver.Open(context.Background()); !errors.Is(err, io.ErrUnexpectedEOF) || f.powerDown != 1 || f.driver.cancel != nil {
		t.Fatal("failed startup cleanup", err)
	}
	if err := f.driver.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCCKPacketDetectionThreshold(t *testing.T) {
	f := testRadio(t)
	r := registers{ctx: context.Background(), usb: f.bus()}
	detector := detector{}
	f.regs[0xa0a] = 0x83
	for _, test := range []struct {
		count uint16
		want  byte
	}{{800, 0x83}, {0, 0x83}, {0, 0x40}, {900, 0x40}, {1600, 0x83}} {
		binary.LittleEndian.PutUint16(f.regs[0xa5c:], test.count)
		detector.sample(&r)
		if got := f.regs[0xa0a]; r.err != nil || got != test.want {
			t.Fatalf("false alarm count %d: threshold %#x, want %#x, err %v", test.count, got, test.want, r.err)
		}
	}
}
