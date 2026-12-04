//go:build linux
// +build linux

package ble

import (
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

// blePowerOnTimeout is how long to wait for the adapter to power on.
var blePowerOnTimeout = 5 * time.Second

// bleAdapter returns the adapter to use: with BlueZ every adapter is a device
// of its own, the default one being the first.
func bleAdapter(id int) (*bluetooth.Adapter, error) {
	if id < 0 {
		return bluetooth.DefaultAdapter, nil
	}
	return bluetooth.NewAdapter(fmt.Sprintf("hci%d", id)), nil
}

// blePowerOn powers the adapter on if it is off, since BlueZ does not do it
// when a discovery is started.
func blePowerOn(id int) error {
	if id < 0 {
		id = 0
	}

	bus, err := dbus.SystemBus()
	if err != nil {
		return err
	}

	adapter := bus.Object("org.bluez", dbus.ObjectPath(fmt.Sprintf("/org/bluez/hci%d", id)))
	if powered, err := adapter.GetProperty("org.bluez.Adapter1.Powered"); err != nil {
		return err
	} else if powered.Value().(bool) {
		return nil
	}

	if err := adapter.SetProperty("org.bluez.Adapter1.Powered", true); err != nil {
		return err
	}

	// powering on is asynchronous, wait for the adapter to report it
	deadline := time.Now().Add(blePowerOnTimeout)
	for time.Now().Before(deadline) {
		if powered, err := adapter.GetProperty("org.bluez.Adapter1.Powered"); err == nil && powered.Value().(bool) {
			return nil
		}
		time.Sleep(bleScanRetryInterval)
	}

	return fmt.Errorf("adapter hci%d did not power on within %s", id, blePowerOnTimeout)
}
