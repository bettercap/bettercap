package usr

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gopacket/gopacket/layers"
)

type fakeDriver struct {
	channels []int
	mpdu     []byte
	frames   chan Frame
	opened   bool
}

func (f *fakeDriver) Prepare(ctx context.Context, usb *USB, progress ProgressFunc) error {
	return nil
}
func (f *fakeDriver) Open(ctx context.Context) error {
	f.opened = true
	if f.frames == nil {
		f.frames = make(chan Frame)
	}
	return nil
}
func (f *fakeDriver) MAC() net.HardwareAddr {
	return net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
}
func (f *fakeDriver) Channels() []int               { return f.channels }
func (f *fakeDriver) SetChannel(int, bool) error    { return nil }
func (f *fakeDriver) InjectFrame(data []byte) error { f.mpdu = data; return nil }
func (f *fakeDriver) Frames() <-chan Frame          { return f.frames }
func (f *fakeDriver) Close() error                  { return nil }

type fakePowerDriver struct {
	fakeDriver
	state TxPowerInfo
}

func (f *fakePowerDriver) TxPower() (TxPowerInfo, error) { return f.state, nil }
func (f *fakePowerDriver) SetTxPower(dbm int) error {
	f.state = TxPowerInfo{Mode: "fixed", DBM: new(int)}
	*f.state.DBM = dbm
	return nil
}
func (f *fakePowerDriver) SetTxPowerAuto() error {
	f.state = TxPowerInfo{Mode: "auto"}
	return nil
}

func TestRadioTxPowerDelegation(t *testing.T) {
	r := &radio{drv: &fakePowerDriver{}}
	if err := r.SetTxPower(0); err != nil {
		t.Fatal(err)
	}
	if state, err := r.TxPower(); err != nil || state.Mode != "fixed" || state.DBM == nil || *state.DBM != 0 {
		t.Fatalf("fixed zero: %+v, %v", state, err)
	}
	if err := r.SetTxPowerAuto(); err != nil {
		t.Fatal(err)
	}
	if state, err := r.TxPower(); err != nil || state.Mode != "auto" || state.DBM != nil {
		t.Fatalf("auto: %+v, %v", state, err)
	}
	r.drv = &fakeDriver{}
	if err := r.SetTxPower(10); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("unsupported driver: %v", err)
	}
}

// Recon expects MHz, including USB channels that share a number with another band.
func TestChannelsAreFrequencies(t *testing.T) {
	r := &radio{}
	r.drv = &fakeDriver{channels: []int{1, 6, 11, 14, 36, 38, 100, 165}}

	freqs, err := r.Channels()
	if err != nil {
		t.Fatalf("Channels: %v", err)
	}

	want := []int{2412, 2437, 2462, 2484, 5180, 5190, 5500, 5825}
	if len(freqs) != len(want) {
		t.Fatalf("got %d frequencies, want %d (%v)", len(freqs), len(want), freqs)
	}

	for i := range want {
		if freqs[i] != want[i] {
			t.Errorf("freq[%d] = %d, want %d", i, freqs[i], want[i])
		}
	}
}

func TestRadiotapLinkType(t *testing.T) {
	if radiotapLinkType != layers.LinkTypeIEEE80211Radio {
		t.Errorf("link type = %d, want %d (RadioTap)", radiotapLinkType, layers.LinkTypeIEEE80211Radio)
	}
}

func TestDiagnosticRadioCapabilities(t *testing.T) {
	r := &radio{info: Info{ProbeRequestsOnly: true, ActiveMonitor: ActiveMonitorNone}}
	caps := r.Caps()
	if caps.Inject || caps.SpoofMAC || !caps.Hop {
		t.Fatalf("incorrect diagnostic-only capabilities: %+v", caps)
	}
	if err := r.SendDiagnosticProbe(); err == nil {
		t.Fatal("sent probe without opening radio")
	}
	if !(new(radio)).Caps().Inject {
		t.Fatal("existing drivers lost injection capability")
	}
}

