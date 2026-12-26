package wifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/session"
	"github.com/evilsocket/islazy/plugin"
	"github.com/robertkrimen/otto"
)

type testMonitor struct {
	network.Radio
	probes   int
	inject   bool
	channel  int
	power    usr.TxPowerInfo
	written  [][]byte
	writeErr error
}

func (*testMonitor) Healthy() bool  { return true }
func (*testMonitor) Close() error   { return nil }
func (*testMonitor) Name() string   { return "usb1" }
func (*testMonitor) Info() usr.Info { return usr.Info{Name: "test adapter"} }
func (*testMonitor) Endpoint() *network.Endpoint {
	return &network.Endpoint{HwAddress: "02:00:00:00:00:01"}
}
func (*testMonitor) Channels() ([]int, error) { return []int{2412, 5180, 5190}, nil }
func (m *testMonitor) Caps() network.Caps {
	return network.Caps{Hop: true, Inject: m.inject}
}
func (m *testMonitor) SetChannel(channel int) error {
	if channel != 1 && channel != 36 && channel != 38 {
		return errors.New("unsupported channel")
	}
	m.channel = channel
	network.SetInterfaceCurrentChannel(m.Name(), channel)
	return nil
}
func (m *testMonitor) TxPower() (usr.TxPowerInfo, error) {
	if m.power.Mode == "" {
		return usr.TxPowerInfo{Mode: "auto"}, nil
	}
	return m.power, nil
}
func (m *testMonitor) SetTxPower(dbm int) error {
	if dbm < 0 || dbm > 20 {
		return errors.New("unsupported power")
	}
	m.power = usr.TxPowerInfo{Mode: "fixed", DBM: new(int)}
	*m.power.DBM = dbm
	return nil
}
func (m *testMonitor) SetTxPowerAuto() error {
	m.power = usr.TxPowerInfo{Mode: "auto"}
	return nil
}
func (m *testMonitor) SendDiagnosticProbe() error { m.probes++; return nil }
func (m *testMonitor) WritePacketData(data []byte) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.written = append(m.written, bytes.Clone(data))
	return nil
}
func (*testMonitor) NextFrame(ctx context.Context) (usr.Frame, error) {
	return usr.Frame{MPDU: []byte{0x80, 0, 0xab}, Freq: 5180, RSSI: -43, Rate: 12, Timestamp: time.Unix(1, 0)}, ctx.Err()
}

