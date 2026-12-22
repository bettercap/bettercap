package network

import (
	"fmt"
	"strconv"
	"strings"
)

// FakeMacSupport describes how well a radio can pretend to be another MAC
// address at the hardware level, i.e. whether the chip's own hardware will ACK
// frames sent with that address and retry until ACKed.
//
// This is the difference between "I sent a deauth frame" and "the client
// received and processed a deauth frame": without hardware ACK/retry the
// injection is fire and forget on a contention prone medium.
type FakeMacSupport int

const (
	FakeMacUnimplemented FakeMacSupport = iota // not known / not ported
	FakeMacNone                                // silicon genuinely cannot
	FakeMacFixed                               // only the card's own MAC is ACKed
	FakeMacSpoofable                           // an arbitrary forged MAC is ACKed
)

func (f FakeMacSupport) String() string {
	switch f {
	case FakeMacNone:
		return "none"
	case FakeMacFixed:
		return "fixed"
	case FakeMacSpoofable:
		return "spoofable"
	default:
		return "unimplemented"
	}
}

// Caps is what a radio can actually do. The wifi module uses it to refuse a
// command with a clear error instead of failing per packet at runtime (which
// is what happens today on macOS, where injection is simply not available).
type Caps struct {
	// Inject is true if the radio can transmit raw 802.11 frames.
	Inject bool
	// Hop is true if the radio can be tuned to a different channel at runtime.
	Hop bool
	// SpoofMAC is true if frames can be sent with an arbitrary source MAC
	// accepted by the medium (see FakeMacSupport for the hardware ACK nuance).
	SpoofMAC bool
	// ActiveMonitor tells whether the hardware can ACK a forged MAC.
	ActiveMonitor FakeMacSupport
}

func (c Caps) String() string {
	return fmt.Sprintf("inject:%v hop:%v spoof:%v active-monitor:%s",
		c.Inject, c.Hop, c.SpoofMAC, c.ActiveMonitor)
}

// Radio is a source of 802.11 frames plus the knobs needed to drive it. Two
// implementations exist: the kernel/libpcap one (any interface the OS exposes,
// what bettercap has always used) and the userland USB one (a chip driven
// directly, no OS WiFi stack involved).
//
// Everything the wifi module used to call as free functions in this package
// goes through this interface, which is the whole point: adding a radio backend
// does not touch discovery, handshakes, state, events, REST or caplets.
type Radio interface {
	// Name is how the radio is addressed (an OS interface name, or a usb spec).
	Name() string
	// Prepare acquires the radio and learns its identity (for a userland
	// device this means claiming the USB interface and reading the ROM), so
	// that Endpoint() is valid before Open() brings it in monitor mode.
	Prepare() error
	// Endpoint describes the radio to the rest of the session.
	Endpoint() *Endpoint
	// Channels returns the frequencies this radio can tune to, in MHz.
	Channels() ([]int, error)
	// SetChannel tunes the radio to a 802.11 channel number.
	SetChannel(channel int) error
	// SetTxPower sets the TX power in dBm, best effort.
	SetTxPower(txpower int) error
	SetTxPowerAuto() error
	// SetRegion applies a regulatory region, best effort.
	SetRegion(region string) error
	// Open brings the radio in monitor mode and returns its packet handle.
	Open() (Handle, error)
	// Healthy reports whether the radio is still usable (card still plugged,
	// interface still present), used to stop modules on hardware loss.
	Healthy() bool
	// Caps reports what this radio can do.
	Caps() Caps
	// Close releases the radio.
	Close() error
}

// ChannelHopper is implemented by radios with a lighter tuning path for the
// brief visits of a channel sweep. SetChannel stays the full path, used when
// the radio is going to dwell on a channel or transmit on it.
type ChannelHopper interface {
	HopChannel(channel int) error
}

// RadioFactory builds a Radio out of an interface specification. Factories are
// registered by optional backends (see network/usr) so that this package does
// not need to import them, which would be an import cycle.
type RadioFactory func(spec string) (Radio, bool, error)

var radioFactories []RadioFactory

// RegisterRadioFactory adds a backend. It is meant to be called from init() in
// a backend package, and is not safe to call concurrently with NewRadio.
func RegisterRadioFactory(f RadioFactory) {
	radioFactories = append(radioFactories, f)
}

// IsUserlandSpec reports whether spec addresses a userland radio rather than
// an OS network interface. Accepted forms: "usb", "usbN" (N digits) and
// "usb:VID:PID". Whether the spec is *valid* is decided by ParseUserlandSpec.
func IsUserlandSpec(spec string) bool {
	if !strings.HasPrefix(spec, "usb") {
		return false
	}

	rest := strings.TrimPrefix(spec, "usb")
	if rest == "" || strings.HasPrefix(rest, ":") {
		return true
	}

	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}

// NewRadio resolves an interface specification (an OS interface name, or a
// usb spec such as "usb0" / "usb:148f:3070") to a Radio.
func NewRadio(spec string) (Radio, error) {
	for _, f := range radioFactories {
		if radio, ok, err := f(spec); err != nil {
			return nil, err
		} else if ok {
			return radio, nil
		}
	}

	if IsUserlandSpec(spec) {
		return nil, fmt.Errorf("no userland radio backend supports %q: no driver is registered for that device", spec)
	}

	return newKernelRadio(spec)
}

// KernelCanInject reports whether the OS wireless stack exposes raw frame
// injection through libpcap on this platform. It is false on macOS (#448),
// where only a userland radio can transmit.
func KernelCanInject() bool { return kernelCanInject }

// NormalizeUserlandSpec turns the accepted userland spellings into a stable
// name for display, e.g. "usb", "usb0", "usb1", "usb:148f:3070".
func NormalizeUserlandSpec(spec string) string {
	if spec == "usb" {
		return "usb0"
	}
	return spec
}

// ParseUserlandSpec returns the device index and the optional VID:PID filter
// for a userland spec.
func ParseUserlandSpec(spec string) (index int, vid, pid uint16, err error) {
	index = 0
	rest := strings.TrimPrefix(spec, "usb")
	if rest == spec { // not a usb spec
		return 0, 0, 0, fmt.Errorf("%q is not a userland radio spec", spec)
	}

	if rest == "" {
		return 0, 0, 0, nil
	}

	if strings.HasPrefix(rest, ":") {
		v, p, ok := strings.Cut(rest[1:], ":")
		vid, ve := strconv.ParseUint(v, 16, 16)
		pid, pe := strconv.ParseUint(p, 16, 16)
		if !ok || len(v) != 4 || len(p) != 4 || ve != nil || pe != nil || vid == 0 {
			return 0, 0, 0, fmt.Errorf("invalid usb spec %q, expected usb:VID:PID", spec)
		}
		return 0, uint16(vid), uint16(pid), nil
	}

	n, err := strconv.ParseUint(rest, 10, strconv.IntSize-1)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid usb spec %q, expected usb[<index>] or usb:VID:PID", spec)
	}
	return int(n), 0, 0, nil
}