func TestNextFrameSharesReconCapture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		driver := &fakeDriver{frames: make(chan Frame, 1)}
		h := newHandle(driver)
		driver.frames <- Frame{MPDU: []byte{0x01}}
		if _, _, err := h.ReadPacketData(); err != nil {
			t.Fatal(err)
		}

		got := make(chan Frame, 1)
		go func() {
			f, err := h.NextFrame(t.Context())
			if err != nil {
				t.Error(err)
			}
			got <- f
		}()
		synctest.Wait()
		f := Frame{MPDU: testBeacon(), Freq: 2437, RSSI: -51}
		driver.frames <- f
		data, ci, err := h.ReadPacketData()
		if err != nil || !bytes.Equal(data[rtHdrLen:], f.MPDU) {
			t.Fatalf("recon capture %x: %v", data, err)
		}
		sample := <-got
		if !bytes.Equal(sample.MPDU, f.MPDU) || sample.Freq != f.Freq || sample.RSSI != f.RSSI || !sample.Timestamp.Equal(ci.Timestamp) {
			t.Fatalf("unexpected sample %+v", sample)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if _, err := h.NextFrame(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("quiet radio: %v", err)
		}
		close(driver.frames)
		if _, _, err := h.ReadPacketData(); !errors.Is(err, io.EOF) {
			t.Fatalf("disconnect: %v", err)
		}
		if _, err := h.NextFrame(t.Context()); !errors.Is(err, io.EOF) {
			t.Fatalf("observer after disconnect: %v", err)
		}
	})
}

func TestDiagnosticProbeUsesFactoryAddress(t *testing.T) {
	driver := &fakeDriver{}
	r := &radio{drv: driver, opened: true, channel: 6}
	if err := r.SendDiagnosticProbe(); err != nil {
		t.Fatal(err)
	}
	mpdu := driver.mpdu
	broadcast := bytes.Repeat([]byte{0xff}, 6)
	if len(mpdu) < 24 || mpdu[0] != 0x40 || !bytes.Equal(mpdu[4:10], broadcast) ||
		!bytes.Equal(mpdu[10:16], driver.MAC()) || !bytes.Equal(mpdu[16:22], broadcast) ||
		!bytes.Contains(mpdu[24:], []byte("bettercap-tx-test")) {
		t.Fatalf("unexpected diagnostic probe %x", mpdu)
	}
}

func TestHandleWritePacketDataPreservesMPDU(t *testing.T) {
	driver := &fakeDriver{}
	h := newHandle(driver)
	ack := []byte{0xd4, 0, 0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	data := append([]byte{0, 0, 8, 0, 0, 0, 0, 0}, ack...)
	if err := h.WritePacketData(data); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(driver.mpdu, ack) || h.writes.Load() != 1 || h.errors.Load() != 0 {
		t.Fatalf("injected %x, writes %d, errors %d", driver.mpdu, h.writes.Load(), h.errors.Load())
	}
}

func TestUSBRegulatoryRegionUnsupported(t *testing.T) {
	if err := (&radio{}).SetRegion("US"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("explicit region: %v", err)
	}
}

// slowDriver blocks in the step under test until released, optionally
// returning as soon as its context is cancelled.
type slowDriver struct {
	fakeDriver
	honorCancel bool
	release     chan struct{}
	ctx         context.Context
	closed      chan struct{}
	slowClose   bool
}

func (d *slowDriver) Open(ctx context.Context) error {
	d.ctx = ctx
	if d.release == nil {
		return d.fakeDriver.Open(ctx)
	}
	if d.honorCancel {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-d.release:
		}
	} else {
		<-d.release
	}
	return nil
}

func (d *slowDriver) Close() error {
	if d.slowClose {
		<-d.release
	}
	close(d.closed)
	return nil
}

func shortLimits(t *testing.T) {
	t.Helper()
	prepare, open, grace, nudge, limit := prepareLimit, openLimit, overrunGrace, closeGrace, closeLimit
	prepareLimit, openLimit, overrunGrace = 40*time.Millisecond, 40*time.Millisecond, 40*time.Millisecond
	closeGrace, closeLimit = 20*time.Millisecond, 40*time.Millisecond
	t.Cleanup(func() {
		prepareLimit, openLimit, overrunGrace, closeGrace, closeLimit = prepare, open, grace, nudge, limit
	})
}

