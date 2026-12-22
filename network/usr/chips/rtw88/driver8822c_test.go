package rtw88

import (
	"bytes"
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

type monitorFixture8822C struct {
	*radio8822B
	usb             *usr.USB
	driver          *driver8822C
	incoming        chan []byte
	ack             []byte
	cfgPage         []byte
	reading         atomic.Bool
	armed, failTune bool
	boots, batches  int
	grant           uint32
}

func monitor8822C(t *testing.T, combo bool) *monitorFixture8822C {
	f := &monitorFixture8822C{radio8822B: testRadio(t), incoming: make(chan []byte), grant: 0x6321a586}
	var err error
	f.fw, err = parse8822C(nic8822C)
	if err != nil {
		t.Fatal(err)
	}
	f.regs[0xfc], f.regs[0xf3], f.regs[0x29], f.regs[0xa] = 0x13, 8, 0x85, 0x20
	board := byte(0)
	if combo {
		board = 0x20
	}
	copy(f.otp[:], bytes.Repeat([]byte{255}, len(f.otp)))
	copy(f.otp[:], []byte{0x0e, 0x29, 0x81, 0xef, 0x2e, 0xff, 0x35, 0x0f, 0x3e, 0xff, board, 0x2f, 0x3c, 0xff, 0x33, 6, 0xff, 0x4f, 0x4e, 0x18, 0x21, 0x4f, 0x57, 0xff, 2, 0x6f, 0x58, 0x11, 0x22, 0x33, 0x44, 0x55, 0xff})
	f.otp[0x1ef], f.otp[0x1b0] = 0x13, 0x12
	u := f.bus()
	f.usb = u
	u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Class: gousb.ClassVendorSpec, Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{}}}
	for _, ep := range []gousb.EndpointAddress{5, 6, 7, 0x84} {
		u.Intf.Setting.Endpoints[ep] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
	}
	emulateConverters8822C(f.radio8822B, u)
	out := u.ControlOut
	u.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		switch reg {
		case 0x80:
			if len(p) == 2 && p[0]&1 != 0 {
				f.boots++
				f.segment, f.offs = 0, 0
			}
		case 0x100:
			if p[0]&macTX != 0 {
				t.Fatal("enabled air TX")
			}
			if p[0]&macRX != 0 && f.regs[0x60f] == 0x85 && f.regs[0x205]&0x7f == 7 && !f.armed && f.regs[0x6a0] != 0 {
				t.Fatal("opened monitor before receive endpoint")
			}
		case 0x1d0:
			if f.regs[0x1a0] == 0xfd && p[0] == 0x4c {
				f.regs[0x1a0], f.regs[0x1a6], f.regs[0x1a8] = 0x19, 0x70, 0x40
			}
		case 0x1d4, 0x1d8:
			if p[0] == 0x6d {
				f.regs[0x49c] = p[1] & 1
			}
		case 0x3c60, 0x4c60:
			if f.reading.Load() {
				t.Fatal("in-flight USB read overlapped RF tune")
			}
			if f.failTune {
				f.failTune = false
				return io.ErrShortWrite
			}
		case 0x1700:
			switch binary.LittleEndian.Uint32(p) {
			case 0x800f0038:
				binary.LittleEndian.PutUint32(f.regs[0x1708:], f.grant)
			case 0xc00f0038:
				f.grant = binary.LittleEndian.Uint32(f.regs[0x1704:])
			}
		}
		return out(req, reg, idx, p)
	}
	dev, ok := usr.Lookup(0x2001, 0x3329)
	if !ok || dev.InterfaceClass != gousb.ClassVendorSpec || !dev.Info.ReceiveOnly || dev.Info.ActiveMonitor != usr.ActiveMonitorNone {
		t.Fatal("missing RTL8822CU monitor profile")
	}
	f.driver = dev.New().(*driver8822C)
	f.driver.firmwarePipe = func(*usr.USB) (sendFirmware, error) { return f.sendPage, nil }
	f.driver.phyInput = func(*usr.USB) (readUSB, error) {
		return func(_ context.Context, p []byte) (int, error) {
			if f.ack == nil {
				t.Fatal("unexpected PHY read")
			}
			n := copy(p, f.ack)
			f.ack = nil
			f.batches++
			return n, nil
		}, nil
	}
	f.driver.receiver = func(*usr.USB) (readUSB, error) {
		if f.regs[0x100]&macGates != 0 || f.regs[0x608] != 1 || f.regs[0x60b] != 0x90 || f.regs[0x6a5] != 0xff || f.regs[0x60f] != 0x85 {
			t.Fatal("invalid monitor gate or filters")
		}
		f.armed = true
		return func(ctx context.Context, p []byte) (int, error) {
			f.reading.Store(true)
			defer f.reading.Store(false)
			select {
			case <-ctx.Done():
				return 0, ctx.Err()
			case data := <-f.incoming:
				if data == nil {
					return 0, io.EOF
				}
				return copy(p, data), nil
			}
		}, nil
	}
	return f
}