func TestRadioOperatorCommands(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	s.Modules = append(s.Modules, mod)
	var stdout bytes.Buffer
	s.Events.OnPrint(func(format string, a ...interface{}) { fmt.Fprintf(&stdout, format, a...) })
	for _, name := range []string{
		"wifi.radio.info", "wifi.radio.probe",
		"wifi.radio.channel", "wifi.radio.channel 36", "wifi.radio.txpower", "wifi.radio.txpower 10", "wifi.radio.txpower auto",
	} {
		if err := s.Run(name); err == nil || !strings.Contains(err.Error(), "wifi.radio.show") {
			t.Fatalf("%s before opening: %v", name, err)
		}
	}
	for _, name := range []string{"wifi.radio.read", "wifi.radio.write 8000ab"} {
		if err := s.Run(name); err == nil || !errors.Is(err, errNoCapture) {
			t.Fatalf("%s without capture: %v", name, err)
		}
	}
	if err := s.Run("wifi.radio.read 0"); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("read with zero timeout: %v", err)
	}
	if err := s.Run("wifi.radio.read 5 abc"); err == nil || !strings.Contains(err.Error(), "hexadecimal filter") {
		t.Fatalf("read with odd filter: %v", err)
	}

	r := &testMonitor{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	mod.radio = r
	mod.usbMonitor = &usbMonitor{ctx, r, r, r}
	if err := s.Run("wifi.radio.info"); err != nil {
		t.Fatal(err)
	}
	var info struct {
		Radio          string
		Channels       []int
		RawTX          bool   `json:"raw_tx"`
		Diagnostic     bool   `json:"diagnostic_probe"`
		PowerSupported bool   `json:"tx_power_supported"`
		PowerMode      string `json:"tx_power_mode"`
		PowerDBM       *int   `json:"tx_power_dbm"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil || info.Radio != "usb1" || !info.Diagnostic || info.RawTX ||
		len(info.Channels) != 3 || info.Channels[2] != 38 || !info.PowerSupported || info.PowerMode != "auto" || info.PowerDBM != nil {
		t.Fatalf("info: %s (%v)", stdout.String(), err)
	}
	stdout.Reset()
	if err := s.Run("wifi.radio.read"); err != nil {
		t.Fatal(err)
	}
	var frame map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &frame); err != nil || frame["hex"] != "8000ab" || frame["rate_mbps"] != float64(6) {
		t.Fatalf("read: %s (%v)", stdout.String(), err)
	}
	if err := s.Run("wifi.radio.probe"); err != nil || r.probes != 1 {
		t.Fatalf("probe count %d: %v", r.probes, err)
	}

	stdout.Reset()
	if err := s.Run("wifi.radio.channel 36"); err != nil {
		t.Fatal(err)
	}
	var control struct {
		Channel  int `json:"channel"`
		Freq     int `json:"frequency_mhz"`
		Mode     string
		PowerDBM *int `json:"tx_power_dbm"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &control); err != nil || control.Channel != 36 || control.Freq != 5180 || r.channel != 36 ||
		len(mod.frequencies) != 1 || mod.frequencies[0] != 5180 {
		t.Fatalf("channel set: %s (%v), radio %+v", stdout.String(), err, r)
	}
	stdout.Reset()
	if err := s.Run("wifi.radio.channel"); err != nil {
		t.Fatal(err)
	}
	control = struct {
		Channel  int `json:"channel"`
		Freq     int `json:"frequency_mhz"`
		Mode     string
		PowerDBM *int `json:"tx_power_dbm"`
	}{}
	if err := json.Unmarshal(stdout.Bytes(), &control); err != nil || control.Channel != 36 {
		t.Fatalf("channel get: %s (%v)", stdout.String(), err)
	}
	if err := s.Run("wifi.radio.channel 6"); err == nil || r.channel != 36 {
		t.Fatalf("unsupported channel: %v", err)
	}
	stdout.Reset()
	if err := s.Run("wifi.radio.txpower"); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &control); err != nil || control.Mode != "auto" || control.PowerDBM != nil {
		t.Fatalf("power get: %s (%v)", stdout.String(), err)
	}
	stdout.Reset()
	if err := s.Run("wifi.radio.txpower 10"); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &control); err != nil || control.Mode != "fixed" || control.PowerDBM == nil || *control.PowerDBM != 10 {
		t.Fatalf("power set: %s (%v)", stdout.String(), err)
	}
	if _, value := s.Env.Get("wifi.txpower"); value != "10" {
		t.Fatalf("saved fixed power %q", value)
	}
	if err := s.Run("wifi.radio.txpower 21"); err == nil {
		t.Fatal("accepted invalid power")
	}
	stdout.Reset()
	if err := s.Run("wifi.radio.txpower auto"); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &control); err != nil || control.Mode != "auto" || control.PowerDBM != nil {
		t.Fatalf("power auto: %s (%v)", stdout.String(), err)
	}
	if _, value := s.Env.Get("wifi.txpower"); value != "0" {
		t.Fatalf("saved auto power %q", value)
	}

	const ackHex = "D4000000AABBCCDDEEFF"
	if err := s.Run("wifi.radio.write " + ackHex); err == nil || !strings.Contains(err.Error(), "cannot inject") {
		t.Fatalf("write without raw TX capability: %v", err)
	}
	r.inject = true
	if err := s.Run("wifi.radio.write abc"); err == nil || !strings.Contains(err.Error(), "odd length") {
		t.Fatalf("write odd-length hex: %v", err)
	}
	if err := s.Run("wifi.radio.write " + ackHex); err != nil {
		t.Fatal(err)
	}
	ack := []byte{0xd4, 0, 0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	wantWrite := append([]byte{0, 0, 8, 0, 0, 0, 0, 0}, ack...)
	if len(r.written) != 1 || !bytes.Equal(r.written[0], wantWrite) {
		t.Fatalf("written packet %x, want %x", r.written, wantWrite)
	}
	writeErr := errors.New("TX failed")
	r.writeErr = writeErr
	if err := s.Run("wifi.radio.write " + ackHex); !errors.Is(err, writeErr) {
		t.Fatalf("write error: %v", err)
	}
	r.writeErr = nil

	previous := session.I
	session.I = s
	t.Cleanup(func() { session.I = previous })
	vm := otto.New()
	if err := vm.Set("wifiRadioRead", plugin.Defines["wifiRadioRead"]); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("wifiRadioWrite", plugin.Defines["wifiRadioWrite"]); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("wifiRadioChannel", plugin.Defines["wifiRadioChannel"]); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("wifiRadioTxPower", plugin.Defines["wifiRadioTxPower"]); err != nil {
		t.Fatal(err)
	}
	result, err := vm.Run("var f = wifiRadioRead(); [f.hex, f.frequency_mhz, f.rssi_dbm, f.radio].join(',')")
	if err != nil || result.String() != "8000ab,5180,-43,usb1" {
		t.Fatalf("script read: %v, %v", result, err)
	}
	result, err = vm.Run(`var w = wifiRadioWrite("D4000000AABBCCDDEEFF"); [w.radio, w.written].join(',')`)
	if err != nil || result.String() != "usb1,10" || len(r.written) != 2 || !bytes.Equal(r.written[1], wantWrite) {
		t.Fatalf("script write: %v, %v, packets %x", result, err, r.written)
	}
	for _, expr := range []string{"wifiRadioRead(5, 'zz')", "wifiRadioRead(0)", "wifiRadioRead(601)", "wifiRadioRead(true)"} {
		// Script errors are logged and yield undefined, they do not throw.
		if got, err := vm.Run(expr); err != nil || !got.IsUndefined() {
			t.Fatalf("%s = %v, %v", expr, got, err)
		}
	}
	if got, err := vm.Run(`wifiRadioRead(0.1, 'ffffffff')`); err != nil || !got.IsUndefined() {
		t.Fatalf("filtered read: %v, %v", got, err)
	}
	result, err = vm.Run(`var ff = wifiRadioRead(5, '8000'); [ff.hex, ff.rssi_dbm].join(',')`)
	if err != nil || result.String() != "8000ab,-43" {
		t.Fatalf("script filtered read: %v, %v", result, err)
	}
	result, err = vm.Run(`var rc = wifiRadioChannel(1); [rc.channel, rc.frequency_mhz].join(',')`)
	if err != nil || result.String() != "1,2412" || r.channel != 1 {
		t.Fatalf("script channel set: %v, %v", result, err)
	}
	result, err = vm.Run(`wifiRadioChannel().channel`)
	if err != nil || result.String() != "1" {
		t.Fatalf("script channel get: %v, %v", result, err)
	}
	result, err = vm.Run(`var rp = wifiRadioTxPower(5); [rp.mode, rp.tx_power_dbm].join(',')`)
	if err != nil || result.String() != "fixed,5" {
		t.Fatalf("script power set: %v, %v", result, err)
	}
	result, err = vm.Run(`wifiRadioTxPower('auto').mode + ',' + wifiRadioTxPower().tx_power_dbm`)
	if err != nil || result.String() != "auto,undefined" {
		t.Fatalf("script power auto: %v, %v", result, err)
	}
	for _, expr := range []string{"NaN", "Infinity", "-Infinity", "1.9", "20.9", "1e25"} {
		for _, fn := range []string{"wifiRadioChannel", "wifiRadioTxPower"} {
			got, err := vm.Run(fn + "(" + expr + ")")
			if err != nil || !got.IsUndefined() || r.power.Mode != "auto" || r.channel != 1 {
				t.Fatalf("%s(%s) = %v, %v, channel %d, power %+v", fn, expr, got, err, r.channel, r.power)
			}
		}
	}
	cancel()
	if err := s.Run("wifi.radio.read"); !errors.Is(err, context.Canceled) {
		t.Fatalf("read after stop: %v", err)
	}
}

