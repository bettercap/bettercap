package usr

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/google/gousb"

	"github.com/bettercap/bettercap/v2/network"
)

func init() {
	network.RegisterRadioFactory(newRadio)
}

// radio is the network.Radio implementation for a userland USB device: it owns
// the gousb handle, the chip driver, and the synthetic Endpoint the rest of
// bettercap uses to describe the card.
type radio struct {
	spec     string
	index    int
	filtVID  uint16
	filtPID  uint16
	ctx      *gousb.Context
	dev      *gousb.Device
	cfg      *gousb.Config
	intf     *gousb.Interface
	usb      *USB
	drv      Driver
	info     Info
	ep       *network.Endpoint
	prepared bool
	opened   bool
	closed   atomic.Bool
	mu       sync.Mutex
}

func newRadio(spec string) (network.Radio, bool, error) {
	if !network.IsUserlandSpec(spec) {
		return nil, false, nil
	}

	index, vid, pid, err := network.ParseUserlandSpec(spec)
	if err != nil {
		return nil, true, err
	}

	return &radio{
		spec:    spec,
		index:   index,
		filtVID: vid,
		filtPID: pid,
	}, true, nil
}

func (r *radio) Name() string {
	return fmt.Sprintf("usb%d", r.index)
}

func (r *radio) Endpoint() *network.Endpoint { return r.ep }

// Prepare finds the device, claims its USB interface and lets the chip driver
// read the ROM so that we know the MAC address and the capabilities before the
// module decides how to behave.
func (r *radio) Prepare() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.prepared {
		return nil
	}

	ctx := gousb.NewContext()

	devices, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		vid, pid := uint16(desc.Vendor), uint16(desc.Product)
		if r.filtVID != 0 && (vid != r.filtVID || pid != r.filtPID) {
			return false
		}
		_, supported := Lookup(vid, pid)
		return supported
	})
	if err != nil && len(devices) == 0 {
		ctx.Close()
		return fmt.Errorf("usb: could not enumerate devices: %w", err)
	}

	if len(devices) == 0 {
		ctx.Close()
		return fmt.Errorf("%w (plug a supported adapter, or check that no kernel driver owns it)", ErrNotSupported)
	}

	// Keep the requested device, release the rest.
	if r.index >= len(devices) {
		for _, d := range devices {
			d.Close()
		}
		ctx.Close()
		return fmt.Errorf("usb%d: only %d supported device(s) found", r.index, len(devices))
	}

	dev := devices[r.index]
	for i, d := range devices {
		if i != r.index {
			d.Close()
		}
	}

	// Only Linux has kernel drivers to detach from the interface. Asking
	// libusb for auto-detach on macOS makes it attempt an exclusive claim
	// that fails with LIBUSB_ERROR_ACCESS (-3), so do not ask there.
	if runtime.GOOS == "linux" {
		_ = dev.SetAutoDetach(true)
	}

	desc := dev.Desc
	profile, ok := Lookup(uint16(desc.Vendor), uint16(desc.Product))
	if !ok {
		dev.Close()
		ctx.Close()
		return fmt.Errorf("%w (%04x:%04x)", ErrNotSupported, uint16(desc.Vendor), uint16(desc.Product))
	}

	cfg, err := dev.Config(1)
	if err != nil {
		firstErr := err
		// A few sticks expose the wireless interface as config 0.
		if cfg, err = dev.Config(0); err != nil {
			dev.Close()
			ctx.Close()
			return fmt.Errorf("usb: could not select configuration (config 1: %v): %w", firstErr, err)
		}
	}

	intf, err := cfg.Interface(0, 0)
	if err != nil {
		cfg.Close()
		dev.Close()
		ctx.Close()
		return fmt.Errorf("usb: could not claim interface 0: %w", err)
	}

	drv := profile.New()
	usb := NewUSB(dev, intf)

	if err := drv.Prepare(context.Background(), usb, func(f float64, msg string) {
		network.Debug("usb: %s (%.0f%%)", msg, f*100)
	}); err != nil {
		intf.Close()
		cfg.Close()
		dev.Close()
		ctx.Close()
		return err
	}

	r.ctx = ctx
	r.dev = dev
	r.cfg = cfg
	r.intf = intf
	r.usb = usb
	r.drv = drv
	r.info = profile.Info

	mac := drv.MAC()
	r.ep = network.NewEndpointNoResolve(network.MonitorModeAddress, mac.String(), r.Name(), 0)
	r.prepared = true
	r.closed.Store(false)

	return nil
}

