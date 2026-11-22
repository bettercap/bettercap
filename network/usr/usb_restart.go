package usr

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"time"

	"github.com/google/gousb"
)

// ErrUSBRestart asks the radio to release the boot ROM and repeat Prepare on
// the same adapter after its firmware has enumerated. Keep the driver instance.
var ErrUSBRestart = errors.New("USB firmware is restarting")

// SameUSBPort matches a re-enumerated adapter to the selected physical port.
// Without a topology path, only the original bus address is identifiable.
func SameUSBPort(original, next *gousb.DeviceDesc) bool {
	if next.Bus != original.Bus || next.Vendor != original.Vendor || next.Product != original.Product {
		return false
	}
	if len(original.Path) == 0 {
		return next.Address == original.Address
	}
	return slices.Equal(original.Path, next.Path)
}

type claimedUSB struct {
	*USB
	cfg *gousb.Config
}

// OpenWLANConfig selects the configuration on a freshly opened device. Enabling
// auto-detach before Config would detach every kernel driver on composite devices.
func OpenWLANConfig(dev *gousb.Device) (*gousb.Config, error) {
	dev.ControlTimeout = time.Second
	return selectWLANConfig(dev, runtime.GOOS == "linux")
}

type configDevice interface {
	Config(int) (*gousb.Config, error)
	SetAutoDetach(bool) error
}

func selectWLANConfig(dev configDevice, autoDetach bool) (*gousb.Config, error) {
	cfg, err := dev.Config(1)
	if err != nil {
		first := err
		if cfg, err = dev.Config(0); err != nil {
			return nil, fmt.Errorf("usb: could not select configuration (config 1: %v): %w", first, err)
		}
	}
	if autoDetach {
		if err := dev.SetAutoDetach(true); err != nil {
			cfg.Close()
			return nil, err
		}
	}
	return cfg, nil
}

// claimUSB takes ownership of dev, including cleanup on a failed claim.
func claimUSB(dev *gousb.Device, profile Device) (*claimedUSB, error) {
	cfg, err := OpenWLANConfig(dev)
	if err != nil {
		dev.Close()
		return nil, err
	}
	intf, err := profile.ClaimWLANInterface(cfg)
	if err != nil {
		cfg.Close()
		dev.Close()
		return nil, fmt.Errorf("usb: could not claim wireless interface: %w", err)
	}
	return &claimedUSB{USB: NewUSB(dev, intf), cfg: cfg}, nil
}

func (u *claimedUSB) close() {
	u.Intf.Close()
	u.cfg.Close()
	u.Dev.Close()
}

func reclaimUSB(ctx context.Context, usb *gousb.Context, profile Device, original *gousb.DeviceDesc) (*claimedUSB, error) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	var last error
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("usb: waiting for %04x:%04x on bus %d port %v: %w", uint16(original.Vendor), uint16(original.Product), original.Bus, original.Path, errors.Join(ctx.Err(), last))
		case <-tick.C:
			devices, err := usb.OpenDevices(func(d *gousb.DeviceDesc) bool { return SameUSBPort(original, d) })
			if len(devices) > 1 {
				for _, dev := range devices {
					dev.Close()
				}
				return nil, errors.New("usb: multiple devices matched the restarting adapter")
			}
			if len(devices) == 1 {
				var claim *claimedUSB
				claim, err = claimUSB(devices[0], profile)
				if err == nil {
					return claim, nil
				}
			}
			if err != nil {
				if !errors.Is(err, gousb.ErrorNoDevice) && !errors.Is(err, gousb.ErrorBusy) {
					return nil, err
				}
				last = err
			}
		}
	}
}
