package wifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/session"
	"github.com/evilsocket/islazy/plugin"
	"github.com/robertkrimen/otto"
)

type testMonitor struct {
	network.Radio
	probes int
}

func (*testMonitor) Name() string   { return "usb1" }
func (*testMonitor) Info() usr.Info { return usr.Info{Name: "test adapter"} }
func (*testMonitor) Endpoint() *network.Endpoint {
	return &network.Endpoint{HwAddress: "02:00:00:00:00:01"}
}
func (*testMonitor) Channels() ([]int, error)     { return []int{2412, 5180}, nil }
func (*testMonitor) Caps() network.Caps           { return network.Caps{Hop: true} }
func (m *testMonitor) SendDiagnosticProbe() error { m.probes++; return nil }
func (*testMonitor) NextFrame(ctx context.Context) (usr.Frame, error) {
	return usr.Frame{MPDU: []byte{0x80, 0, 0xab}, Freq: 5180, RSSI: -43, Rate: 12, Timestamp: time.Unix(1, 0)}, ctx.Err()
}

func TestRadioOperatorCommands(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	s.Modules = append(s.Modules, mod)
	var stdout bytes.Buffer
	s.Events.OnPrint(func(format string, a ...interface{}) { fmt.Fprintf(&stdout, format, a...) })
	for _, name := range []string{"wifi.radio.read", "wifi.radio.info", "wifi.radio.probe"} {
		if err := s.Run(name); err == nil || !strings.Contains(err.Error(), "wifi.radio.show") {
			t.Fatalf("%s before opening: %v", name, err)
		}
	}

	r := &testMonitor{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	mod.usbMonitor = &usbMonitor{ctx, r, r}
	if err := s.Run("wifi.radio.info"); err != nil {
		t.Fatal(err)
	}
	var info struct {
		Radio      string
		Channels   []int
		RawTX      bool `json:"raw_tx"`
		Diagnostic bool `json:"diagnostic_probe"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil || info.Radio != "usb1" || !info.Diagnostic || info.RawTX ||
		len(info.Channels) != 2 || info.Channels[1] != 36 {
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

	previous := session.I
	session.I = s
	t.Cleanup(func() { session.I = previous })
	vm := otto.New()
	if err := vm.Set("wifiRadioRead", plugin.Defines["wifiRadioRead"]); err != nil {
		t.Fatal(err)
	}
	result, err := vm.Run("var f = wifiRadioRead(); [f.hex, f.frequency_mhz, f.rssi_dbm, f.radio].join(',')")
	if err != nil || result.String() != "8000ab,5180,-43,usb1" {
		t.Fatalf("script read: %v, %v", result, err)
	}
	cancel()
	if err := s.Run("wifi.radio.read"); !errors.Is(err, context.Canceled) {
		t.Fatalf("read after stop: %v", err)
	}
}
