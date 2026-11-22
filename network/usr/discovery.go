package usr

import (
	"errors"
	"fmt"
	"sort"

	"github.com/google/gousb"
)

// AttachedRadio identifies one connected, supported device using its USB descriptor.
type AttachedRadio struct {
	Index        int
	Bus, Address int
	VID, PID     uint16
	Name         string
}

var errNoAttachedRadios = errors.New("no supported USB Wi-Fi adapters are connected")

type usbEnumerator interface {
	OpenDevices(func(*gousb.DeviceDesc) bool) ([]*gousb.Device, error)
}

// AttachedRadios lists the devices selectable through wifi.interface. Reading
// descriptors works while a kernel driver or another process owns the interface.
func AttachedRadios() ([]AttachedRadio, error) {
	ctx, err := NewUSBContext()
	if err != nil {
		return nil, err
	}
	defer ctx.Close()
	return attachedRadios(ctx)
}

// NewUSBContext opens a libusb context for radio discovery or bring-up tools.
// gousb reports libusb_init errors by panicking in its public constructor.
func NewUSBContext() (ctx *gousb.Context, err error) {
	defer func() {
		if p := recover(); p != nil {
			if usbErr, ok := p.(gousb.Error); ok {
				err = fmt.Errorf("usb: initialize libusb: %w", usbErr)
				return
			}
			panic(p)
		}
	}()
	return gousb.NewContext(), nil
}

func attachedRadios(ctx usbEnumerator) ([]AttachedRadio, error) {
	var found []AttachedRadio
	_, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		vid, pid := uint16(desc.Vendor), uint16(desc.Product)
		if profile, ok := lookupAttached(desc); ok {
			found = append(found, AttachedRadio{
				Bus: desc.Bus, Address: desc.Address,
				VID: vid, PID: pid, Name: profile.Info.Name,
			})
		}
		return false // Inspect descriptors only, including devices we recognize.
	})
	sort.Slice(found, func(i, j int) bool {
		if found[i].Bus != found[j].Bus {
			return found[i].Bus < found[j].Bus
		}
		return found[i].Address < found[j].Address
	})
	for i := range found {
		found[i].Index = i
	}
	if err != nil {
		return found, fmt.Errorf("usb: could not enumerate all USB devices: %w", err)
	}
	if len(found) == 0 {
		return nil, errNoAttachedRadios
	}
	return found, nil
}

func (r *radio) selectAttached(devices []AttachedRadio, scanErr error) (AttachedRadio, error) {
	if errors.Is(scanErr, errNoAttachedRadios) {
		return AttachedRadio{}, fmt.Errorf("%w (%s)", ErrNotSupported, scanErr)
	}
	if scanErr != nil && !r.byID {
		return AttachedRadio{}, scanErr
	}
	if r.byID {
		for _, d := range devices {
			if d.VID == r.filtVID && d.PID == r.filtPID {
				return d, nil
			}
		}
		if scanErr != nil {
			return AttachedRadio{}, scanErr
		}
		return AttachedRadio{}, fmt.Errorf("%w: no connected match for %s", ErrNotSupported, r.spec)
	}
	if r.index < 0 || r.index >= len(devices) {
		return AttachedRadio{}, fmt.Errorf("usb%d: only %d supported device(s) found", r.index, len(devices))
	}
	return devices[r.index], nil
}

func (d AttachedRadio) matches(desc *gousb.DeviceDesc) bool {
	return d.Bus == desc.Bus && d.Address == desc.Address && d.VID == uint16(desc.Vendor) && d.PID == uint16(desc.Product)
}

// For a shared VID:PID, only the actual USB configuration selects a driver.
func lookupAttached(desc *gousb.DeviceDesc) (Device, bool) {
	for _, p := range registry {
		if p.VID != uint16(desc.Vendor) || p.PID != uint16(desc.Product) {
			continue
		}
		if p.MatchInterface != nil {
			if _, _, err := p.wlanInterface(desc.Configs[1]); err != nil {
				continue
			}
		}
		if p.MatchConfig != nil {
			cfg, ok := desc.Configs[1]
			if !ok || !p.MatchConfig(cfg) {
				continue
			}
		}
		return p, true
	}
	return Device{}, false
}

// HasBulkEndpoint checks configuration descriptors without claiming an interface.
func HasBulkEndpoint(cfg gousb.ConfigDesc, address gousb.EndpointAddress) bool {
	for _, intf := range cfg.Interfaces {
		for _, alt := range intf.AltSettings {
			if ep, ok := alt.Endpoints[address]; ok && ep.TransferType == gousb.TransferTypeBulk {
				return true
			}
		}
	}
	return false
}