type blockingUSBHandle struct {
	network.Handle
	entered, release, closed chan struct{}
}

func (h *blockingUSBHandle) WritePacketData([]byte) error {
	close(h.entered)
	<-h.release
	return nil
}

func (h *blockingUSBHandle) Close() { close(h.closed) }

func TestStopWaitsForUSBWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mod := NewWiFiModule(createMockSession())
		h := &blockingUSBHandle{entered: make(chan struct{}), release: make(chan struct{}), closed: make(chan struct{})}
		r := &testMonitor{inject: true}
		ctx, cancel := context.WithCancel(t.Context())
		mod.radio, mod.handle, mod.stopCapture = r, h, cancel
		mod.usbMonitor = &usbMonitor{ctx, r, r, h}
		if err := mod.SetRunning(true, nil); err != nil {
			t.Fatal(err)
		}

		writeDone := make(chan error, 1)
		go func() { _, err := mod.writeRadioFrame("00"); writeDone <- err }()
		<-h.entered
		stopped := make(chan error, 1)
		go func() { stopped <- mod.Stop() }()
		<-ctx.Done()
		time.Sleep(11 * time.Second) // advance beyond the generic stop callback timeout
		select {
		case <-h.closed:
			t.Fatal("closed handle during write")
		case <-stopped:
			t.Fatal("Stop returned before write completed")
		default:
		}
		close(h.release)
		if err := <-writeDone; err != nil {
			t.Fatal(err)
		}
		if err := <-stopped; err != nil {
			t.Fatal(err)
		}
		select {
		case <-h.closed:
		default:
			t.Fatal("Stop returned with handle open")
		}
		if _, err := mod.writeRadioFrame("00"); err == nil {
			t.Fatal("write accepted after stop")
		}
	})
}

