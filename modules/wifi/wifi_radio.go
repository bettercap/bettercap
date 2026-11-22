package wifi

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/js"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/session"
	"github.com/evilsocket/islazy/plugin"
	"github.com/robertkrimen/otto"
)

type diagnosticRadio interface {
	network.Radio
	Info() usr.Info
	SendDiagnosticProbe() error
}

type frameObserver interface {
	NextFrame(context.Context) (usr.Frame, error)
}

type usbMonitor struct {
	ctx    context.Context
	radio  diagnosticRadio
	frames frameObserver
}

func newUSBMonitor(ctx context.Context, radio network.Radio, handle network.Handle) *usbMonitor {
	device, ok := radio.(diagnosticRadio)
	frames, observing := handle.(frameObserver)
	if !ok || !observing {
		return nil
	}
	return &usbMonitor{ctx, device, frames}
}

func (mod *WiFiModule) activeUSB() (*usbMonitor, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	if mod.usbMonitor == nil {
		return nil, errors.New("select a USB adapter from wifi.radio.show with wifi.interface and start wifi.recon on")
	}
	return mod.usbMonitor, nil
}

func (mod *WiFiModule) registerRadioHandlers() {
	mod.AddHandler(session.NewModuleHandler("wifi.radio.show", "",
		"List connected USB Wi-Fi adapters supported by bettercap and their wifi.interface selectors.",
		func(args []string) error {
			return mod.showRadios()
		}))
	mod.AddHandler(session.NewModuleHandler("wifi.radio.info", "",
		"Show the active USB radio's factory MAC, channels and driver capabilities as JSON.",
		func([]string) error {
			return mod.showRadioInfo()
		}))
	mod.AddHandler(session.NewModuleHandler("wifi.radio.read", "",
		"Read the next frame from USB recon as JSON (hex capture bytes and radio metadata, five-second timeout).",
		func([]string) error {
			frame, err := mod.readRadioFrame()
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(frame)
		}))
	mod.AddHandler(session.NewModuleHandler("wifi.radio.probe", "",
		"Send one broadcast diagnostic probe from the active USB radio's factory MAC on the current channel.",
		func([]string) error {
			monitor, err := mod.activeUSB()
			if err != nil {
				return err
			}
			return monitor.radio.SendDiagnosticProbe()
		}))
}

func (mod *WiFiModule) showRadioInfo() error {
	monitor, err := mod.activeUSB()
	if err != nil {
		return err
	}
	radio := monitor.radio
	freqs, err := radio.Channels()
	if err != nil {
		return err
	}
	channels := make([]int, 0, len(freqs))
	for _, freq := range freqs {
		channels = append(channels, network.Dot11Freq2Chan(freq))
	}
	caps := radio.Caps()
	info := map[string]any{
		"radio":            radio.Name(),
		"driver":           radio.Info().Name,
		"mac":              radio.Endpoint().HwAddress,
		"channel":          network.GetInterfaceChannel(radio.Name()),
		"channels":         channels,
		"raw_tx":           caps.Inject,
		"hop":              caps.Hop,
		"spoof_mac":        caps.SpoofMAC,
		"active_monitor":   caps.ActiveMonitor.String(),
		"diagnostic_probe": !radio.Info().ReceiveOnly,
	}
	if stats, ok := radio.(usr.Statser); ok {
		n, err := stats.TXCount()
		if err == nil {
			info["tx_success"] = n
		} else if !errors.Is(err, errors.ErrUnsupported) {
			return fmt.Errorf("%s: reading TX counter: %w", radio.Name(), err)
		}
	}
	return json.NewEncoder(mod.Session.Events.Stdout).Encode(info)
}

func (mod *WiFiModule) readRadioFrame() (map[string]any, error) {
	monitor, err := mod.activeUSB()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(monitor.ctx, 5*time.Second)
	defer cancel()
	frame, err := monitor.frames.NextFrame(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: waiting for a frame: %w", monitor.radio.Name(), err)
	}
	return map[string]any{
		"radio":          monitor.radio.Name(),
		"timestamp":      frame.Timestamp.UTC().Format(time.RFC3339Nano),
		"hex":            hex.EncodeToString(frame.MPDU),
		"frequency_mhz":  frame.Freq,
		"rssi_dbm":       frame.RSSI,
		"noise_dbm":      frame.Noise,
		"rate_mbps":      float64(frame.Rate) / 2,
		"short_preamble": frame.ShortPreamble,
		"l2_padding":     frame.L2Pad,
		"bad_fcs":        frame.BadFCS,
	}, nil
}

func init() {
	plugin.Defines["wifiRadioRead"] = func(call otto.FunctionCall) otto.Value {
		if len(call.ArgumentList) != 0 {
			return js.ReportError("wifiRadioRead takes no arguments")
		}
		if session.I == nil {
			return js.ReportError("wifiRadioRead: session is unavailable")
		}
		err, module := session.I.Module("wifi")
		if err != nil {
			return js.ReportError("wifiRadioRead: %v", err)
		}
		frame, err := module.(*WiFiModule).readRadioFrame()
		if err != nil {
			return js.ReportError("wifiRadioRead: %v", err)
		}
		result, err := call.Otto.ToValue(frame)
		if err != nil {
			return js.ReportError("wifiRadioRead: %v", err)
		}
		return result
	}
}
