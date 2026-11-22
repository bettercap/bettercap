package usr

import (
	"errors"
	"testing"

	"github.com/google/gousb"
)

type descriptorScan struct {
	descs []gousb.DeviceDesc
	err   error
	opens int
}

func (s *descriptorScan) OpenDevices(open func(*gousb.DeviceDesc) bool) ([]*gousb.Device, error) {
	for i := range s.descs {
		if open(&s.descs[i]) {
			s.opens++
		}
	}
	return nil, s.err
}

func TestAttachedRadiosAndSelectors(t *testing.T) {
	saved := registry
	t.Cleanup(func() { registry = saved })
	Register(Device{VID: 0x1234, PID: 0x5678, Info: Info{Name: "first family"}})
	Register(Device{VID: 0x1234, PID: 0x5679, Info: Info{Name: "other family"}})
	scan := &descriptorScan{descs: []gousb.DeviceDesc{
		{Bus: 2, Address: 7, Vendor: 0x1234, Product: 0x5678},
		{Bus: 1, Address: 6, Vendor: 0xffff, Product: 1},
		{Bus: 1, Address: 3, Vendor: 0x1234, Product: 0x5679},
		{Bus: 2, Address: 5, Vendor: 0x1234, Product: 0x5678},
	}}
	found, err := attachedRadios(scan)
	if err != nil || len(found) != 3 || scan.opens != 0 {
		t.Fatalf("found %v, attempted %d opens, err %v", found, scan.opens, err)
	}
	for i, desc := range []int{2, 3, 0} {
		device, err := (&radio{index: i}).selectAttached(found)
		if err != nil || device.Index != i || !device.matches(&scan.descs[desc]) {
			t.Fatalf("usb%d selected %+v: %v", i, device, err)
		}
	}
	device, err := (&radio{filtVID: 0x1234, filtPID: 0x5678}).selectAttached(found)
	if err != nil || device.Index != 1 || device.Name != "first family" {
		t.Fatalf("VID:PID selected %+v: %v", device, err)
	}
	if _, err := (&radio{index: 3}).selectAttached(found); err == nil {
		t.Fatal("unavailable index accepted")
	}
	if _, err := (&radio{filtVID: 1, filtPID: 2}).selectAttached(found); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("unsupported VID:PID: %v", err)
	}
	scan.err = errors.New("unreadable descriptor")
	found, err = attachedRadios(scan)
	if len(found) != 3 || !errors.Is(err, scan.err) {
		t.Fatalf("partial scan: %v %v", found, err)
	}
}

func TestNoAttachedRadio(t *testing.T) {
	scan := &descriptorScan{descs: []gousb.DeviceDesc{{Vendor: 0xfffe, Product: 0xfffe}}}
	if devices, err := attachedRadios(scan); len(devices) != 0 || !errors.Is(err, errNoAttachedRadios) {
		t.Fatalf("unmatched USB device: %v %v", devices, err)
	}
	scan.descs = nil
	if _, err := attachedRadios(scan); !errors.Is(err, errNoAttachedRadios) {
		t.Fatalf("empty USB bus: %v", err)
	}
	scan.err = errors.New("USB enumeration failed")
	if _, err := attachedRadios(scan); !errors.Is(err, scan.err) || errors.Is(err, errNoAttachedRadios) {
		t.Fatalf("scan failure: %v", err)
	}
}
