//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package network

import (
	"testing"

	"github.com/evilsocket/islazy/data"
	"tinygo.org/x/bluetooth"
)

// bleTestPayload is an advertisement payload that can be built without an adapter.
type bleTestPayload struct {
	name string
}

func (p *bleTestPayload) LocalName() string                                      { return p.name }
func (p *bleTestPayload) HasServiceUUID(bluetooth.UUID) bool                     { return false }
func (p *bleTestPayload) ServiceUUIDs() []bluetooth.UUID                         { return nil }
func (p *bleTestPayload) Bytes() []byte                                          { return nil }
func (p *bleTestPayload) ManufacturerData() []bluetooth.ManufacturerDataElement  { return nil }
func (p *bleTestPayload) ServiceData() []bluetooth.ServiceDataElement            { return nil }

func bleTestScanResult(name string, rssi int16) bluetooth.ScanResult {
	return bluetooth.ScanResult{
		RSSI:                 rssi,
		AdvertisementPayload: &bleTestPayload{name: name},
	}
}

func TestBLEAddIfNewRefreshesScanData(t *testing.T) {
	aliases, err := data.NewUnsortedKV("", 0)
	if err != nil {
		t.Fatalf("Failed to create aliases store: %v", err)
	}

	ble := NewBLE(aliases, nil, nil)
	const mac = "AA:BB:CC:DD:EE:FF"

	if dev := ble.AddIfNew(mac, bleTestScanResult("first", -50)); dev != nil {
		t.Fatalf("Expected nil for a new device, got %v", dev)
	}

	dev, found := ble.Get(mac)
	if !found {
		t.Fatalf("Device %s was not stored", mac)
	}
	if dev.RSSI != -50 {
		t.Errorf("Expected RSSI -50, got %d", dev.RSSI)
	}

	if updated := ble.AddIfNew(mac, bleTestScanResult("second", -40)); updated != dev {
		t.Errorf("Expected the existing device %p, got %p", dev, updated)
	}
	if dev.RSSI != -40 {
		t.Errorf("Expected RSSI -40, got %d", dev.RSSI)
	}
	if dev.Name != "second" {
		t.Errorf("Expected name to be refreshed to 'second', got %q", dev.Name)
	}
}
