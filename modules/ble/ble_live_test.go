//go:build blelive
// +build blelive

package ble

import (
	"runtime"
	"testing"
	"time"

	"tinygo.org/x/bluetooth"
)

// TestLivePowerOn checks that the adapter can be powered on through BlueZ.
func TestLivePowerOn(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("BlueZ only")
	}

	if err := blePowerOn(-1); err != nil {
		t.Fatalf("could not power on the adapter: %v", err)
	}
}

func liveScanResult(address string) bluetooth.ScanResult {
	var addr bluetooth.Address
	addr.Set(address)

	return bluetooth.ScanResult{
		Address:              addr,
		AdvertisementPayload: bleTestPayload{},
	}
}

// TestLiveScan exercises the real Bluetooth stack: it is opt-in because it
// needs a working adapter and, on macOS, the Bluetooth permission.
func TestLiveScan(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	if err := mod.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	time.Sleep(8 * time.Second)

	devices := s.BLE.Devices()
	t.Logf("discovered %d devices", len(devices))
	for i, dev := range devices {
		if i >= 8 {
			break
		}
		t.Logf("  %s rssi=%d name=%q vendor=%q services=%v manuf=%d",
			dev.Address, dev.RSSI, dev.Name, dev.Vendor, dev.AdvertisedServices, len(dev.ManufacturerData))
	}

	if len(devices) == 0 {
		t.Error("no devices discovered")
	}

	// the addresses reported by the stack must be usable to connect, without
	// actually connecting to anything
	for _, dev := range devices {
		if _, err := bleAddress(dev.Address); err != nil {
			t.Errorf("address %q of a discovered device is not usable: %v", dev.Address, err)
		}
	}

	if err := mod.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if mod.Running() {
		t.Error("module should not be running")
	}

	// the module must be restartable
	if err := mod.Start(); err != nil {
		t.Fatalf("restart failed: %v", err)
	}
	time.Sleep(2 * time.Second)
	if err := mod.Stop(); err != nil {
		t.Fatalf("second Stop failed: %v", err)
	}
}

// TestLiveEnumUnreachable checks that an enumeration of a device that does not
// exist fails cleanly instead of hanging.
func TestLiveEnumUnreachable(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	if err := mod.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer mod.Stop()

	address := "02:00:00:00:00:01"
	if runtime.GOOS == "darwin" {
		// macOS identifies devices by UUID
		address = "00000000-1111-2222-3333-444444444444"
	}

	dev := s.BLE.AddIfNew(liveScanResult(address))
	mod.enum.begin(dev)

	start := time.Now()
	mod.enumerate(dev, nil)
	elapsed := time.Since(start)

	t.Logf("enumeration of %s returned after %v", address, elapsed)

	if mod.enum.current() != nil {
		t.Error("the enumeration state was not reset")
	}
	if elapsed > time.Duration(mod.connTimeout+10)*time.Second {
		t.Errorf("the enumeration took too long: %v", elapsed)
	}
}
