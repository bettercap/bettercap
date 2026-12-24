package network

import (
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"
)

// Ugly, but gopacket folks are not exporting pcap errors, so ...
// ref. https://github.com/google/gopacket/blob/96986c90e3e5c7e01deed713ff8058e357c0c047/pcap/pcap.go#L281
const ErrIfaceNotUp = "Interface Not Up"

// kernelCaptureTimeout is how long a kernel capture blocks before returning:
// a forever block would make pcap_close(handle) hang waiting for it to expire
// while the wifi module is stopping.
const kernelCaptureTimeout = 500 * time.Millisecond

// kernelRadio is the historical bettercap radio: an interface the operating
// system already knows how to drive, captured through libpcap, with channel
// and monitor mode handled by the platform helpers (nl80211/iw on Linux).
// It is the default on Linux and the reference behaviour every other backend
// is expected to match.
type kernelRadio struct {
	name           string
	iface          *Endpoint
	captureTimeout time.Duration
}

// SetCaptureTimeout overrides the capture read timeout used by Open. A zero
// or negative value keeps the default (kernelCaptureTimeout). It lets callers
// that need snappy frame delivery (e.g. the raw bruteforce backend) ask for a
// shorter block than the default.
func (r *kernelRadio) SetCaptureTimeout(d time.Duration) { r.captureTimeout = d }

func newKernelRadio(name string) (Radio, error) {
	iface, err := FindInterface(name)
	if err != nil {
		return nil, fmt.Errorf("could not find interface %s: %v", name, err)
	} else if iface == nil {
		return nil, fmt.Errorf("could not find interface %s", name)
	}

	return newKernelRadioFromEndpoint(name, iface), nil
}

func newKernelRadioFromEndpoint(name string, iface *Endpoint) *kernelRadio {
	return &kernelRadio{name: name, iface: iface}
}

// Prepare is a no-op for the kernel radio: the interface already exists and
// its identity comes from the OS.
func (r *kernelRadio) Prepare() error { return nil }

func (r *kernelRadio) Name() string { return r.name }

func (r *kernelRadio) Endpoint() *Endpoint { return r.iface }

func (r *kernelRadio) Channels() ([]int, error) {
	return GetSupportedFrequencies(r.name)
}

func (r *kernelRadio) SetChannel(channel int) error {
	// already there (e.g. pinned by another virtual interface on the same
	// phy, as the raw bruteforce IBSS shadow / active monitor does): just
	// record it and skip the set.
	if GetInterfaceLiveChannel(r.name) == channel {
		SetInterfaceCurrentChannel(r.name, channel)
		return nil
	}

	err := SetInterfaceChannel(r.name, channel)
	if err != nil && runtime.GOOS != "darwin" && strings.Contains(err.Error(), "busy") {
		// a managed interface that is up holds the channel context and
		// refuses changes (EBUSY): take it down and retry, forcing monitor
		// mode as a last resort (see #819). Skipped on macOS: ForceMonitorMode
		// does nothing there, so this code would never bring the interface
		// back up.
		Debug("set channel %d on %s failed (%v), deactivating and retrying", channel, r.name, err)
		if DeactivateInterface(r.name) == nil {
			err = SetInterfaceChannel(r.name, channel)
		}
		if err != nil && ForceMonitorMode(r.name) == nil {
			err = SetInterfaceChannel(r.name, channel)
		}
	}
	return err
}

func (r *kernelRadio) SetTxPower(txpower int) error {
	return SetInterfaceTxPower(r.name, txpower)
}

func (r *kernelRadio) SetTxPowerAuto() error {
	return setInterfaceTxPower(r.name, nil)
}

func (r *kernelRadio) SetRegion(region string) error {
	return SetWiFiRegion(region)
}

// Open replicates what the wifi module used to do inline, unchanged: try a
// monitor mode capture, bring the interface up once if it is down, and force
// monitor mode through the platform helper if libpcap cannot do it itself
// (see #819).
func (r *kernelRadio) Open() (Handle, error) {
	opts := CAPTURE_DEFAULTS
	opts.Timeout = kernelCaptureTimeout
	if r.captureTimeout > 0 {
		opts.Timeout = r.captureTimeout
	}
	opts.Monitor = true

	for retry := 0; ; retry++ {
		handle, err := CaptureWithOptions(r.name, opts)
		if err == nil {
			return handle, nil
		}

		if retry == 0 && err.Error() == ErrIfaceNotUp {
			Debug("interface %s is down, bringing it up ...", r.name)
			if err := ActivateInterface(r.name); err != nil {
				return nil, err
			}
			continue
		}

		if !opts.Monitor {
			return nil, fmt.Errorf("error while activating handle: %s", err)
		}

		opts.Monitor = false
		if err := ForceMonitorMode(r.name); err != nil {
			return nil, err
		}
	}
}

// Healthy reports whether the interface backing this radio still exists,
// which is how the wifi module notices a disconnected USB/PCI card.
func (r *kernelRadio) Healthy() bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		Debug("error while enumerating interfaces: %s", err)
		return false
	}

	for _, iface := range ifaces {
		if r.iface.HwAddress == NormalizeMac(iface.HardwareAddr.String()) {
			return true
		}
	}

	return false
}

func (r *kernelRadio) Caps() Caps {
	if runtime.GOOS == "freebsd" || runtime.GOOS == "openbsd" {
		return Caps{}
	}
	return Caps{
		Inject:        kernelCanInject,
		Hop:           true,
		SpoofMAC:      kernelCanInject,
		ActiveMonitor: FakeMacFixed,
	}
}

func (r *kernelRadio) Close() error { return nil }
