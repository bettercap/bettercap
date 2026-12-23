package ar9271

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func TestInitializationTables(t *testing.T) {
	// Independent SHA-256 of address/value pairs (big-endian) from the wifit3 2G20 columns.
	for _, tc := range []struct {
		table []setting
		size  int
		sum   string
	}{
		{mode20[:], 303, "a7631fb9cb9810f5352c300c88c8bd21676b14c87226c44e0c91e74cb8192841"},
		{commonInit[:], 325, "fdd4b1fb208c38aa718795f6ec51ceead442f9f1dbf2bfce1ccd2371343d3d07"},
		{normalGain[:], 33, "a93d7d0d8a9d1c683c3056eb82e496ba87560a13e9ce4a02dcf6aa39463f206e"},
		{highGain[:], 33, "79cb25c6c359c53af3d44e2cafceb2ba45144b4ffe7683aeba672d820bb3f4c7"},
	} {
		h := sha256.New()
		for _, r := range tc.table {
			h.Write(be.AppendUint32(nil, r.addr))
			h.Write(be.AppendUint32(nil, r.value))
		}
		if len(tc.table) != tc.size || fmt.Sprintf("%x", h.Sum(nil)) != tc.sum {
			t.Fatalf("%d rows, digest %x", len(tc.table), h.Sum(nil))
		}
	}
}

type testPipe struct {
	data   chan []byte
	lost   chan struct{}
	closed bool
}

