package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Test7612MonitorLifecycle(t *testing.T) {
	fixture7612(t)
	e := emulate7612(t, 0x44)
	e.regs[MTW_ASIC_VER] = 0x76120044
	var rom [512]byte
	copy(rom[:], []byte{0x12, 0x76})
	copy(rom[4:], []byte{2, 3, 4, 5, 6, 7})
	rom[0x34] = 0x22
	rom[0x9e], rom[0x9f] = 0x81, 0x22 // trim 34, offset -1
	rom[0x44], rom[0x45] = 0x83, 0x85
	rom[0x4a] = 0xc2 // chain 0, +2 dBm
	rom[0xfb] = 0x9b // chain gain offsets +3, +1 (UNII-1)
	var opened []int
	u := e.bus.USB
	read := u.ControlIn
	u.ControlIn = func(req uint8, v, off uint16, p []byte) error {
		if req == MTW_EEPROM_READ {
			if len(p) != 4 || off%4 != 0 {
				t.Fatalf("invalid EEPROM read at %x", off)
			}
			copy(p, rom[off:off+4])
			return nil
		}
		return read(req, v, off, p)
	}
	eps := map[gousb.EndpointAddress]gousb.EndpointDesc{}
	for _, addr := range []gousb.EndpointAddress{0x08, 0x84, 0x85} {
		eps[addr] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
	}
	u.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: eps}}
	u.In = func(n int) (*gousb.InEndpoint, error) { opened = append(opened, n|0x80); return nil, nil }
	u.Out = func(n int) (*gousb.OutEndpoint, error) { opened = append(opened, n); return nil, nil }
	profile, ok := usr.Lookup(0x0e8d, 0x7612)
	if !ok || profile.Info.ReceiveOnly {
		t.Fatal("missing transmit-capable MT7612 profile")
	}
	d := profile.New().(*mt7612)
	start := func() {
		t.Helper()
		if err := d.Prepare(t.Context(), u, nil); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(opened, []int{0x84, 0x85, 0x08}) || d.MAC().String() != "02:03:04:05:06:07" {
			t.Fatalf("MT7612 endpoint roles or MAC %v, %s", opened, d.MAC())
		}
		opened = nil
		d.command = e.bus.command
		d.response = read7610Func(func(ctx context.Context, p []byte) (int, error) {
			if len(e.reply) == 0 {
				<-ctx.Done()
				return 0, gousb.TransferCancelled
			}
			return e.bus.response.ReadContext(ctx, p)
		})
	}
	start()
	var switches [][]byte
	command := d.command
	d.command = write7610Func(func(ctx context.Context, p []byte) (int, error) {
		if binary.LittleEndian.Uint32(p)>>20&0x7f == 30 {
			if e.regs[MTW_MAC_SYS_CTRL] != 0 {
				t.Fatal("channel switch while MAC enabled")
			}
			switches = append(switches, bytes.Clone(p[4:12]))
		}
		return command.WriteContext(ctx, p)
	})
	// Signal that a bulk read has started, letting the test retune while it
	// is blocked and verify that old-channel bytes cannot be relabelled.
	readStarted := make(chan struct{})
	transfers := make(chan []byte)
	d.rx = read7610Func(func(ctx context.Context, p []byte) (int, error) {
		select {
		case readStarted <- struct{}{}:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
		select {
		case data := <-transfers:
			return copy(p, data), nil
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	})
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if e.regs[MTW_MAC_SYS_CTRL] != MTW_MAC_RX_EN|MTW_MAC_TX_EN || e.regs[MTW_AUTO_RSP_CFG] != 0 || e.cfg[MT_XO_CTRL5]&0x7f00 != 0x2100 || e.cfg[0x9018]&(1<<21) != 0 {
		t.Fatal("incorrect passive RX initialization")
	}
	if len(d.Channels()) != 22 || *d.tuned.Load() != 1 {
		t.Fatal("incorrect dual-band channels")
	}
	<-readStarted
	if err := d.SetChannel(36, true); err != nil {
		t.Fatal(err)
	}
	if len(switches) != 4 || !bytes.Equal(switches[2], []byte{36, 1, 0, 0, 2, 2, 0, 0}) || !bytes.Equal(switches[3], []byte{36, 1, 0, 0, 2, 2, 0xe0, 0}) {
		t.Fatalf("unexpected channel-switch payloads %x", switches)
	}
	if e.regs[MT_BBP_AGC_BASE+8*4]&0x7f00 != 0x300 || e.regs[MT_BBP_AGC_BASE+9*4]&0x7f00 != 0x100 {
		t.Fatal("board receive gains not applied")
	}
	if err := d.SetChannel(37, false); err == nil || *d.tuned.Load() != 36 {
		t.Fatal("invalid channel changed radio")
	}
	var tx []byte
	d.command = write7610Func(func(_ context.Context, p []byte) (int, error) {
		tx = bytes.Clone(p)
		return len(p), nil
	})
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(tx); got&0xffff != uint32((20+len(mgmt)+3)&^3) || got&(1<<19) == 0 || got&(1<<24) == 0 || got&(3<<25) != 0 || !bytes.Equal(tx[24:24+len(mgmt)], mgmt) {
		t.Fatalf("bad MT7612 management TX %x", tx)
	}
	data := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if err := d.InjectFrame(data); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(tx); got&(3<<25) != 2<<25 || binary.LittleEndian.Uint16(tx[6:8]) != 1<<13 {
		t.Fatalf("bad MT7612 data TX %#08x", got)
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty frame")
	}
	d.command = command
	record := make([]byte, 4+32+32+4)
	binary.LittleEndian.PutUint16(record, 64)
	binary.LittleEndian.PutUint16(record[10:], 30)
	binary.LittleEndian.PutUint16(record[14:], 1<<13)
	record[16] = 200  // -56 dBm
	record[36] = 0x88 // QoS data with 2 bytes of hardware padding
	putLE32(record[4:], MTW_RX_L2PAD)
	copy(record[36+28:], []byte{1, 2, 3, 4})
	transfers <- record // straddled channel switch
	<-readStarted
	transfers <- record
	select {
	case f := <-d.Frames():
		if f.Freq != 5180 || f.RSSI != -59 || f.Rate != 12 || len(f.MPDU) != 30 || !bytes.Equal(f.MPDU[26:], []byte{1, 2, 3, 4}) {
			t.Fatalf("MT7612 frame: %+v", f)
		}
	case <-time.After(time.Second):
		t.Fatal("no frame after tune")
	}
	<-readStarted
	select {
	case <-d.Frames():
		t.Fatal("delivered frame across a retune")
	default:
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := <-d.Frames(); ok || e.regs[MTW_MAC_SYS_CTRL] != 0 {
		t.Fatal("receiver failed to stop")
	}

	// A 5 GHz-only board reopened with running firmware starts on channel 36.
	rom[0x35] = 0x20
	start()
	d.rx = read7610Func(func(context.Context, []byte) (int, error) { return 0, io.EOF })
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	<-d.Disconnected()
	if len(d.Channels()) != 9 || *d.tuned.Load() != 36 || e.ivbStarts != 1 {
		t.Fatal("incorrect warm reopen on single-band board")
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}

func Test7612ReceiveBounds(t *testing.T) {
	d := &mt7612{}
	p := make([]byte, 64)
	binary.LittleEndian.PutUint16(p, 56)
	binary.LittleEndian.PutUint16(p[10:], 24)
	p[36] = 0x80
	if _, ok := d.frame(p, 1); !ok {
		t.Fatal("rejected complete record")
	}
	for _, length := range []uint16{0, 31, 55, 64} {
		binary.LittleEndian.PutUint16(p, length)
		if _, ok := d.frame(p, 1); ok {
			t.Fatalf("accepted invalid DMA length %d", length)
		}
	}
	binary.LittleEndian.PutUint16(p, 56)
	binary.LittleEndian.PutUint16(p[10:], 25)
	if _, ok := d.frame(p, 1); ok {
		t.Fatal("MPDU crossed DMA length")
	}
}
