package usr

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	byID     bool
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

	// life is the context handed to the driver. Most drivers keep it for
	// their receiver, so it lives until Close and never carries a deadline.
	life context.Context
	stop context.CancelCauseFunc
	// busy is open while a bring-up step that overran is still inside the
	// driver, which must not be closed or released underneath it.
	busy <-chan struct{}
}

// Bring-up and teardown limits. A wedged adapter must not hold the wifi module
// lifecycle lock forever: past these the radio gives the device up.
var (
	prepareLimit = 30 * time.Second
	openLimit    = 60 * time.Second
	// overrunGrace is how long a step gets to notice its cancelled context.
	overrunGrace = 2 * time.Second
	// closeGrace is when a slow Close gets its context cancelled, closeLimit
	// when the radio stops waiting for it.
	closeGrace = 5 * time.Second
	closeLimit = 10 * time.Second
)

// guard runs one driver bring-up step under a watchdog. The step cannot simply
// get a deadline: drivers derive their receiver context from the one passed to
// Open, so it has to outlive a successful return. Instead the context is
// cancelled only when the step overruns limit. A step that ignores even that is
// abandoned: busy is then non-nil and is closed once the step finally returns.
func guard(ctx context.Context, stop context.CancelCauseFunc, what string, limit time.Duration, step func(context.Context) error) (busy <-chan struct{}, err error) {
	var result error
	done := make(chan struct{})
	go func() {
		defer close(done)
		result = step(ctx)
	}()

	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-done:
		return nil, result
	case <-timer.C:
	}

	overrun := fmt.Errorf("usb: %s did not finish within %s, unplug and replug the adapter", what, limit)
	stop(overrun)
	grace := time.NewTimer(overrunGrace)
	defer grace.Stop()
	select {
	case <-done:
		// Not wrapped: an overrun is final, whatever the step reports.
		if result != nil {
			return nil, fmt.Errorf("%w (%v)", overrun, result)
		}
		return nil, overrun
	case <-grace.C:
		return done, overrun
	}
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
		byID:    strings.HasPrefix(spec, "usb:"),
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
	selected, err := r.selectAttached(attachedRadios(ctx))
	if err != nil {
		ctx.Close()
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
	life, stop := context.WithCancelCause(context.Background())
	var busy <-chan struct{}
	prepare := func() error {
		usb := claim.USB
		var err error
		busy, err = guard(life, stop, "identifying the adapter", prepareLimit, func(ctx context.Context) error {
			return drv.Prepare(ctx, usb, func(f float64, msg string) {
				network.Debug("usb: %s (%.0f%%)", msg, f*100)
			})
		})
		return err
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
		stop(err)
		release := func() {
			if claim != nil {
				claim.close()
			}
			ctx.Close()
		}
		if busy != nil {
			// The driver is still using the device: release it when it lets go.
			go func() { <-busy; release() }()
		} else {
			release()
		}
		return err
	}
	r.life, r.stop, r.busy = life, stop, nil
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

func (r *radio) SetChannel(channel int) error { return r.setChannel(channel, false) }

// HopChannel tunes for one stop of a channel sweep, which lets a driver skip
// the per-channel calibration it runs before dwelling on a channel.
func (r *radio) HopChannel(channel int) error { return r.setChannel(channel, true) }

func (r *radio) setChannel(channel int, scan bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.drv == nil {
		return errors.New("usb: radio not prepared")
	}

	if err := r.drv.SetChannel(channel, scan); err != nil {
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

func (r *radio) SetRegion(region string) error {
	return fmt.Errorf("usb: programming regulatory region %q: %w", region, errors.ErrUnsupported)
}

func (r *radio) Open() (network.Handle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.prepared {
		return nil, errors.New("usb: radio not prepared")
	}
	if r.opened {
		return nil, errors.New("usb: radio already open")
	}

	if r.life == nil {
		r.life, r.stop = context.WithCancelCause(context.Background())
	}
	busy, err := guard(r.life, r.stop, "starting "+r.nameLocked(), openLimit, r.drv.Open)
	if err != nil {
		r.busy = busy
		return nil, errors.Join(err, r.closeLocked())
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

// closeLocked stops the driver and releases the USB device. Neither may hang
// the caller: teardown runs on its own goroutine, which always finishes the
// release, while the radio waits for it no longer than closeLimit.
func (r *radio) closeLocked() error {
	if r.closed.Swap(true) {
		return nil
	}

	name := r.nameLocked()
	drv, intf, cfg, dev, ctx := r.drv, r.intf, r.cfg, r.dev, r.ctx
	stop, busy := r.stop, r.busy
	r.opened, r.prepared = false, false
	r.channel, r.probeSeq = 0, 0
	r.drv, r.intf, r.cfg, r.dev, r.ctx, r.usb = nil, nil, nil, nil, nil, nil
	r.life, r.stop, r.busy = nil, nil, nil
	if stop == nil {
		stop = func(error) {}
	}

	stuck := fmt.Errorf("%s: the driver is not responding, the adapter stays claimed until it is unplugged", name)
	done := make(chan error, 1)
	go func() {
		if busy != nil {
			<-busy
		}
		var err error
		if drv != nil {
			// Shutdown sequences still need the context, so it is only
			// cancelled early when Close itself is slow.
			nudge := time.AfterFunc(closeGrace, func() { stop(stuck) })
			err = drv.Close()
			nudge.Stop()
		}
		stop(nil)
		if intf != nil {
			intf.Close()
		}
		if cfg != nil {
			cfg.Close()
		}
		if dev != nil {
			dev.Close()
		}
		if ctx != nil {
			ctx.Close()
		}
		done <- err
	}()

	if busy != nil {
		select {
		case <-busy:
		default:
			// An abandoned bring-up step already used up its limit.
			return stuck
		}
	}
	timer := time.NewTimer(closeLimit)
	defer timer.Stop()
	select {
	case err := <-done:
		return err
	case <-timer.C:
		return stuck
	}
}

// Info exposes the static description of the radio, for diagnostics.
func (r *radio) Info() Info { return r.info }

var _ network.Radio = (*radio)(nil)
var _ network.ChannelHopper = (*radio)(nil)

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