type hoppingMonitor struct {
	testMonitor
	hops         []int
	healthChecks atomic.Int64
	unplugged    atomic.Bool
}

func (r *hoppingMonitor) Healthy() bool {
	r.healthChecks.Add(1)
	return !r.unplugged.Load()
}

func (r *hoppingMonitor) SetChannel(channel int) error {
	r.hops = append(r.hops, channel)
	return r.testMonitor.SetChannel(channel)
}

func TestPinWithRunningHopper(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := createMockSession()
		mod := NewWiFiModule(s)
		s.Modules = append(s.Modules, mod)
		r := &hoppingMonitor{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		mod.radio = r
		mod.usbMonitor = &usbMonitor{ctx, r, r, r}
		mod.setFrequenciesLocked([]int{2412, 5180})
		if err := mod.SetRunning(true, nil); err != nil {
			t.Fatal(err)
		}
		go mod.channelHopper(ctx)
		synctest.Wait()
		if r.channel != 1 {
			t.Fatalf("first hop on channel %d", r.channel)
		}

		ap, _ := s.WiFi.AddIfNew("test", "02:00:00:00:00:01", 5180, -42)
		if err := s.Run("wifi.recon " + ap.BSSID()); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if _, err := mod.setRadioChannel(38); err == nil || r.channel != 36 {
			t.Fatalf("conflicting pin: %v, channel %d", err, r.channel)
		}
		if _, err := mod.setRadioChannel(36); err != nil {
			t.Fatal(err)
		}
		if err := s.Run("wifi.recon clear"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		first := len(r.hops)
		state, err := mod.setRadioChannel(38)
		if err != nil || state["frequency_mhz"] != 5190 {
			t.Fatalf("pin: %v, %v", state, err)
		}
		synctest.Wait()
		checks := r.healthChecks.Load()
		time.Sleep(4 * mod.hopPeriod)
		synctest.Wait()
		if r.healthChecks.Load() <= checks {
			t.Fatal("pinned receiver health was not checked")
		}
		state, err = mod.showRadioChannel()
		if err != nil || state["channel"] != 38 || state["frequency_mhz"] != 5190 {
			t.Fatalf("channel readback: %v, %v", state, err)
		}
		if len(r.hops[first:]) != 1 || len(mod.frequencies) != 1 || mod.frequencies[0] != 5190 {
			t.Fatalf("hops %v, frequencies %v", r.hops[first:], mod.frequencies)
		}
		for _, ch := range r.hops[first:] {
			if ch != 38 {
				t.Fatalf("stale hop to %d after pin", ch)
			}
		}
		r.unplugged.Store(true)
		if _, _, stop := mod.hopNext(0); !stop || len(r.hops[first:]) != 1 {
			t.Fatal("unplugged pinned receiver retuned or kept running")
		}

	})
}