// Drivers keep the Open context for their receiver: it must survive a
// successful bring-up for as long as the radio is open, and end with it.
func TestOpenContextOutlivesBringUp(t *testing.T) {
	shortLimits(t)
	drv := &slowDriver{closed: make(chan struct{})}
	r := &radio{drv: drv, prepared: true}
	if _, err := r.Open(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * openLimit)
	if err := drv.ctx.Err(); err != nil {
		t.Fatalf("receiver context ended after bring-up: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if drv.ctx.Err() == nil {
		t.Fatal("receiver context is still alive after Close")
	}
}

func TestOpenOverrunIsCancelled(t *testing.T) {
	shortLimits(t)
	drv := &slowDriver{honorCancel: true, release: make(chan struct{}), closed: make(chan struct{})}
	r := &radio{drv: drv, prepared: true}
	start := time.Now()
	if _, err := r.Open(); err == nil || !strings.Contains(err.Error(), "did not finish") {
		t.Fatalf("stalled bring-up: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("stalled bring-up held the radio for %s", elapsed)
	}
	select {
	case <-drv.closed:
	case <-time.After(time.Second):
		t.Fatal("driver was not closed after a cancelled bring-up")
	}
	if r.Healthy() || r.drv != nil {
		t.Fatal("radio is still usable after a failed bring-up")
	}
}

// A step that ignores its context is abandoned, and the driver is only closed
// once that step has returned.
func TestOpenOverrunIsAbandoned(t *testing.T) {
	shortLimits(t)
	drv := &slowDriver{release: make(chan struct{}), closed: make(chan struct{})}
	r := &radio{drv: drv, prepared: true}
	start := time.Now()
	if _, err := r.Open(); err == nil || !strings.Contains(err.Error(), "not responding") {
		t.Fatalf("wedged bring-up: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("wedged bring-up held the radio for %s", elapsed)
	}
	select {
	case <-drv.closed:
		t.Fatal("driver closed while Open was still running")
	case <-time.After(3 * closeLimit):
	}
	close(drv.release)
	select {
	case <-drv.closed:
	case <-time.After(time.Second):
		t.Fatal("driver was not closed once Open returned")
	}
}

func TestCloseDoesNotWaitForAWedgedDriver(t *testing.T) {
	shortLimits(t)
	drv := &slowDriver{slowClose: true, release: make(chan struct{}), closed: make(chan struct{})}
	life, stop := context.WithCancelCause(context.Background())
	r := &radio{drv: drv, prepared: true, opened: true, life: life, stop: stop}
	start := time.Now()
	if err := r.Close(); err == nil || !strings.Contains(err.Error(), "not responding") {
		t.Fatalf("wedged close: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("wedged close held the radio for %s", elapsed)
	}
	if life.Err() == nil {
		t.Fatal("a slow Close did not get its context cancelled")
	}
	close(drv.release)
	select {
	case <-drv.closed:
	case <-time.After(time.Second):
		t.Fatal("teardown did not finish once the driver returned")
	}
}

func TestGuardReportsStepErrors(t *testing.T) {
	shortLimits(t)
	ctx, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	busy, err := guard(ctx, stop, "step", time.Second, func(context.Context) error { return ErrUSBRestart })
	if busy != nil || !errors.Is(err, ErrUSBRestart) || ctx.Err() != nil {
		t.Fatalf("step error: busy=%v err=%v ctx=%v", busy != nil, err, ctx.Err())
	}
	// An overrun never looks like a restart request, whatever the step returns.
	_, err = guard(ctx, stop, "step", 10*time.Millisecond, func(ctx context.Context) error {
		<-ctx.Done()
		return ErrUSBRestart
	})
	if err == nil || errors.Is(err, ErrUSBRestart) {
		t.Fatalf("overrun: %v", err)
	}
}
