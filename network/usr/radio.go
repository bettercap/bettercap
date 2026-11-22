package usr

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/gousb"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"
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
	channel  int
	probeSeq uint16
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
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.nameLocked()
}

func (r *radio) nameLocked() string {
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

	ctx, err := NewUSBContext()
	if err != nil {
		return err
	}
	found, scanErr := attachedRadios(ctx)
	if len(found) == 0 {
		ctx.Close()
		if errors.Is(scanErr, errNoAttachedRadios) {
			return fmt.Errorf("%w (%s)", ErrNotSupported, scanErr)
		}
		return scanErr
	}
	selected, err := r.selectAttached(found)
	if err != nil {
		ctx.Close()
		if scanErr != nil {
			return scanErr
		}
		return err
	}
	// Open only the advertised device. An inaccessible device earlier in the
	// list must not shift subsequent usbN selectors.
	devices, err := ctx.OpenDevices(selected.matches)
	if len(devices) == 0 {
		ctx.Close()
		if err != nil {
			return fmt.Errorf("usb%d (%04x:%04x): open: %w", selected.Index, selected.VID, selected.PID, err)
		}
		return fmt.Errorf("usb%d (%04x:%04x) disconnected before it could be opened", selected.Index, selected.VID, selected.PID)
	}
	r.index = selected.Index
	profile, ok := lookupAttached(devices[0].Desc)
	if !ok || profile.Info.Name != selected.Name {
		devices[0].Close()
		ctx.Close()
		return fmt.Errorf("usb%d USB layout changed before the interface was claimed", selected.Index)
	}
	claim, err := claimUSB(devices[0], profile)
	if err != nil {
		ctx.Close()
		return err
	}
	drv := profile.New()
	prepare := func() error {
		return drv.Prepare(context.Background(), claim.USB, func(f float64, msg string) {
			network.Debug("usb: %s (%.0f%%)", msg, f*100)
		})
	}
	err = prepare()
	if profile.Info.Reenumerates && errors.Is(err, ErrUSBRestart) {
		original := claim.Dev.Desc
		restart, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		for errors.Is(err, ErrUSBRestart) {
			claim.close()
			claim, err = reclaimUSB(restart, ctx, profile, original)
			if err != nil {
				break
			}
			err = prepare()
		}
	}
	if err != nil {
		if claim != nil {
			claim.close()
		}
		ctx.Close()
		return err
	}
	r.ctx = ctx
	r.dev, r.cfg, r.intf, r.usb = claim.Dev, claim.cfg, claim.Intf, claim.USB
	r.drv = drv
	r.info = profile.Info

	mac := drv.MAC()
	r.ep = network.NewEndpointNoResolve(network.MonitorModeAddress, mac.String(), r.nameLocked(), 0)
	r.prepared = true
	r.closed.Store(false)

	return nil
}

// Channels returns the supported frequencies in MHz, matching the kernel backend.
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
	r.channel = channel

	// The status bar reads the channel from this package level map, which
	// the kernel backend fills in SetInterfaceChannel. A userland radio has
	// to do it itself or bettercap displays "ch. -1".
	network.SetInterfaceCurrentChannel(r.nameLocked(), channel)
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
	return 0, fmt.Errorf("usb: TX counters: %w", errors.ErrUnsupported)
}

// SendDiagnosticProbe asks a capable driver to send one factory-address probe request.
func (r *radio) SendDiagnosticProbe() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.opened {
		return errors.New("usb: radio is closed")
	}
	if r.info.ReceiveOnly {
		return fmt.Errorf("usb: receive-only radio: %w", errors.ErrUnsupported)
	}
	if d, ok := r.drv.(interface{ SendDiagnosticProbe() error }); ok {
		return d.SendDiagnosticProbe()
	}
	if r.info.ProbeRequestsOnly {
		return errors.New("usb: diagnostic probe is unavailable")
	}
	if r.channel == 0 {
		return errors.New("usb: select a channel before sending a diagnostic probe")
	}
	err, data := packets.NewDot11ProbeRequest(r.drv.MAC(), r.probeSeq, "bettercap-tx-test", r.channel)
	if err != nil {
		return err
	}
	mpdu, err := stripRadiotap(data)
	if err != nil {
		return err
	}
	if err := r.drv.InjectFrame(mpdu); err != nil {
		return err
	}
	r.probeSeq = (r.probeSeq + 1) & 0xfff
	return nil
}

func (r *radio) TxPower() (TxPowerInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return TxPowerInfo{}, errors.New("usb: radio not prepared")
	}
	if d, ok := r.drv.(TxPowerController); ok {
		return d.TxPower()
	}
	return TxPowerInfo{}, fmt.Errorf("usb: TX power control: %w", errors.ErrUnsupported)
}

func (r *radio) SetTxPower(txpower int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return errors.New("usb: radio not prepared")
	}
	if d, ok := r.drv.(TxPowerController); ok {
		return d.SetTxPower(txpower)
	}
	return fmt.Errorf("usb: TX power control: %w", errors.ErrUnsupported)
}

func (r *radio) SetTxPowerAuto() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return errors.New("usb: radio not prepared")
	}
	if d, ok := r.drv.(TxPowerController); ok {
		return d.SetTxPowerAuto()
	}
	return fmt.Errorf("usb: TX power control: %w", errors.ErrUnsupported)
}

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
		Inject:        !r.info.ProbeRequestsOnly && !r.info.ReceiveOnly,
		Hop:           true,
		SpoofMAC:      !r.info.ProbeRequestsOnly && !r.info.ReceiveOnly,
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
	r.channel, r.probeSeq = 0, 0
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