// Channels returns the supported frequencies in MHz: the wifi module's
// setFrequencies() expects MHz (channels are derived from them), exactly like
// network.GetSupportedFrequencies does for the kernel backend.
func (r *radio) Channels() ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return nil, errors.New("usb: radio not prepared")
	}

	channels := r.drv.Channels()
	freqs := make([]int, 0, len(channels))
	for _, channel := range channels {
		if freq := ChannelFreq(channel); freq != 0 {
			freqs = append(freqs, freq)
		}
	}

	return freqs, nil
}

func (r *radio) SetChannel(channel int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return errors.New("usb: radio not prepared")
	}

	if err := r.drv.SetChannel(channel, false); err != nil {
		return err
	}

	// The status bar reads the channel from this package level map, which
	// the kernel backend fills in SetInterfaceChannel. A userland radio has
	// to do it itself or bettercap displays "ch. -1".
	network.SetInterfaceCurrentChannel(r.Name(), channel)
	return nil
}

// TXCount exposes the chip TX counter when the driver provides one, which is
// how TX can be verified on hardware without a second sniffer.
func (r *radio) TXCount() (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return 0, errors.New("usb: radio not prepared")
	}
	if s, ok := r.drv.(Statser); ok {
		return s.TXCount()
	}
	return 0, errors.New("usb: this driver does not expose TX counters")
}

// SendDiagnosticProbe asks a capable driver to send one factory-address probe request.
func (r *radio) SendDiagnosticProbe() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.opened {
		return errors.New("usb: radio is closed")
	}
	if d, ok := r.drv.(interface{ SendDiagnosticProbe() error }); ok {
		return d.SendDiagnosticProbe()
	}
	return errors.New("usb: diagnostic probe is unavailable")
}

// SetTxPower is a no-op for now: TX power on these chips comes from the ROM
// calibrated per-rate tables, and overriding it is a later feature.
func (r *radio) SetTxPower(txpower int) error { return nil }

// SetRegion is a no-op: userland drivers here do not implement regulatory
// domain programming yet.
func (r *radio) SetRegion(region string) error { return nil }

func (r *radio) Open() (network.Handle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.prepared {
		return nil, errors.New("usb: radio not prepared")
	}
	if r.opened {
		return nil, errors.New("usb: radio already open")
	}

	if err := r.drv.Open(context.Background()); err != nil {
		_ = r.closeLocked()
		return nil, err
	}

	r.opened = true
	return newHandle(r.drv), nil
}

func (r *radio) Healthy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed.Load() || r.drv == nil {
		return false
	}
	if d, ok := r.drv.(Disconnecter); ok {
		select {
		case <-d.Disconnected():
			return false
		default:
		}
	}
	return true
}

func (r *radio) Caps() network.Caps {
	r.mu.Lock()
	defer r.mu.Unlock()
	caps := network.Caps{
		Inject:        !r.info.ProbeRequestsOnly,
		Hop:           true,
		SpoofMAC:      !r.info.ProbeRequestsOnly,
		ActiveMonitor: network.FakeMacUnimplemented,
	}

	switch r.info.ActiveMonitor {
	case ActiveMonitorNone:
		caps.ActiveMonitor = network.FakeMacNone
	case ActiveMonitorFixedMAC:
		caps.ActiveMonitor = network.FakeMacFixed
	case ActiveMonitorSpoofable:
		caps.ActiveMonitor = network.FakeMacSpoofable
	}

	return caps
}

func (r *radio) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.closeLocked()
}

func (r *radio) closeLocked() error {
	if r.closed.Swap(true) {
		return nil
	}

	var err error
	if r.drv != nil {
		err = r.drv.Close()
	}
	if r.intf != nil {
		r.intf.Close()
	}
	if r.cfg != nil {
		r.cfg.Close()
	}
	if r.dev != nil {
		r.dev.Close()
	}
	if r.ctx != nil {
		r.ctx.Close()
	}

	r.opened, r.prepared = false, false
	r.drv, r.intf, r.cfg, r.dev, r.ctx, r.usb = nil, nil, nil, nil, nil, nil
	return err
}

// Info exposes the static description of the radio, for diagnostics.
func (r *radio) Info() Info { return r.info }

var _ network.Radio = (*radio)(nil)

// ChannelFreq is the 2.4GHz channel to frequency mapping the chip drivers use.
func ChannelFreq(channel int) int {
	switch {
	case channel == 14:
		return 2484
	case channel >= 1 && channel <= 13:
		return 2412 + (channel-1)*5
	case channel >= 36 && channel <= 177:
		return 5000 + channel*5
	default:
		return 0
	}
}
