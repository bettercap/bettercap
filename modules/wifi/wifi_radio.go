package wifi

import (
	"bytes"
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
	mod.AddHandler(session.NewModuleHandler("wifi.radio.read [TIMEOUT] [HEX_FILTER]",
		`(?i)^wifi\.radio\.read(?:\s+([0-9]+(?:\.[0-9]+)?))?(?:\s+([a-f0-9]+))?$`,
		"Read the next captured frame as JSON: the raw 802.11 bytes in hex, the radio metadata and the decoded header and payload fields. Optionally wait up to TIMEOUT seconds (default 5) and only for a frame containing the hexadecimal pattern HEX_FILTER.",
		func(args []string) error {
			timeout, err := rawReadTimeout(args[0])
			if err != nil {
				return err
			}
			filter, err := parseRawFilter(args[1])
			if err != nil {
				return err
			}
			frame, err := mod.readRadioFrame(timeout, filter)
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
		"Write one raw 802.11 frame given as hexadecimal MPDU bytes (no radiotap header or FCS) from the active radio, and print a JSON acknowledgement.",
		func(args []string) error {
			report, err := mod.writeRadioFrame(args[0])
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(report)
		}))
}

// rawReadTimeout parses the optional timeout of wifi.radio.read.
func rawReadTimeout(arg string) (time.Duration, error) {
	if arg == "" {
		return rawReadDefaultTimeout, nil
	}
	seconds, err := strconv.ParseFloat(arg, 64)
	if err != nil || seconds <= 0 || seconds > rawReadMaxTimeout.Seconds() {
		return 0, fmt.Errorf("wifi.radio.read: timeout must be greater than 0 and at most %v seconds", rawReadMaxTimeout.Seconds())
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

func (mod *WiFiModule) showRadioInfo() error {
	info, err := mod.radioInfo()
	if err != nil {
		return err
	}
	return json.NewEncoder(mod.Session.Events.Stdout).Encode(info)
}

// radioInfo describes the active radio as JSON. On a kernel interface it
// answers before recon is started too, so that an agent can tell whether the
// selected interface can transmit before trying.
func (mod *WiFiModule) radioInfo() (map[string]any, error) {
	monitor, err := mod.activeUSB()
	if err == nil {
		return usbRadioInfo(monitor.radio)
	}
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	if mod.radio == nil || network.IsUserlandSpec(mod.radio.Name()) {
		return nil, err
	}
	freqs, err := mod.radio.Channels()
	if err != nil {
		return nil, err
	}
	channels := make([]int, 0, len(freqs))
	for _, freq := range freqs {
		channels = append(channels, network.Dot11Freq2Chan(freq))
	}
	radio := mod.radio
	caps := radio.Caps()
	return map[string]any{
		"radio":              radio.Name(),
		"driver":             "kernel",
		"mac":                radio.Endpoint().HwAddress,
		"channel":            network.GetInterfaceChannel(radio.Name()),
		"channels":           channels,
		"raw_tx":             caps.Inject,
		"hop":                caps.Hop,
		"spoof_mac":          caps.SpoofMAC,
		"active_monitor":     caps.ActiveMonitor.String(),
		"diagnostic_probe":   false,
		"tx_power_supported": false,
	}, nil
}

// usbRadioInfo describes a userland USB radio as JSON.
func usbRadioInfo(radio diagnosticRadio) (map[string]any, error) {
	freqs, err := radio.Channels()
	if err != nil {
		return nil, err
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
			return nil, fmt.Errorf("%s: reading TX power: %w", radio.Name(), err)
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
			return nil, fmt.Errorf("%s: reading TX counter: %w", radio.Name(), err)
		}
	}
	return info, nil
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

// readRadioFrame waits up to timeout for the next frame that contains filter
// (for any frame when filter is nil) and describes it as JSON.
func (mod *WiFiModule) readRadioFrame(timeout time.Duration, filter []byte) (rawFrameReport, error) {
	mod.lifecycle.Lock()
	var capture context.Context
	var monitor *usbMonitor
	name := ""
	if mod.usbMonitor != nil {
		monitor, capture, name = mod.usbMonitor, mod.usbMonitor.ctx, mod.usbMonitor.radio.Name()
	} else if mod.handle != nil && mod.captureCtx != nil {
		capture = mod.captureCtx
		if mod.radio != nil {
			name = mod.radio.Name()
		}
	} else {
		mod.lifecycle.Unlock()
		return rawFrameReport{}, errNoCapture
	}
	mod.lifecycle.Unlock()

	ctx, cancel := context.WithTimeout(capture, timeout)
	defer cancel()

	var frame usr.Frame
	var err error
	if monitor != nil {
		// The USB handle keeps one sample for an operator between reads, so
		// a filter is applied by reading until a frame matches.
		for frame, err = monitor.frames.NextFrame(ctx); err == nil; frame, err = monitor.frames.NextFrame(ctx) {
			if filter == nil || bytes.Contains(frame.MPDU, filter) {
				break
			}
		}
	} else {
		frame, err = mod.rawTap.next(ctx, filter)
	}
	if err != nil {
		return rawFrameReport{}, fmt.Errorf("%s: waiting for a frame: %w", name, err)
	}
	return newRawFrameReport(name, frame), nil
}

// writeRadioFrame sends one raw 802.11 frame and reports it as JSON.
func (mod *WiFiModule) writeRadioFrame(encoded string) (map[string]any, error) {
	mpdu, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("wifi.radio.write: invalid hexadecimal frame: %w", err)
	}

	mod.lifecycle.Lock()
	// Everything the acknowledgement needs is collected here: Stop holds
	// this lock while it waits for running writes, so nothing may take it
	// again once the write is over.
	var writer frameWriter
	var name string
	var caps network.Caps
	var stats usr.Statser
	if mod.usbMonitor != nil {
		// The USB handle validates the frame itself.
		writer, name, caps = mod.usbMonitor.writer, mod.usbMonitor.radio.Name(), mod.usbMonitor.radio.Caps()
		stats, _ = mod.usbMonitor.radio.(usr.Statser)
	} else if mod.handle == nil || mod.captureCtx == nil {
		err = errNoCapture
	} else if err = mod.requiresInjection("wifi.radio.write"); err == nil {
		if len(mpdu) < minMPDULength {
			// The kernel path writes to libpcap directly, so refuse here
			// what cannot be an 802.11 frame.
			err = fmt.Errorf("wifi.radio.write: frame too short to be 802.11 (%d bytes, at least %d required)", len(mpdu), minMPDULength)
		} else {
			writer, name, caps = mod.handle, mod.radio.Name(), mod.radio.Caps()
		}
	}
	if err == nil {
		mod.writes.Add(1)
	}
	mod.lifecycle.Unlock()
	if err != nil {
		return nil, err
	}
	defer mod.writes.Done()
	if !caps.Inject {
		return nil, fmt.Errorf("wifi.radio.write: "+errNoRadioInjection, caps)
	}

	// WritePacketData accepts radiotap followed by an MPDU. Supplying an empty
	// header keeps operator-provided MPDUs unambiguous and preserves their bytes.
	data := append([]byte{0, 0, 8, 0, 0, 0, 0, 0}, mpdu...)
	if err := writer.WritePacketData(data); err != nil {
		mod.Session.Queue.TrackError()
		return nil, fmt.Errorf("%s: writing raw frame: %w", name, err)
	}
	mod.Session.Queue.TrackSent(uint64(len(data)))
	report := map[string]any{"radio": name, "written": len(mpdu)}
	if stats != nil {
		if n, err := stats.TXCount(); err == nil {
			report["tx_success"] = n
		}
	}
	return report, nil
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

func wifiRadioScriptValue(call otto.FunctionCall, name string, info any, err error) otto.Value {
	if err != nil {
		return js.ReportError("%s: %v", name, err)
	}
	result, err := call.Otto.ToValue(info)
	if err != nil {
		return js.ReportError("%s: %v", name, err)
	}
	return result
}

// scriptRawReadArgs reads the optional timeout and hexadecimal filter of
// wifiRadioRead from a script call: a number is a timeout in seconds, a
// string is a filter.
func scriptRawReadArgs(name string, call otto.FunctionCall) (time.Duration, []byte, error) {
	timeout, filter := rawReadDefaultTimeout, ""
	for _, arg := range call.ArgumentList {
		if arg.IsNumber() {
			if seconds, err := arg.ToFloat(); err == nil {
				timeout = time.Duration(seconds * float64(time.Second))
				continue
			}
		}
		if arg.IsString() {
			filter = arg.String()
			continue
		}
		return 0, nil, errors.New("expected a timeout in seconds or a hexadecimal filter")
	}
	parsed, err := parseRawFilter(filter)
	if err != nil {
		return 0, nil, err
	}
	if timeout <= 0 || timeout > rawReadMaxTimeout {
		return 0, nil, fmt.Errorf("timeout must be greater than 0 and at most %v seconds", rawReadMaxTimeout.Seconds())
	}
	return timeout, parsed, nil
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
		const name = "wifiRadioRead"
		if len(call.ArgumentList) > 2 {
			return js.ReportError("%s takes an optional timeout in seconds and an optional hexadecimal filter", name)
		}
		timeout, filter, err := scriptRawReadArgs(name, call)
		if err != nil {
			return js.ReportError("%s: %v", name, err)
		}
		mod, err := wifiRadioScriptModule(name)
		if err != nil {
			return js.ReportError("%v", err)
		}
		frame, err := mod.readRadioFrame(timeout, filter)
		if err != nil {
			return js.ReportError("%s: %v", name, err)
		}
		return wifiRadioScriptValue(call, name, frame, nil)
	}

	plugin.Defines["wifiRadioWrite"] = func(call otto.FunctionCall) otto.Value {
		const name = "wifiRadioWrite"
		if len(call.ArgumentList) != 1 || !call.Argument(0).IsString() {
			return js.ReportError("%s takes one hexadecimal string argument", name)
		}
		mod, err := wifiRadioScriptModule(name)
		if err != nil {
			return js.ReportError("%v", err)
		}
		report, err := mod.writeRadioFrame(call.Argument(0).String())
		if err != nil {
			return js.ReportError("%s: %v", name, err)
		}
		return wifiRadioScriptValue(call, name, report, nil)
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
