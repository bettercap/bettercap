//go:build linux
// +build linux

package ble

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestAdapterIndexes(t *testing.T) {
	adapter := map[string]map[string]dbus.Variant{"org.bluez.Adapter1": nil}
	device := map[string]map[string]dbus.Variant{"org.bluez.Device1": nil}

	objects := map[dbus.ObjectPath]map[string]map[string]dbus.Variant{
		"/org/bluez/hci1":              adapter,
		"/org/bluez/hci0":              adapter,
		"/org/bluez/hci0/dev_AA_BB_CC": device,
		"/org/bluez/hci0/dev_AA_BB_CD": device,
	}

	indexes := adapterIndexes(objects)
	if len(indexes) != 2 || indexes[0] != 0 || indexes[1] != 1 {
		t.Errorf("unexpected adapter indexes: %v", indexes)
	}

	if indexes := adapterIndexes(nil); len(indexes) != 0 {
		t.Errorf("expected no adapters, got %v", indexes)
	}

	only := map[dbus.ObjectPath]map[string]map[string]dbus.Variant{
		"/org/bluez/hci2": adapter,
	}
	if indexes := adapterIndexes(only); len(indexes) != 1 || indexes[0] != 2 {
		t.Errorf("unexpected adapter indexes: %v", indexes)
	}
}
