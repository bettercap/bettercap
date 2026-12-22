package usr

import (
	"github.com/google/gousb"
	"testing"
)

func TestWLANInterface(t *testing.T) {
	vendor := Device{InterfaceClass: gousb.ClassVendorSpec}
	bulk := map[gousb.EndpointAddress]gousb.EndpointDesc{0x81: {TransferType: gousb.TransferTypeBulk}}
	bluetooth := gousb.InterfaceDesc{Number: 0, AltSettings: []gousb.InterfaceSetting{{Class: 0xe0, Endpoints: bulk}}}
	wlan := gousb.InterfaceDesc{Number: 2, AltSettings: []gousb.InterfaceSetting{{Class: gousb.ClassVendorSpec}, {Alternate: 1, Class: gousb.ClassVendorSpec, Endpoints: bulk}}}
	for _, tc := range []struct {
		device      Device
		ifaces      []gousb.InterfaceDesc
		number, alt int
		wantErr     bool
	}{
		{vendor, []gousb.InterfaceDesc{bluetooth, wlan}, 2, 1, false},
		{vendor, []gousb.InterfaceDesc{{Number: 0, AltSettings: []gousb.InterfaceSetting{{Class: gousb.ClassVendorSpec, Endpoints: bulk}}}}, 0, 0, false},
		{vendor, []gousb.InterfaceDesc{bluetooth}, 0, 0, true},
		{Device{}, []gousb.InterfaceDesc{bluetooth, wlan}, 0, 0, false},
	} {
		n, a, err := tc.device.wlanInterface(gousb.ConfigDesc{Interfaces: tc.ifaces})
		if (err != nil) != tc.wantErr || n != tc.number || a != tc.alt {
			t.Errorf("interface = %d/%d, %v", n, a, err)
		}
	}
}