func TestConcurrentRadioPowerSettings(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	r := &testMonitor{}
	mod.usbMonitor = &usbMonitor{t.Context(), r, r, r}
	var wg sync.WaitGroup
	for _, dbm := range []int{0, 5, 10} {
		wg.Go(func() {
			for range 50 {
				result, err := mod.setRadioTxPower(dbm)
				if err != nil || *result["tx_power_dbm"].(*int) != dbm {
					t.Errorf("set %d: %v, %v", dbm, result, err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		for range 50 {
			result, err := mod.autoRadioTxPower()
			if err != nil || result["mode"] != "auto" {
				t.Errorf("set auto: %v, %v", result, err)
				return
			}
		}
	})
	wg.Wait()
	_, saved := s.Env.Get("wifi.txpower")
	dbm, mode, err := startupTxPower(saved, true)
	apply := mode == fixedPower
	if err != nil || apply != (r.power.Mode == "fixed") || (apply && dbm != *r.power.DBM) {
		t.Fatalf("saved %q, hardware %+v, err %v", saved, r.power, err)
	}
}

func TestStartupTxPower(t *testing.T) {
	for _, test := range []struct {
		value string
		usb   bool
		dbm   int
		mode  powerMode
	}{
		{"default", true, 0, leavePower}, {"default", false, 30, fixedPower},
		{"0", true, 0, autoPower}, {"auto", true, 0, autoPower}, {"0dBm", true, 0, fixedPower},
		{"0", false, 0, autoPower}, {"auto", false, 0, autoPower}, {"0dBm", false, 0, fixedPower},
		{"30", true, 30, fixedPower}, {"15", false, 15, fixedPower},
	} {
		t.Run(test.value+"/usb="+strconv.FormatBool(test.usb), func(t *testing.T) {
			dbm, mode, err := startupTxPower(test.value, test.usb)
			if err != nil || dbm != test.dbm || mode != test.mode {
				t.Fatalf("got %d, %d, %v", dbm, mode, err)
			}
		})
	}
}

type sweepingMonitor struct {
	hoppingMonitor
	sweeps []int
}

func (r *sweepingMonitor) HopChannel(channel int) error {
	r.sweeps = append(r.sweeps, channel)
	return r.testMonitor.SetChannel(channel)
}

// A sweep visits each channel briefly and may take the radio's lighter tuning
// path. A channel recon stays on is tuned in full.
func TestHopperUsesLightTuningOnlyWhenSweeping(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	r := &sweepingMonitor{}
	mod.radio = r
	mod.setFrequenciesLocked([]int{2412, 5180})
	next, _, stop := mod.hopNext(0)
	if _, _, again := mod.hopNext(next); stop || again {
		t.Fatal("sweep stopped the module")
	}
	if !slices.Equal(r.sweeps, []int{1, 36}) || len(r.hops) != 0 {
		t.Fatalf("sweep: light tunes %v, full tunes %v", r.sweeps, r.hops)
	}

	mod.stickChan = 1
	if _, _, stop := mod.hopNext(0); stop || !slices.Equal(r.hops, []int{1}) {
		t.Fatalf("selected AP channel: full tunes %v, stop %v", r.hops, stop)
	}
	mod.stickChan = 0
	mod.setFrequenciesLocked([]int{5180})
	if _, _, stop := mod.hopNext(0); stop || !slices.Equal(r.hops, []int{1, 36}) || len(r.sweeps) != 2 {
		t.Fatalf("single channel: full tunes %v, light tunes %v, stop %v", r.hops, r.sweeps, stop)
	}
}

// Kernel interfaces never failed recon over TX power: the default must stay
// silent where the platform has no tool to set it, and 0 must not turn into
// an error there.
func TestStartupTxPowerFailure(t *testing.T) {
	unsupported := fmt.Errorf("kernel TX power control requires iw or iwconfig: %w", errors.ErrUnsupported)
	rejected := errors.New("iw: command failed: Operation not supported (-95)")
	ioErr := errors.New("iw: command failed: Input/output error (-5): exit status 251")
	permErr := errors.New("iw: command failed: Operation not permitted (-1): exit status 255")
	for _, test := range []struct {
		name    string
		usb     bool
		setting string
		err     error
		want    powerFailure
	}{
		{"default without iw", false, "default", unsupported, powerQuiet},
		{"auto without iw", false, "0", unsupported, powerQuiet},
		{"explicit power without iw", false, "20", unsupported, powerWarn},
		{"default rejected by the driver", false, "default", rejected, powerQuiet},
		{"auto rejected by the driver", false, "auto", rejected, powerQuiet},
		{"default EIO from the driver", false, "default", ioErr, powerQuiet},
		{"auto EIO from the driver", false, "0", ioErr, powerQuiet},
		{"default unexpected driver error", false, "default", permErr, powerWarn},
		{"explicit power EIO from the driver", false, "20", ioErr, powerWarn},
		{"usb fixed power unsupported", true, "20", unsupported, powerFatal},
	} {
		_, mode, err := startupTxPower(test.setting, test.usb)
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		if got := startupTxPowerFailure(test.usb, test.setting, mode, test.err); got != test.want {
			t.Errorf("%s: got %d, want %d", test.name, got, test.want)
		}
	}
}
