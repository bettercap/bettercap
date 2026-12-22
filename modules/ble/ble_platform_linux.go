//go:build linux
// +build linux

package ble

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

// blePowerOnTimeout is how long to wait for the adapter to power on.
var blePowerOnTimeout = 5 * time.Second

// bluezAdapterPrefix is the object path prefix of the BlueZ adapters, which are
// named /org/bluez/hciN.
const bluezAdapterPrefix = "/org/bluez/hci"

// adapterIndexes returns the indexes of the BlueZ adapters in the given managed
// objects, sorted.
func adapterIndexes(objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant) []int {
	indexes := make([]int, 0, len(objects))
	for path, interfaces := range objects {
		if _, found := interfaces["org.bluez.Adapter1"]; !found {
			continue
		}
		if idx, err := strconv.Atoi(strings.TrimPrefix(string(path), bluezAdapterPrefix)); err == nil {
			indexes = append(indexes, idx)
		}
	}

	sort.Ints(indexes)
	return indexes
}

// bleAdapters returns the indexes of the adapters known to BlueZ, sorted.
func bleAdapters(bus *dbus.Conn) ([]int, error) {
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant

	root := bus.Object("org.bluez", "/")
	if err := root.Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects); err != nil {
		return nil, err
	}

	return adapterIndexes(objects), nil
}

// bleDeviceID resolves the configured device id, autodetecting the first
// adapter available when it is negative.
func bleDeviceID(id int) (int, error) {
	if id >= 0 {
		return id, nil
	}

	bus, err := dbus.SystemBus()
	if err != nil {
		return -1, err
	}

	indexes, err := bleAdapters(bus)
	if err != nil {
		return -1, err
	} else if len(indexes) == 0 {
		return -1, errors.New("no Bluetooth adapter found")
	}

	return indexes[0], nil
}

// bleAdapter returns the adapter to use: with BlueZ every adapter is a device
// of its own, the default one being the first.
func bleAdapter(id int) (*bluetooth.Adapter, error) {
	id, err := bleDeviceID(id)
	if err != nil {
		return nil, err
	}
	return bluetooth.NewAdapter(fmt.Sprintf("hci%d", id)), nil
}

// blePowerOn powers the adapter on if it is off, since BlueZ does not do it
// when a discovery is started.
func blePowerOn(id int) error {
	id, err := bleDeviceID(id)
	if err != nil {
		return err
	}

	bus, err := dbus.SystemBus()
	if err != nil {
		return err
	}

	adapter := bus.Object("org.bluez", dbus.ObjectPath(fmt.Sprintf("%s%d", bluezAdapterPrefix, id)))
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
