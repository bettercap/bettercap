//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package ble

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"tinygo.org/x/bluetooth"
)

// UUIDs of the Generic Access characteristics with a known format.
var (
	uuidDeviceName       = network.NormalizeBLEUUID("2a00")
	uuidAppearance       = network.NormalizeBLEUUID("2a01")
	uuidPrivacyFlag      = network.NormalizeBLEUUID("2a02")
	uuidConnectionParams = network.NormalizeBLEUUID("2a04")
	uuidPnPID            = network.NormalizeBLEUUID("2a50")
)

// bleReadBufferSize is the size of the buffer used to read the value of a
// characteristic, which BlueZ allows to be longer than the MTU.
const bleReadBufferSize = 512

var errBLEConnectTimeout = errors.New("connection timeout")

// bleWrite is a buffer to write to a characteristic of a device.
type bleWrite struct {
	uuid string
	data []byte
}

// bleEnumState holds the enumeration that is in progress, if any.
type bleEnumState struct {
	sync.Mutex
	device *network.BLEDevice
}

func (s *bleEnumState) begin(dev *network.BLEDevice) {
	s.Lock()
	defer s.Unlock()
	s.device = dev
}

func (s *bleEnumState) end() {
	s.Lock()
	defer s.Unlock()
	s.device = nil
}

func (s *bleEnumState) current() *network.BLEDevice {
	s.Lock()
	defer s.Unlock()
	return s.device
}

// startEnumeration connects to a device in the background to enumerate its
// services and characteristics, optionally writing a buffer to one of them.
func (mod *BLERecon) startEnumeration(address string, write *bleWrite) error {
	if !mod.Running() {
		return errors.New("the discovery is not running, start it first with 'ble.recon on'")
	} else if current := mod.enum.current(); current != nil {
		return fmt.Errorf("an enumeration for %s is already running, please wait.", current.Address)
	}

	dev, found := mod.Session.BLE.Get(address)
	if !found || dev == nil {
		return fmt.Errorf("BLE device with address %s not found.", address)
	}

	mod.enum.begin(dev)
	mod.State.Store("scanning", dev)

	go mod.enumerate(dev, write)

	return nil
}

func (mod *BLERecon) endEnumeration() {
	mod.enum.end()
	mod.State.Store("scanning", nil)
}

func (mod *BLERecon) enumerate(dev *network.BLEDevice, write *bleWrite) {
	defer mod.endEnumeration()

	mod.Info("connecting to %s ...", dev.Address)

	timeout := time.Duration(mod.connTimeout) * time.Second
	device, err := mod.connect(dev.Address, timeout)
	if err != nil {
		if errors.Is(err, errBLEConnectTimeout) {
			mod.Warning("connection timeout")
			mod.Session.Events.Add("ble.connection.timeout", dev)
		} else {
			mod.Error("error connecting to %s: %v", dev.Address, err)
		}
		return
	}

	mod.onConnected(dev, device, write)
}

// connect connects to a device, giving up after the given timeout. The
// Bluetooth stacks are not all able to abort a connection attempt, so the
// attempt is abandoned instead: should it succeed later, the device is
// disconnected as soon as the stack reports it.
func (mod *BLERecon) connect(address string, timeout time.Duration) (bleDevice, error) {
	type result struct {
		device bleDevice
		err    error
	}

	results := make(chan result, 1)
	go func() {
		device, err := mod.client.Connect(address, timeout+bleConnectGrace)
		results <- result{device, err}
	}()

	select {
	case res := <-results:
		return res.device, res.err

	case <-time.After(timeout):
		go func() {
			if res := <-results; res.err == nil {
				res.device.Disconnect()
			}
		}()

		return nil, errBLEConnectTimeout
	}
}

func (mod *BLERecon) disconnect(device bleDevice, dev *network.BLEDevice) {
	if err := device.Disconnect(); err != nil {
		mod.Warning("error while disconnecting from %s: %v", dev.Address, err)
	} else {
		mod.Debug("disconnected from %s", dev.Address)
	}

	mod.Session.Events.Add("ble.device.disconnected", dev)
}

