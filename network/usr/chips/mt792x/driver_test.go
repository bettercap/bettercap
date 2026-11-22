package mt792x

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type monitorUSB struct {
	rom          *bootROM
	mem          map[uint32]uint32
	wire, regs   hash.Hash
	faultChannel int
	operational  bool
	disconnect   chan struct{}
}

func newMonitorUSB(f Family) *monitorUSB {
	return &monitorUSB{rom: newROM(f), mem: map[uint32]uint32{MT_HW_CHIPID: uint32(f), MT_HW_REV: 10, MT_CONN_ON_MISC: 0, MT_UDMA_CONN_INFRA_STATUS: MT_UDMA_CONN_WFSYS_INIT_DONE}, wire: sha256.New(), regs: sha256.New(), disconnect: make(chan struct{})}
}
func (s *monitorUSB) ctrl(typ, req byte, hi, lo uint16, b []byte) (int, error) {
	select {
	case <-s.disconnect:
		return 0, errors.New("USB disconnect")
	default:
	}
	a := uint32(hi)<<16 | uint32(lo)
	if req == MT_VEND_POWER_ON {
		s.mem[MT_CONN_ON_MISC] = 1
		return 0, nil
	}
	v, ok := s.mem[a]
	if !ok {
		v = 0x40302010
	}
	if typ&0x80 != 0 {
		binary.LittleEndian.PutUint32(b, v)
	} else {
		v = binary.LittleEndian.Uint32(b)
		s.mem[a] = v
	}
	if s.operational {
		s.regs.Write([]byte{typ})
		s.regs.Write(words32(a, v))
	}
	return len(b), nil
}
func (s *monitorUSB) read(ctx context.Context, b []byte) (int, error) {
	select {
	case <-s.disconnect:
		return 0, errors.New("USB disconnect")
	case <-ctx.Done():
		return 0, ctx.Err()
	case data := <-s.rom.events:
		return copy(b, data), nil
	}
}
func (s *monitorUSB) command(ctx context.Context, w []byte) (int, error) {
	if !s.operational {
		return s.rom.command(ctx, w)
	}
	duplicate := bytes.Clone(w)
	duplicate[43] = 1
	s.wire.Write(duplicate)
	txd := w[4:]
	h := s.rom.f.eventHeader()
	e := make([]byte, h+8)
	e[h-8], e[h-7] = 1, txd[39]
	id := txd[36]
	if txd[43]&2 != 0 {
		id = txd[34]
		e[h] = id
		if int(id) == int(byte(s.rom.f.profile().enable.id)) && len(txd) >= 68 && txd[52] == 1 && int(txd[60]) == s.faultChannel {
			binary.LittleEndian.PutUint32(e[h+4:], 0xf)
		}
	}
	binary.LittleEndian.PutUint32(e, uint32(len(e))|7<<27)
	// Only requests for a reply produce an event on the emulated firmware.
	if txd[43]&1 != 0 || id == 0xed {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case s.rom.events <- e:
		}
	}
	return len(w), nil
}

func TestMonitorReference(t *testing.T) {
	for _, tc := range []struct {
		f               Family
		reg, cmd, tunes string
	}{
		{MT7921AU, "c947739d1c1bee10b98920fd27e3ddb28a1290a0e93794f8017f8d36b786d4fb", "d4f95969c68d256ddeb0c0aa947f9b381d09cc7c9db43541ea7887b1da717ea1", "2c148cb860bde4f2f08962b96a29fea65dc4f9f925efb9b22c03726aed731fc1"},
		{MT7925AU, "cb3b5a0cd104b54ecdf569c8fe0050602b47d3edd3595f37f0d17485eb43c0c2", "2a62d6540891e4d9f3eed1fdca852b80445d51b9ce1d0d92f4487637380a46be", "f3aeb8324f428192b1614b9a0facfb138b5f73ec5e66524103abacf633bc00be"},
	} {
		s := newMonitorUSB(tc.f)
		s.operational = true
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		m := startMCU(ctx, tc.f, s.read, s.command, nil)
		caps := Capabilities{AntennaMask: 3, Band2GHz: true, Band5GHz: true, Band6GHz: true}
		r := registers{ctx: ctx, ctrl: s.ctrl}
		err := m.configure(&r, caps, 1)
		if err == nil {
			for h, want := range map[hash.Hash]string{s.wire: tc.cmd, s.regs: tc.reg} {
				if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
					t.Errorf("%s setup %s want %s", tc.f, got, want)
				}
			}
			s.wire.Reset()
			for _, ch := range caps.channels() {
				if err = m.tune(ctx, ch); err != nil {
					break
				}
			}
			if got := fmt.Sprintf("%x", s.wire.Sum(nil)); got != tc.tunes {
				t.Errorf("%s tuning %s", tc.f, got)
			}
		}
		m.close()
		cancel()
		if err != nil {
			t.Fatal(tc.f, err)
		}
	}
}