func (p *testPipe) ReadContext(ctx context.Context, b []byte) (int, error) {
	if p.closed {
		return 0, io.EOF
	}
	select {
	case <-p.lost:
		return 0, gousb.TransferNoDevice
	case data := <-p.data:
		return copy(b, data), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
func (p *testPipe) Close() error { p.closed = true; return nil }

type monitorTarget struct {
	*boardTarget
	rom        bool
	endpoint   byte
	services   int
	minor      byte
	maxWrites  int
	failReg    uint32
	stallCal   bool
	commands   []uint16
	pipe       *testPipe
	tx         *testTxPipe
	started    bool
	startedCal bool
}

func (d *monitorTarget) openPipe() (readPipe, error) {
	d.pipe = &testPipe{data: make(chan []byte, 2), lost: make(chan struct{})}
	return d.pipe, nil
}
func (d *monitorTarget) openTx() (writePipe, error) {
	d.tx = &testTxPipe{}
	return d.tx, nil
}

type testTxPipe struct {
	writes [][]byte
	err    error
}

func (p *testTxPipe) WriteContext(_ context.Context, b []byte) (int, error) {
	if p.err != nil {
		return 0, p.err
	}
	p.writes = append(p.writes, bytes.Clone(b))
	return len(b), nil
}
func (d *monitorTarget) control() *control {
	return &control{read: func(ctx context.Context, b []byte) (int, error) {
		if d.pending == nil {
			return 0, gousb.TransferStall
		}
		return d.read(ctx, b)
	}, write: d.send}
}
func (d *monitorTarget) send(ctx context.Context, b []byte) (int, error) {
	if d.rom {
		return 0, gousb.TransferStall
	}
	if b[0] == 0 {
		id := be.Uint16(b[8:])
		p := make([]byte, 8)
		switch id {
		case 2:
			d.services++
			p = append(p, 0, 3, b[10], b[11], 0, byte(d.services), 6, 0, 0, 0)
			if d.services == 1 {
				d.endpoint = 1
			}
		case 5:
			p = append(p, 0, 6, 1, 0)
		case 4:
			return len(b), nil
		default:
			return 0, fmt.Errorf("bad HTC message %d", id)
		}
		be.PutUint16(p[2:], uint16(len(p)-8))
		d.pending = p
		return len(b), nil
	}
	if b[0] != d.endpoint {
		return 0, fmt.Errorf("wrong endpoint %d", b[0])
	}
	cmd := be.Uint16(b[8:])
	d.commands = append(d.commands, cmd)
	rsp := slices.Clone(b[:12])
	switch cmd {
	case 3:
		rsp = append(rsp, 0, 1, 0, d.minor)
	case 0x14:
		for pos := 12; pos < len(b); pos += 4 {
			reg := be.Uint32(b[pos:])
			if reg == d.failReg && d.failReg != 0 {
				return 0, gousb.TransferNoDevice
			}
			val := d.regs[reg]
			if reg == 0x9860 && !d.stallCal {
				val &^= 3
				d.regs[reg] = val
			}
			if reg == 0x7840 {
				val = 1
			}
			rsp = be.AppendUint32(rsp, val)
		}
	case 0x15:
		count := (len(b) - 12) / 8
		d.maxWrites = max(count, d.maxWrites)
		if count > 62 {
			return 0, errors.New("firmware register buffer overflow")
		}
		for pos := 12; pos < len(b); pos += 8 {
			reg, val := be.Uint32(b[pos:]), be.Uint32(b[pos+4:])
			d.regs[reg] = val
			d.writes = append(d.writes, setting{reg, val})
			if reg == 0x9860 && val&1 != 0 {
				d.startedCal = true
			}
		}
	case 0x20:
		if d.minor < 4 {
			return 0, errors.New("old firmware received RMW")
		}
		reg, set, clr := be.Uint32(b[12:]), be.Uint32(b[16:]), be.Uint32(b[20:])
		d.regs[reg] = d.regs[reg]&^clr | set
		if reg == 0x9860 && set&1 != 0 {
			d.startedCal = true
		}
	case 0x04, 0x06, 0x0e, 0x10, 0x11, 0x12, 0x13:
	case 0x0f:
		if !bytes.Equal(b[12:], []byte{0, 1}) {
			return 0, errors.New("wrong RF mode")
		}
	case 0x0c:
		if !d.startedCal || d.pipe == nil || d.pipe.closed {
			return 0, errors.New("firmware RX started before calibration or pending bulk read")
		}
		d.started = true
	case 0x0d:
		d.started = false
		d.regs[0x803c] = 0
	case 0x05:
		if !d.started || d.regs[0x803c]&0x20 == 0 || d.regs[0x8048]&(0x02000020|6) != 6 || d.regs[0x14] != 0xa {
			return 0, errors.New("receiver registers incomplete")
		}
	default:
		return 0, fmt.Errorf("unexpected WMI command %#x", cmd)
	}
	be.PutUint16(rsp[2:], uint16(len(rsp)-8))
	d.pending = rsp
	return len(b), nil
}

func (d *monitorTarget) warmAdapter(t *testing.T) *Adapter {
	t.Helper()
	c := d.control()
	b, fresh, err := c.discover(context.Background())
	if err != nil || b == nil || fresh {
		t.Fatalf("warm firmware discovery: %+v, fresh %v, %v", b, fresh, err)
	}
	return &Adapter{Board: b, c: c, startBulk: d.openPipe}
}

func TestDriverAcrossFirmwareRestart(t *testing.T) {
	ctx := context.Background()
	target := &monitorTarget{boardTarget: newBoardTarget(), rom: true, minor: 4}
	image := make([]byte, 12288)
	image[0], image[len(image)-4] = 1, 1
	path := filepath.Join(t.TempDir(), firmware_name)
	if err := os.WriteFile(path, image, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", path)
	var uploaded []byte
	u := &usr.USB{ControlOut: func(req byte, value, index uint16, data []byte) error {
		if !target.rom {
			return errors.New("download attempted on running firmware")
		}
		switch req {
		case 0x30:
			uploaded = append(uploaded, data...)
		case 0x31:
			if !bytes.Equal(uploaded, image) {
				return errors.New("incomplete firmware")
			}
			target.rom = false
			target.pending = testHex("00000008000000000001002101401600")
		default:
			return errors.New("unexpected vendor request")
		}
		return nil
	}}
	var driver driver
	if err := driver.prepare(ctx, u, target.control(), nil); !errors.Is(err, usr.ErrUSBRestart) {
		t.Fatalf("cold ROM: %v", err)
	}
	if err := driver.prepare(ctx, u, target.control(), nil); err != nil {
		t.Fatal(err)
	}
	driver.adapter.startBulk = target.openPipe
	if driver.MAC().String() != "00:11:22:33:44:55" || target.services != 9 {
		t.Fatalf("wrong MAC or services (%d)", target.services)
	}
	driver.adapter.startTx = target.openTx
	if err := driver.Open(ctx); err != nil {
		t.Fatal(err)
	}
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 0, 1, 2, 3, 4, 5, 2, 0, 1, 2, 3, 4, 5, 0, 0}
	data := []byte{0x08, 0x01, 0, 0, 2, 0, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if err := driver.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if err := driver.InjectFrame(data); err != nil {
		t.Fatal(err)
	}
	if len(target.tx.writes) != 2 {
		t.Fatalf("TX writes %d", len(target.tx.writes))
	}
	for i, tc := range []struct {
		frame []byte
		ep    byte
		hdr   int
	}{{mgmt, 5, 8}, {data, 6, 12}} {
		w := target.tx.writes[i]
		if len(w) != 4+tc.hdr+8+len(tc.frame) || binary.LittleEndian.Uint16(w[2:]) != 0x697e || w[4] != tc.ep || !bytes.Equal(w[4+tc.hdr+8:], tc.frame) {
			t.Fatalf("TX %d wire %x", i, w)
		}
		if binary.LittleEndian.Uint16(w[0:]) != uint16(len(w)-4) || be.Uint16(w[6:]) != uint16(tc.hdr+len(tc.frame)) {
			t.Fatalf("TX %d lengths %x", i, w[:12])
		}
		if i == 0 && (w[16] != 0 || w[17] != 0xff || w[12] != 0 || w[13] != 0) {
			t.Fatalf("mgmt header %x", w[12:20])
		}
		if i == 1 && (w[12] != 2 || w[20] != 0 || w[21] != 0xff || w[22] != 0) {
			t.Fatalf("data header %x", w[12:24])
		}
	}
	if err := driver.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX frame")
	}
	if err := driver.InjectFrame(make([]byte, 4096)); err == nil {
		t.Fatal("accepted oversized TX frame")
	}
	target.tx.err = errors.New("bulk write failed")
	if err := driver.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX error")
	}
	target.tx.err = nil
	if target.regs[0x7014] != 0x142c || target.regs[0x50040] != 0x304 || target.regs[0x9874]&0x3fffffff != 0x30a0cccc || target.regs[0x9814]&0xffffe000 != 0xa9d26000 || target.regs[0x99d0]&0x7ffff != 0x4c6b3 || target.maxWrites != 62 {
		t.Fatalf("incorrect clock, synthesizer, slope or batch count: %#x %#x %#x %#x %#x %d", target.regs[0x7014], target.regs[0x50040], target.regs[0x9874], target.regs[0x9814], target.regs[0x99d0], target.maxWrites)
	}
	frames, disconnected := driver.Frames(), driver.Disconnected()
	sample := func(freq int) {
		t.Helper()
		target.pipe.data <- rxRecord(testHex("d4000000001122334455"), 0x0c)
		select {
		case f, ok := <-frames:
			if !ok || f.Freq != freq || f.Rate != 108 || f.RSSI != -53 {
				t.Fatalf("frame %+v, open %v", f, ok)
			}
		case <-time.After(time.Second):
			t.Fatal("missing capture")
		}
	}
	sample(2412)
	before := target.pipe
	if err := driver.SetChannel(15, true); err == nil || before.closed {
		t.Fatal("invalid tune disturbed capture")
	}
	if err := driver.SetChannel(14, true); err != nil {
		t.Fatal(err)
	}
	if !before.closed || target.regs[ar_phy_cck_tx_ctrl]&ar_phy_cck_tx_ctrl_japan == 0 {
		t.Fatal("old pipe or channel 14 filter")
	}
	sample(2484)
	if err := driver.SetChannel(6, true); err != nil {
		t.Fatal(err)
	}
	if target.regs[ar_phy_cck_tx_ctrl]&ar_phy_cck_tx_ctrl_japan != 0 {
		t.Fatal("inherited channel 14 filter")
	}
	sample(2437)
	close(target.pipe.lost)
	select {
	case <-disconnected:
	case <-time.After(time.Second):
		t.Fatal("disconnect not reported")
	}
	if _, ok := <-frames; ok {
		t.Fatal("frame channel still open")
	}
	if err := driver.SetChannel(11, false); err == nil {
		t.Fatal("tuned after disconnect")
	}
	if err := driver.Close(); err != nil {
		t.Fatal(err)
	}
	if err := driver.prepare(ctx, u, target.control(), nil); err != nil {
		t.Fatal(err)
	}
	driver.adapter.startBulk = target.openPipe
	driver.adapter.startTx = target.openTx
	if driver.adapter.fresh || target.services != 9 {
		t.Fatal("warm reopen repeated cold handshake")
	}
	if err := driver.Open(ctx); err != nil {
		t.Fatal(err)
	}
	if err := driver.Close(); err != nil || target.started || !target.pipe.closed {
		t.Fatalf("incomplete close: %v", err)
	}
	if err := driver.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
}

func TestEEPROMGainAndLegacyFirmware(t *testing.T) {
	for _, tc := range []struct {
		gain, modal byte
		table       []setting
	}{{0, 0, normalGain[:]}, {1, 1, highGain[:]}, {0, 4, normalGain[:]}} {
		target := &monitorTarget{boardTarget: newBoardTarget(), endpoint: 1, minor: 3}
		a := target.warmAdapter(t)
		a.Board.GainType = tc.gain
		m := a.Board.eeprom[52:]
		m[25], m[26], m[36], m[37], m[38] = 0x32, 1, 4, tc.modal, 5
		m[32], m[31] = 7, 17
		receiver, err := a.StartMonitor(context.Background(), 11)
		if err != nil {
			t.Fatal(err)
		}
		idx := slices.Index(target.writes, mode20[0])
		if idx < 0 || !slices.Equal(target.writes[idx:idx+len(mode20)], mode20[:]) || !slices.Equal(target.writes[idx+len(mode20):idx+len(mode20)+33], tc.table) {
			t.Fatal("board selected incorrect table")
		}
		wantQAM := uint32(2)
		if tc.modal == 1 {
			wantQAM = 3
		} else if tc.modal >= 2 {
			wantQAM = 5
		}
		if (target.regs[0x7828]>>12)&7 != wantQAM || target.regs[0xa20c]&0x3f != 17 || target.regs[0xb20c]&0x3f != 17 || slices.Contains(target.commands, 0x20) {
			t.Fatal("incorrect modal settings or legacy firmware used RMW")
		}
		if err := receiver.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFailedCalibrationAndRetry(t *testing.T) {
	target := &monitorTarget{boardTarget: newBoardTarget(), endpoint: 1, minor: 4}
	a := target.warmAdapter(t)
	target.failReg = 0x7840
	if _, err := a.StartMonitor(context.Background(), 1); !errors.Is(err, gousb.TransferNoDevice) {
		t.Fatalf("PA feedback error %v", err)
	}
	if target.pipe != nil || target.started || target.regs[0x9808]&(1<<27) != 0 {
		t.Fatal("enabled RX or left PA calibration running")
	}
	target.failReg = 0
	target.stallCal = true
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	if _, err := a.StartMonitor(ctx, 1); !errors.Is(err, context.DeadlineExceeded) || target.started {
		t.Fatalf("calibration deadline %v", err)
	}
	target.stallCal = false
	r, err := a.StartMonitor(context.Background(), 11)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRegisteredBoardIDs(t *testing.T) {
	if len(usbIDs) != 18 {
		t.Fatal(len(usbIDs))
	}
	for _, id := range usbIDs {
		dev, ok := usr.Lookup(uint16(id>>16), uint16(id))
		if !ok || dev.Info.ReceiveOnly || !dev.Info.Reenumerates || dev.Info.FirmwareName != firmware_name || dev.New().InjectFrame(nil) == nil {
			t.Fatalf("AR9271 USB ID %#x: %+v", id, dev)
		}
	}
}

func TestSpurMasks(t *testing.T) {
	target := &monitorTarget{boardTarget: newBoardTarget(), endpoint: 1, minor: 4}
	a := target.warmAdapter(t)
	// A 2409 MHz spur sits 3 MHz below channel 1. A disabled first slot terminates the map.
	binary.LittleEndian.PutUint16(a.Board.eeprom[100:], 1090)
	p := &phy{c: a.c, ctx: context.Background(), board: a.Board}
	p.mitigateSpur(2412)
	if p.err != nil || target.regs[0x99a0]&0x40000000 == 0 || target.regs[0x990c] != target.regs[0xa3ac] || target.regs[0x990c] == 0 {
		t.Fatalf("missing channel 1 spur masks %x: %v", target.regs[0x990c], p.err)
	}
}

func TestFirmwareStateTransitions(t *testing.T) {
	ctx := context.Background()
	t.Run("waiting for post-boot USB", func(t *testing.T) {
		d := driver{awaitingBoot: true}
		c := control{read: func(context.Context, []byte) (int, error) { return 0, gousb.TransferNoDevice }}
		if err := d.prepare(ctx, nil, &c, nil); !errors.Is(err, usr.ErrUSBRestart) {
			t.Fatalf("lost ROM handle: %v", err)
		}
	})
	t.Run("partway through service negotiation", func(t *testing.T) {
		d := driver{awaitingBoot: true}
		ready := testHex("00000008000000000001002101401600")
		c := control{read: func(_ context.Context, b []byte) (int, error) { return copy(b, ready), nil }, write: func(context.Context, []byte) (int, error) { return 0, gousb.TransferNoDevice }}
		err := d.prepare(ctx, nil, &c, nil)
		if !errors.Is(err, gousb.TransferNoDevice) || errors.Is(err, usr.ErrUSBRestart) {
			t.Fatalf("interrupted handshake: %v", err)
		}
	})
	t.Run("unresponsive running target", func(t *testing.T) {
		c := control{read: func(_ context.Context, b []byte) (int, error) {
			return copy(b, testHex("010000040000000010010001")), nil
		}, write: func(context.Context, []byte) (int, error) { return 0, gousb.TransferStall }}
		if _, _, err := c.discover(ctx); err == nil {
			t.Fatal("mistook active firmware for the boot ROM")
		}
	})
	t.Run("unknown silicon and unsupported firmware", func(t *testing.T) {
		target := &monitorTarget{boardTarget: newBoardTarget(), endpoint: 1, minor: 2}
		if _, _, err := target.control().discover(ctx); err == nil {
			t.Fatal("accepted firmware 1.2")
		}
		target.regs[ar_srev] = 0xdeadbeef
		if _, _, err := target.control().discover(ctx); err == nil {
			t.Fatal("accepted foreign silicon")
		}
	})
}