func (mod *BLERecon) onConnected(dev *network.BLEDevice, device bleDevice, write *bleWrite) {
	defer mod.disconnect(device, dev)

	if !mod.Running() {
		// the module has been stopped while connecting
		return
	}

	mod.Session.Events.Add("ble.device.connected", dev)

	services, err := device.DiscoverServices()
	if err != nil {
		mod.Error("error while discovering the services of %s: %v", dev.Address, err)
		return
	}

	mod.explore(dev, services, write)
	mod.showServices(dev)
	mod.Session.Refresh()
}

// explore enumerates the services and the characteristics of a connected
// device, reading the value of the readable ones.
func (mod *BLERecon) explore(dev *network.BLEDevice, services []bleService, write *bleWrite) {
	found := make([]network.BLEService, 0, len(services))
	writeTargetFound := false

	for _, svc := range services {
		service := network.NewBLEService(svc.UUID().String())

		chars, err := svc.DiscoverCharacteristics()
		if err != nil {
			mod.Error("error while enumerating the characteristics of the service %s: %v", service.UUID, err)
		}

		for _, ch := range chars {
			char := mod.readCharacteristic(ch)

			if write != nil && char.UUID == write.uuid {
				writeTargetFound = true
				mod.writeCharacteristic(ch, write)
			}

			if char.UUID == uuidDeviceName {
				dev.SetName(charValue(char))
			}

			service.Characteristics = append(service.Characteristics, char)
			mod.Session.Events.Add("ble.device.characteristic.discovered", char)
		}

		found = append(found, service)
		dev.SetServices(found)
		mod.Session.Events.Add("ble.device.service.discovered", service)
	}

	if write != nil && !writeTargetFound {
		mod.Error("characteristic %s not found on %s.", write.uuid, dev.Address)
	}
}

func (mod *BLERecon) readCharacteristic(ch bleCharacteristic) network.BLECharacteristic {
	char := network.NewBLECharacteristic(ch.UUID().String())
	char.Properties = characteristicProperties(ch.Permissions())

	if mtu, err := ch.GetMTU(); err == nil {
		char.MTU = mtu
	}

	if !ch.Permissions().Read() {
		return char
	}

	buf := make([]byte, bleReadBufferSize)
	n, err := ch.Read(buf)
	if err != nil {
		mod.Debug("could not read the characteristic %s: %v", char.UUID, err)
		return char
	}

	char.Data = hex.EncodeToString(buf[:n])

	return char
}

// characteristicProperties returns the names of the properties of a
// characteristic, as reported by the Bluetooth stack.
func characteristicProperties(perms bluetooth.CharacteristicPermissions) []string {
	props := make([]string, 0, 4)

	for _, prop := range []struct {
		flag bluetooth.CharacteristicPermissions
		name string
	}{
		{bluetooth.CharacteristicBroadcastPermission, "BCAST"},
		{bluetooth.CharacteristicReadPermission, "READ"},
		{bluetooth.CharacteristicWritePermission, "WRITE"},
		{bluetooth.CharacteristicWriteWithoutResponsePermission, "WRITE NR"},
		{bluetooth.CharacteristicNotifyPermission, "NOTIFY"},
		{bluetooth.CharacteristicIndicatePermission, "INDICATE"},
	} {
		if perms&prop.flag != 0 {
			props = append(props, prop.name)
		}
	}

	return props
}

// writeCharacteristic writes a buffer to a characteristic, if it is writable.
func (mod *BLERecon) writeCharacteristic(ch bleCharacteristic, write *bleWrite) {
	var err error

	switch perms := ch.Permissions(); {
	case perms.Write():
		mod.Debug("writing %d bytes to the characteristic %s ...", len(write.data), write.uuid)
		_, err = ch.Write(write.data)

	case perms.WriteWithoutResponse():
		mod.Debug("writing %d bytes to the characteristic %s without response ...", len(write.data), write.uuid)
		_, err = ch.WriteWithoutResponse(write.data)

	default:
		mod.Error("the characteristic %s is not writable.", write.uuid)
		return
	}

	if err != nil {
		mod.Error("error while writing to the characteristic %s: %v", write.uuid, err)
		return
	}

	mod.Info("written %d bytes to the characteristic %s.", len(write.data), write.uuid)
}