func TestRegisteredMonitor(t *testing.T) {
	for _, f := range []Family{MT7921AU, MT7925AU} {
		t.Run(f.String(), func(t *testing.T) {
			for _, id := range usbFamilies {
				if id.f == f {
					dev, ok := usr.Lookup(id.vid, id.pid)
					if !ok || !dev.Info.ReceiveOnly || dev.New().(*driver).f != f {
						t.Fatal(id)
					}
				}
			}
			dev, _ := usr.Lookup(0x0e8d, uint16(f))
			d := dev.New().(*driver)
			s := newMonitorUSB(f)
			d.connect = func(*usr.USB) (chipBus, error) { return chipBus{s.ctrl, s.read, s.command, s.rom.scatter, 1024}, nil }
			p, r := fixtureImages(f)
			dir := t.TempDir()
			t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
			patch, wm := "WIFI_MT7961_patch_mcu_1_2_hdr.bin", "WIFI_RAM_CODE_MT7961_1.bin"
			if f == MT7925AU {
				patch, wm = "WIFI_MT7925_PATCH_MCU_1_1_hdr.bin", "WIFI_RAM_CODE_MT7925_1_1.bin"
			}
			for name, b := range map[string][]byte{patch: p, wm: r} {
				if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := d.Prepare(ctx, nil, nil); err != nil {
				t.Fatal(err)
			}
			if d.MAC().String() != "02:03:04:05:06:07" || len(d.Channels()) != 39 {
				t.Fatal(d.caps)
			}
			s.operational = true
			if err := d.Open(ctx); err != nil {
				t.Fatal(err)
			}
			push := func() {
				data := make([]byte, 32+28)
				off := 24
				if f == MT7925AU {
					off = 32
				}
				binary.LittleEndian.PutUint32(data, uint32(off+24)|2<<27)
				data[off] = 0x80
				select {
				case s.rom.events <- data:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
			take := func(ch int) {
				push()
				select {
				case frame := <-d.Frames():
					if frame.Freq != usr.ChannelFreq(ch) || len(frame.MPDU) != 24 || frame.MPDU[0] != 0x80 {
						t.Fatal(ch, frame)
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
			take(1)
			if err := d.SetChannel(36, false); err != nil {
				t.Fatal(err)
			}
			take(36)
			s.faultChannel = 11
			if err := d.SetChannel(11, false); err == nil {
				t.Fatal("failed tuning reported success")
			}
			push()
			select {
			case <-d.Frames():
				t.Fatal("mislabelled frame after failed tune")
			case <-time.After(10 * time.Millisecond):
			}
			if err := d.SetChannel(6, false); err != nil {
				t.Fatal(err)
			}
			take(6)
			if !errors.Is(d.InjectFrame(nil), errors.ErrUnsupported) {
				t.Fatal("unexpected TX")
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			if _, ok := <-d.Frames(); ok {
				t.Fatal("frame stream remained open")
			}

			// Warm attach works even when the firmware files are unavailable.
			t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(dir, "absent"))
			s.operational = false
			s.mem[MT_CONN_ON_MISC] = 3
			s.mem[MT_WFDMA_DUMMY_CR] = 0
			chunks := s.rom.chunks
			if err := d.Prepare(ctx, nil, nil); err != nil {
				t.Fatal(err)
			}
			if s.rom.chunks != chunks || !slices.Contains(d.Channels(), 165) {
				t.Fatal("warm firmware")
			}
			s.operational = true
			if err := d.Open(ctx); err != nil {
				t.Fatal(err)
			}
			take(1)
			close(s.disconnect)
			select {
			case <-d.Disconnected():
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if _, ok := <-d.Frames(); ok {
				t.Fatal("monitor did not close on unplug")
			}
			if err := d.SetChannel(6, false); err == nil {
				t.Fatal("retuned unplugged device")
			}
			_ = d.Close()
		})
	}
}
