package wifi

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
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

type frameWriter interface {
	WritePacketData([]byte) error
}

type usbMonitor struct {
	ctx    context.Context
	radio  diagnosticRadio
	frames frameObserver
	writer frameWriter
}

func newUSBMonitor(ctx context.Context, radio network.Radio, handle network.Handle) *usbMonitor {
	device, ok := radio.(diagnosticRadio)
	frames, observing := handle.(frameObserver)
	if !ok || !observing {
		return nil
	}
	return &usbMonitor{ctx, device, frames, handle}
}

func (mod *WiFiModule) activeUSB() (*usbMonitor, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	return mod.activeUSBLocked()
}

func (mod *WiFiModule) activeUSBLocked() (*usbMonitor, error) {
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
	mod.AddHandler(session.NewModuleHandler("wifi.radio.channel [CHANNEL]", `(?i)^wifi\.radio\.channel(?:\s+([0-9]+))?$`,
		"Show the active USB radio channel, or tune and pin recon to a supported channel.",
		func(args []string) error {
			var info map[string]any
			var err error
			if args[0] == "" {
				info, err = mod.showRadioChannel()
			} else {
				var channel int
				if channel, err = strconv.Atoi(args[0]); err == nil {
					info, err = mod.setRadioChannel(channel)
				}
			}
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(info)
		}))
	mod.AddHandler(session.NewModuleHandler("wifi.radio.txpower [DBM|auto]", `(?i)^wifi\.radio\.txpower(?:\s+(auto|[0-9]+))?$`,
		"Show TX power, set fixed dBm, or restore factory-calibrated automatic power on the active USB radio.",
		func(args []string) error {
			var info map[string]any
			var err error
			switch {
			case args[0] == "":
				info, err = mod.showRadioTxPower()
			case strings.EqualFold(args[0], "auto"):
				info, err = mod.autoRadioTxPower()
			default:
				var dbm int
				if dbm, err = strconv.Atoi(args[0]); err == nil {
					info, err = mod.setRadioTxPower(dbm)
				}
			}
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(info)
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
	mod.AddHandler(session.NewModuleHandler("wifi.radio.write HEX", `(?i)^wifi\.radio\.write\s+([a-f0-9]+)$`,
		"Write one raw 802.11 frame as hexadecimal MPDU bytes (no radiotap or FCS) from the active USB radio.",
		func(args []string) error {
			return mod.writeRadioFrame(args[0])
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
	if power, ok := radio.(usr.TxPowerController); ok {
		state, err := power.TxPower()
		if errors.Is(err, errors.ErrUnsupported) {
			info["tx_power_supported"] = false
		} else if err != nil {
			return fmt.Errorf("%s: reading TX power: %w", radio.Name(), err)
		} else {
			info["tx_power_supported"] = !state.AutoOnly
			info["tx_power_mode"] = state.Mode
			info["tx_power_dbm"] = state.DBM
		}
	} else {
		info["tx_power_supported"] = false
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

// Channel numbers overlap between bands. Use the same advertised MHz value
// for validation, hopper selection and display.
func advertisedFrequency(freqs []int, channel int) int {
	for _, freq := range freqs {
		if channel > 0 && network.Dot11Freq2Chan(freq) == channel {
			return freq
		}
	}
	return 0
}

func radioChannelInfo(radio diagnosticRadio, channel, freq int) map[string]any {
	return map[string]any{
		"radio":         radio.Name(),
		"channel":       channel,
		"frequency_mhz": freq,
	}
}

func (mod *WiFiModule) showRadioChannel() (map[string]any, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	monitor, err := mod.activeUSBLocked()
	if err != nil {
		return nil, err
	}
	freqs, err := monitor.radio.Channels()
	if err != nil {
		return nil, err
	}
	channel := network.GetInterfaceChannel(monitor.radio.Name())
	return radioChannelInfo(monitor.radio, channel, advertisedFrequency(freqs, channel)), nil
}

func (mod *WiFiModule) setRadioChannel(channel int) (map[string]any, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	monitor, err := mod.activeUSBLocked()
	if err != nil {
		return nil, err
	}
	if !monitor.radio.Caps().Hop {
		return nil, fmt.Errorf("%s: channel tuning: %w", monitor.radio.Name(), errors.ErrUnsupported)
	}
	freqs, err := monitor.radio.Channels()
	if err != nil {
		return nil, err
	}
	freq := advertisedFrequency(freqs, channel)
	if freq == 0 {
		return nil, fmt.Errorf("%s: channel %d is not supported", monitor.radio.Name(), channel)
	}

	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()
	if mod.stickChan != 0 && mod.stickChan != channel {
		return nil, fmt.Errorf("selected AP is on channel %d: clear the AP selection before pinning channel %d", mod.stickChan, channel)
	}
	if err := monitor.radio.SetChannel(channel); err != nil {
		mod.State.Store("channel", network.NO_CHANNEL)
		return nil, fmt.Errorf("%s: tuning to channel %d: %w", monitor.radio.Name(), channel, err)
	}
	mod.State.Store("channel", channel)
	mod.customChannels = true
	mod.setFrequenciesLocked([]int{freq})
	mod.notifyHopper()
	return radioChannelInfo(monitor.radio, channel, freq), nil
}

func radioTxPowerInfo(radio diagnosticRadio, state usr.TxPowerInfo) map[string]any {
	return map[string]any{
		"radio":        radio.Name(),
		"mode":         state.Mode,
		"tx_power_dbm": state.DBM,
	}
}

func (mod *WiFiModule) radioTxPowerControllerLocked() (*usbMonitor, usr.TxPowerController, error) {
	monitor, err := mod.activeUSBLocked()
	if err != nil {
		return nil, nil, err
	}
	controller, ok := monitor.radio.(usr.TxPowerController)
	if !ok {
		return nil, nil, fmt.Errorf("%s: TX power control: %w", monitor.radio.Name(), errors.ErrUnsupported)
	}
	return monitor, controller, nil
}

func (mod *WiFiModule) showRadioTxPower() (map[string]any, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	monitor, controller, err := mod.radioTxPowerControllerLocked()
	if err != nil {
		return nil, err
	}
	state, err := controller.TxPower()
	if err != nil {
		return nil, fmt.Errorf("%s: reading TX power: %w", monitor.radio.Name(), err)
	}
	return radioTxPowerInfo(monitor.radio, state), nil
}

func (mod *WiFiModule) setRadioTxPower(dbm int) (map[string]any, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	monitor, controller, err := mod.radioTxPowerControllerLocked()
	if err != nil {
		return nil, err
	}
	if err := controller.SetTxPower(dbm); err != nil {
		return nil, fmt.Errorf("%s: setting TX power to %d dBm: %w", monitor.radio.Name(), dbm, err)
	}
	value := strconv.Itoa(dbm)
	if dbm == 0 {
		value = "0dBm" // The legacy numeric setting 0 selects automatic power.
	}
	mod.Session.Env.Set("wifi.txpower", value)
	state, err := controller.TxPower()
	if err != nil {
		return nil, fmt.Errorf("%s: reading TX power: %w", monitor.radio.Name(), err)
	}
	return radioTxPowerInfo(monitor.radio, state), nil
}

func (mod *WiFiModule) autoRadioTxPower() (map[string]any, error) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	monitor, controller, err := mod.radioTxPowerControllerLocked()
	if err != nil {
		return nil, err
	}
	if err := controller.SetTxPowerAuto(); err != nil {
		return nil, fmt.Errorf("%s: restoring automatic TX power: %w", monitor.radio.Name(), err)
	}
	mod.Session.Env.Set("wifi.txpower", "0")
	state, err := controller.TxPower()
	if err != nil {
		return nil, fmt.Errorf("%s: reading TX power: %w", monitor.radio.Name(), err)
	}
	return radioTxPowerInfo(monitor.radio, state), nil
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

func (mod *WiFiModule) writeRadioFrame(encoded string) error {
	mod.lifecycle.Lock()
	monitor, err := mod.activeUSBLocked()
	if err == nil {
		mod.writes.Add(1)
	}
	mod.lifecycle.Unlock()
	if err != nil {
		return err
	}
	defer mod.writes.Done()
	if caps := monitor.radio.Caps(); !caps.Inject {
		return fmt.Errorf("wifi.radio.write: "+errNoRadioInjection, caps)
	}
	mpdu, err := hex.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("wifi.radio.write: invalid hexadecimal frame: %w", err)
	}

	// WritePacketData accepts radiotap followed by an MPDU. Supplying an empty
	// header keeps operator-provided MPDUs unambiguous and preserves their bytes.
	data := append([]byte{0, 0, 8, 0, 0, 0, 0, 0}, mpdu...)
	if err := monitor.writer.WritePacketData(data); err != nil {
		return fmt.Errorf("%s: writing raw frame: %w", monitor.radio.Name(), err)
	}
	return nil
}

func wifiRadioScriptModule(name string) (*WiFiModule, error) {
	if session.I == nil {
		return nil, fmt.Errorf("%s: session is unavailable", name)
	}
	err, module := session.I.Module("wifi")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return module.(*WiFiModule), nil
}

func wifiRadioScriptValue(call otto.FunctionCall, name string, info map[string]any, err error) otto.Value {
	if err != nil {
		return js.ReportError("%s: %v", name, err)
	}
	result, err := call.Otto.ToValue(info)
	if err != nil {
		return js.ReportError("%s: %v", name, err)
	}
	return result
}

func scriptInteger(arg otto.Value) (int, error) {
	if arg.IsNumber() {
		n, err := arg.ToFloat()
		// The exclusive upper bound is exactly representable even on 64-bit hosts.
		if err == nil && n >= float64(math.MinInt) && n < -float64(math.MinInt) && math.Trunc(n) == n {
			return int(n), nil
		}
	}
	return 0, errors.New("expected a finite integer")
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

	plugin.Defines["wifiRadioWrite"] = func(call otto.FunctionCall) otto.Value {
		if len(call.ArgumentList) != 1 {
			return js.ReportError("wifiRadioWrite takes one hexadecimal string argument")
		}
		if !call.Argument(0).IsString() {
			return js.ReportError("wifiRadioWrite: frame must be a hexadecimal string")
		}
		if session.I == nil {
			return js.ReportError("wifiRadioWrite: session is unavailable")
		}
		err, module := session.I.Module("wifi")
		if err != nil {
			return js.ReportError("wifiRadioWrite: %v", err)
		}
		if err := module.(*WiFiModule).writeRadioFrame(call.Argument(0).String()); err != nil {
			return js.ReportError("wifiRadioWrite: %v", err)
		}
		return otto.TrueValue()
	}

	plugin.Defines["wifiRadioChannel"] = func(call otto.FunctionCall) otto.Value {
		const name = "wifiRadioChannel"
		if len(call.ArgumentList) > 1 {
			return js.ReportError("%s takes zero arguments or one channel number", name)
		}
		mod, err := wifiRadioScriptModule(name)
		if err != nil {
			return js.ReportError("%v", err)
		}
		if len(call.ArgumentList) == 0 {
			info, err := mod.showRadioChannel()
			return wifiRadioScriptValue(call, name, info, err)
		}
		channel, err := scriptInteger(call.Argument(0))
		if err != nil {
			return js.ReportError("%s: %v", name, err)
		}
		info, err := mod.setRadioChannel(channel)
		return wifiRadioScriptValue(call, name, info, err)
	}

	plugin.Defines["wifiRadioTxPower"] = func(call otto.FunctionCall) otto.Value {
		const name = "wifiRadioTxPower"
		if len(call.ArgumentList) > 1 {
			return js.ReportError("%s takes zero arguments, one dBm number, or 'auto'", name)
		}
		mod, err := wifiRadioScriptModule(name)
		if err != nil {
			return js.ReportError("%v", err)
		}
		if len(call.ArgumentList) == 0 {
			info, err := mod.showRadioTxPower()
			return wifiRadioScriptValue(call, name, info, err)
		}
		arg := call.Argument(0)
		if arg.IsString() && strings.EqualFold(arg.String(), "auto") {
			info, err := mod.autoRadioTxPower()
			return wifiRadioScriptValue(call, name, info, err)
		}
		dbm, err := scriptInteger(arg)
		if err != nil {
			return js.ReportError("%s: %v", name, err)
		}
		info, err := mod.setRadioTxPower(dbm)
		return wifiRadioScriptValue(call, name, info, err)
	}
}
