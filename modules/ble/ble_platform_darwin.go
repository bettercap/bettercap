//go:build darwin
// +build darwin

package ble

import (
	"tinygo.org/x/bluetooth"
)

// bleAdapter returns the adapter to use: CoreBluetooth exposes a single
// adapter for the whole system, so the device index is ignored.
func bleAdapter(id int) (*bluetooth.Adapter, error) {
	return bluetooth.DefaultAdapter, nil
}

// blePowerOn does nothing, since CoreBluetooth powers its adapter on when the
// central manager is enabled.
func blePowerOn(id int) error {
	return nil
}
