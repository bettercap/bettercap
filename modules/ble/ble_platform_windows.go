//go:build windows
// +build windows

package ble

import "tinygo.org/x/bluetooth"

// bleAdapter returns the adapter to use. Windows has a single adapter managed
// by the operating system, so the configured id is ignored.
func bleAdapter(id int) (*bluetooth.Adapter, error) {
	return bluetooth.DefaultAdapter, nil
}

// blePowerOn initializes the WinRT apartment, which is required before any
// WinRT call and does not happen on its own.
func blePowerOn(id int) error {
	return bluetooth.DefaultAdapter.Enable()
}
