//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package network

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/evilsocket/islazy/data"
	"tinygo.org/x/bluetooth"
)

// bleTestPayload is an advertisement payload that can be built without an
// adapter.
type bleTestPayload struct {
	name      string
	services  []bluetooth.UUID
	manuf     []bluetooth.ManufacturerDataElement
	servicesD []bluetooth.ServiceDataElement
}

func (p *bleTestPayload) LocalName() string                    { return p.name }
func (p *bleTestPayload) HasServiceUUID(u bluetooth.UUID) bool { return false }
func (p *bleTestPayload) ServiceUUIDs() []bluetooth.UUID       { return p.services }
func (p *bleTestPayload) Bytes() []byte                        { return nil }
func (p *bleTestPayload) ManufacturerData() []bluetooth.ManufacturerDataElement {
	return p.manuf
}
func (p *bleTestPayload) ServiceData() []bluetooth.ServiceDataElement { return p.servicesD }

// bleTestScanResult builds a scan result for the zero address: tinygo.org/x/bluetooth
// parses addresses as MACs on Linux and as UUIDs on macOS, so tests derive the
// address of the device from the scan result instead of hardcoding one.
func bleTestScanResult(payload *bleTestPayload, rssi int16) bluetooth.ScanResult {
	return bluetooth.ScanResult{
		RSSI:                 rssi,
		AdvertisementPayload: payload,
	}
}

func newTestBLE(t *testing.T) *BLE {
	t.Helper()

	aliases, err := data.NewUnsortedKV("", 0)
	if err != nil {
		t.Fatalf("failed to create the aliases store: %v", err)
	}

	return NewBLE(aliases, nil, nil)
}

func TestBLEAddIfNewRefreshesScanData(t *testing.T) {
	ble := newTestBLE(t)

	result := bleTestScanResult(&bleTestPayload{name: "first"}, -50)
	dev := ble.AddIfNew(result)
	if dev == nil {
		t.Fatal("expected the new device to be returned")
	}

	found, ok := ble.Get(dev.Address)
	if !ok || found != dev {
		t.Fatalf("device %s was not stored", dev.Address)
	}
	if dev.RSSI != -50 {
		t.Errorf("expected RSSI -50, got %d", dev.RSSI)
	}
	if dev.Name != "first" {
		t.Errorf("expected name 'first', got %q", dev.Name)
	}

	if _, found := ble.Get(strings.ToUpper(dev.Address)); !found {
		t.Error("expected the address lookup to be case insensitive")
	}

	updated := ble.AddIfNew(bleTestScanResult(&bleTestPayload{name: "second"}, -40))
	if updated != dev {
		t.Errorf("expected the existing device %p, got %p", dev, updated)
	}
	if dev.RSSI != -40 {
		t.Errorf("expected RSSI -40, got %d", dev.RSSI)
	}
	if dev.Name != "second" {
		t.Errorf("expected the name to be refreshed to 'second', got %q", dev.Name)
	}
}

func TestBLEAddIfNewKeepsNameWhenNotAdvertised(t *testing.T) {
	ble := newTestBLE(t)

	dev := ble.AddIfNew(bleTestScanResult(&bleTestPayload{name: "named"}, -50))
	ble.AddIfNew(bleTestScanResult(&bleTestPayload{}, -50))

	if dev.Name != "named" {
		t.Errorf("expected the name to be preserved, got %q", dev.Name)
	}
}

func TestBLEAddIfNewStoresAdvertisementData(t *testing.T) {
	ble := newTestBLE(t)

	dev := ble.AddIfNew(bleTestScanResult(&bleTestPayload{
		name:     "device",
		services: []bluetooth.UUID{bluetooth.New16BitUUID(0x180f)},
		manuf: []bluetooth.ManufacturerDataElement{
			{CompanyID: 0x004c, Data: []byte{0x01, 0x02}},
		},
		servicesD: []bluetooth.ServiceDataElement{
			{UUID: bluetooth.New16BitUUID(0x180f), Data: []byte{0x64}},
		},
	}, -60))

	if len(dev.AdvertisedServices) != 1 || dev.AdvertisedServices[0] != "Battery Service" {
		t.Errorf("expected the Battery Service to be advertised, got %v", dev.AdvertisedServices)
	}

	if len(dev.ManufacturerData) != 1 {
		t.Fatalf("expected 1 manufacturer data entry, got %d", len(dev.ManufacturerData))
	}
	if data := dev.ManufacturerData[0]; data.CompanyID != 0x004c || data.Data != hex.EncodeToString([]byte{0x01, 0x02}) {
		t.Errorf("unexpected manufacturer data: %+v", data)
	}
	if dev.ManufacturerData[0].Company == "" {
		t.Error("expected the manufacturer company to be resolved")
	}

	if len(dev.ServiceData) != 1 {
		t.Fatalf("expected 1 service data entry, got %d", len(dev.ServiceData))
	}
	if dev.ServiceData[0].Name != "Battery Service" || dev.ServiceData[0].Data != "64" {
		t.Errorf("unexpected service data: %+v", dev.ServiceData[0])
	}

	// the company of the manufacturer data must win over the OUI, since the
	// address of a BLE device is often randomized
	if dev.Vendor == "" || dev.Vendor != dev.ManufacturerData[0].Company {
		t.Errorf("expected the vendor to be the manufacturer company, got %q", dev.Vendor)
	}
}

func TestBLEAddIfNewDoesNotAccumulateAdvertisementData(t *testing.T) {
	ble := newTestBLE(t)

	dev := ble.AddIfNew(bleTestScanResult(&bleTestPayload{
		manuf: []bluetooth.ManufacturerDataElement{
			{CompanyID: 0x004c, Data: []byte{0x01}},
			{CompanyID: 0x0006, Data: []byte{0x02}},
		},
	}, -60))
	ble.AddIfNew(bleTestScanResult(&bleTestPayload{
		manuf: []bluetooth.ManufacturerDataElement{
			{CompanyID: 0x0006, Data: []byte{0x03}},
		},
	}, -60))

	if len(dev.ManufacturerData) != 2 {
		t.Fatalf("expected 2 manufacturer data entries, got %d", len(dev.ManufacturerData))
	}
	for _, entry := range dev.ManufacturerData {
		if entry.CompanyID == 0x0006 && entry.Data != "03" {
			t.Errorf("expected the entry to be replaced, got %+v", entry)
		}
	}
}

func TestNormalizeBLEAddress(t *testing.T) {
	if got := NormalizeBLEAddress("AA:BB:CC:DD:EE:FF"); got != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected a lowercased MAC, got %q", got)
	}

	// macOS identifies peripherals by UUID, which must not be mangled as a MAC
	const uuid = "1a2b3c4d-5e6f-7089-90ab-cdef01234567"
	if got := NormalizeBLEAddress(uuid); got != uuid {
		t.Errorf("expected the UUID to be preserved, got %q", got)
	}
}

func TestNormalizeBLEUUID(t *testing.T) {
	const full = "0000180f-0000-1000-8000-00805f9b34fb"

	for _, short := range []string{"180f", "180F", "0000180f", full, " " + full} {
		if got := NormalizeBLEUUID(short); got != full {
			t.Errorf("expected %q to be normalized to %q, got %q", short, full, got)
		}
	}
}
