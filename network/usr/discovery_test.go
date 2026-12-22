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

func TestCompositeWLANSelection(t *testing.T) {
	saved := registry
	t.Cleanup(func() { registry = saved })
	p := Device{VID: 0xf10f, PID: 1, InterfaceClass: gousb.ClassVendorSpec, MatchInterface: func(a gousb.InterfaceSetting) bool { return a.SubClass == 2 && a.Protocol == 0xff }}
	Register(p)
	bulk := map[gousb.EndpointAddress]gousb.EndpointDesc{0x84: {TransferType: gousb.TransferTypeBulk}}
	wrong := gousb.InterfaceDesc{Number: 0, AltSettings: []gousb.InterfaceSetting{{Class: gousb.ClassVendorSpec, SubClass: 1, Protocol: 0xff, Endpoints: bulk}}}
	wlan := gousb.InterfaceDesc{Number: 2, AltSettings: []gousb.InterfaceSetting{{Alternate: 1, Class: gousb.ClassVendorSpec, SubClass: 2, Protocol: 0xff, Endpoints: bulk}}}
	cfg := gousb.ConfigDesc{Interfaces: []gousb.InterfaceDesc{wrong}}
	desc := gousb.DeviceDesc{Vendor: 0xf10f, Product: 1, Configs: map[int]gousb.ConfigDesc{1: cfg}}
	if _, ok := lookupAttached(&desc); ok {
		t.Fatal("advertised an unrelated USB function")
	}
	cfg.Interfaces = append(cfg.Interfaces, wlan)
	desc.Configs[1] = cfg
	profile, ok := lookupAttached(&desc)
	if !ok {
		t.Fatal("missing WLAN interface")
	}
	if n, alt, err := profile.wlanInterface(cfg); err != nil || n != 2 || alt != 1 {
		t.Fatal(n, alt, err)
	}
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
		device, err := (&radio{index: i}).selectAttached(found, err)
		if err != nil || device.Index != i || !device.matches(&scan.descs[desc]) {
			t.Fatalf("usb%d selected %+v: %v", i, device, err)
		}
	}
	device, err := (&radio{byID: true, filtVID: 0x1234, filtPID: 0x5678}).selectAttached(found, err)
	if err != nil || device.Index != 1 || device.Name != "first family" {
		t.Fatalf("VID:PID selected %+v: %v", device, err)
	}
	if _, err := (&radio{index: 3}).selectAttached(found, err); err == nil {
		t.Fatal("unavailable index accepted")
	}
	if _, err := (&radio{byID: true, filtVID: 1, filtPID: 2}).selectAttached(found, err); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("unsupported VID:PID: %v", err)
	}
	scan.err = errors.New("unreadable descriptor")
	found, err = attachedRadios(scan)
	if _, selectErr := (&radio{index: 1}).selectAttached(found, err); !errors.Is(selectErr, scan.err) {
		t.Fatalf("partial scan accepted index: %v", selectErr)
	}
	if d, selectErr := (&radio{byID: true, filtVID: 0x1234, filtPID: 0x5678}).selectAttached(found, err); selectErr != nil || d.PID != 0x5678 {
		t.Fatalf("explicit ID on partial scan: %+v %v", d, selectErr)
	}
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

func TestSharedIDUsesBulkLayout(t *testing.T) {
	saved := registry
	t.Cleanup(func() { registry = saved })
	for _, family := range []struct {
		name     string
		mediaTek bool
	}{{"MT7612U", true}, {"RTL8822CU", false}} {
		Register(Device{VID: 0xf0f0, PID: 1, Info: Info{Name: family.name}, MatchConfig: func(cfg gousb.ConfigDesc) bool {
			return HasBulkEndpoint(cfg, 0x84) && HasBulkEndpoint(cfg, 0x85) == family.mediaTek
		}})
	}
	desc := func(address int, second bool) gousb.DeviceDesc {
		eps := map[gousb.EndpointAddress]gousb.EndpointDesc{0x84: {TransferType: gousb.TransferTypeBulk}}
		if second {
			eps[0x85] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
		}
		return gousb.DeviceDesc{Bus: 1, Address: address, Vendor: 0xf0f0, Product: 1, Configs: map[int]gousb.ConfigDesc{1: {Interfaces: []gousb.InterfaceDesc{{AltSettings: []gousb.InterfaceSetting{{Endpoints: eps}}}}}}}
	}
	scan := &descriptorScan{descs: []gousb.DeviceDesc{desc(3, true), desc(1, false), {Bus: 1, Address: 2, Vendor: 0xf0f0, Product: 1}}}
	devices, err := attachedRadios(scan)
	if err != nil || len(devices) != 2 || scan.opens != 0 || devices[0].Name != "RTL8822CU" || devices[1].Name != "MT7612U" || devices[1].Index != 1 {
		t.Fatal(devices, err)
	}
}