func (f *monitorFixture8822C) sendPage(_ context.Context, p []byte) error {
	if f.ack != nil {
		f.t.Fatal("configuration page reused too soon")
	}
	if p[5] == 0x10 {
		if f.segment < 3 {
			f.pages++
			f.page = bytes.Clone(p)
		} else {
			f.cfgPage = bytes.Clone(p[48:])
		}
		f.regs[0x205] |= 0x80
		return nil
	}
	msg := p[48:]
	if msg[2] == 0xd {
		copy(f.regs[0x8100:], msg[:4])
	}
	if msg[2] != 8 {
		return nil
	}
	ack := make([]byte, 44)
	ack[0], ack[11] = 20, 0x10
	body := ack[24:]
	body[0], body[2], body[5], body[6], body[8], body[9] = 0xff, 1, 0xff, 8, msg[6], msg[7]
	var offsets, values uint32
	for records := f.cfgPage; len(records) > 0; records = records[12:] {
		if binary.LittleEndian.Uint32(records[8:]) != 0 {
			offsets += uint32(binary.LittleEndian.Uint16(records[2:]))
			values += binary.LittleEndian.Uint32(records[4:])
		}
	}
	binary.LittleEndian.PutUint32(body[12:], offsets)
	binary.LittleEndian.PutUint32(body[16:], values)
	f.ack = ack
	return nil
}
func (f *monitorFixture8822C) open() {
	f.t.Helper()
	f.armed = false
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		f.t.Fatal(err)
	}
	if err := f.driver.Open(context.Background()); err != nil {
		f.t.Fatal(err)
	}
}
func (f *monitorFixture8822C) capture(ch int) {
	f.t.Helper()
	p := make([]byte, 48)
	binary.LittleEndian.PutUint32(p, 9|1<<16|1<<26)
	p[24], p[25], p[26] = 4, 46, 65
	copy(p[32:], "helloFCS!")
	select {
	case f.incoming <- p:
	case <-time.After(time.Second):
		f.t.Fatal("receiver stalled")
	}
	select {
	case frame := <-f.driver.Frames():
		if frame.Freq != usr.ChannelFreq(ch) || frame.RSSI != -45 || string(frame.MPDU) != "hello" {
			f.t.Fatal(frame)
		}
	case <-time.After(time.Second):
		f.t.Fatal("no frame")
	}
}
func TestMonitor8822CU(t *testing.T) {
	for _, combo := range []bool{false, true} {
		f := monitor8822C(t, combo)
		f.open()
		f.capture(1)
		if f.driver.board.PackageType != 7 || f.pages != 100 || f.batches != 24 || f.driver.MAC().String() != "02:11:22:33:44:55" || len(f.driver.Channels()) != 39 {
			t.Fatal("incomplete startup", f.pages, f.batches)
		}
		want := uint32(0x7700)
		if combo {
			want = 0x6321a586
		}
		if f.grant != want {
			t.Fatal("coexistence grant", f.grant)
		}
		if err := f.driver.SetChannel(153, false); err != nil {
			t.Fatal(err)
		}
		f.capture(153)
		if err := f.driver.SetChannel(47, false); err == nil {
			t.Fatal("invalid channel")
		}
		f.failTune = true
		if err := f.driver.SetChannel(1, true); !errors.Is(err, io.ErrShortWrite) || f.driver.channel != 0 || f.regs[0x100]&macGates != 0 {
			t.Fatal("unsuccessful retune", err)
		}
		if err := f.driver.SetChannel(36, false); err != nil {
			t.Fatal(err)
		}
		f.capture(36)
		f.incoming <- nil
		select {
		case <-f.driver.Disconnected():
		case <-time.After(time.Second):
			t.Fatal("missed unplug")
		}
		if err := f.driver.Close(); err != nil || f.grant != 0x6321a586 || f.regs[0x100] != 0xea {
			t.Fatal("shutdown", err)
		}
		f.open()
		f.capture(1)
		if err := f.driver.Close(); err != nil || f.boots != 4 || f.powerDown != 4 {
			t.Fatal("reopen", f.boots, f.powerDown, err)
		}
	}
}

func TestMonitor8822CUFailedStart(t *testing.T) {
	f := monitor8822C(t, false)
	if err := f.driver.Prepare(context.Background(), f.usb, nil); err != nil {
		t.Fatal(err)
	}
	f.driver.receiver = func(*usr.USB) (readUSB, error) { return nil, io.ErrClosedPipe }
	if err := f.driver.Open(context.Background()); !errors.Is(err, io.ErrClosedPipe) || f.armed || f.grant != 0x6321a586 || f.powerDown != 2 || f.regs[0x100] != 0xea {
		t.Fatal("could not unwind monitor startup", err)
	}
	if err := f.driver.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMonitor8822CURegistration(t *testing.T) {
	for _, id := range ids8822CU {
		found := 0
		for _, dev := range usr.Devices() {
			if dev.VID != id[0] || dev.PID != id[1] || dev.Info.Name != "Realtek RTL8822CU" {
				continue
			}
			found++
			if (dev.MatchConfig != nil) != (id == [2]uint16{0x2357, 0x0137}) || dev.New() == nil {
				t.Fatal("descriptor selection", id)
			}
		}
		if found != 1 {
			t.Fatalf("registered %04x:%04x %d times", id[0], id[1], found)
		}
	}
}
