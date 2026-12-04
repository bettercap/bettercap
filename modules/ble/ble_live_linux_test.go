//go:build blelive && linux
// +build blelive,linux

package ble

import "testing"

// TestLivePowerOn checks that the adapter can be autodetected and powered on
// through BlueZ.
func TestLivePowerOn(t *testing.T) {
	id, err := bleDeviceID(-1)
	if err != nil {
		t.Fatalf("could not autodetect an adapter: %v", err)
	}
	t.Logf("autodetected adapter hci%d", id)

	if err := blePowerOn(-1); err != nil {
		t.Fatalf("could not power on the adapter: %v", err)
	}
}
