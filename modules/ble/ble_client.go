//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package ble

import (
	"strings"
	"time"

	"tinygo.org/x/bluetooth"
)

// bleScanner is the part of the Bluetooth adapter that discovers devices. It is
// implemented by *bluetooth.Adapter and by fakes in the tests.
type bleScanner interface {
	// Scan blocks until the discovery is stopped or terminated by the
	// Bluetooth stack, reporting every advertisement to the callback.
	Scan(callback func(*bluetooth.Adapter, bluetooth.ScanResult)) error
	StopScan() error
}

// bleCharacteristic is a characteristic of a connected device.
type bleCharacteristic interface {
	UUID() bluetooth.UUID
	Permissions() bluetooth.CharacteristicPermissions
	GetMTU() (uint16, error)
	Read(data []byte) (int, error)
	Write(p []byte) (int, error)
	WriteWithoutResponse(p []byte) (int, error)
}

// bleService is a service of a connected device.
type bleService interface {
	UUID() bluetooth.UUID
	DiscoverCharacteristics() ([]bleCharacteristic, error)
}

// bleDevice is a connection to a device.
type bleDevice interface {
	DiscoverServices() ([]bleService, error)
	Disconnect() error
}

// bleClient connects to devices. It is implemented on top of
// tinygo.org/x/bluetooth and by fakes in the tests.
type bleClient interface {
	// Connect connects to the device with the given address, giving up after
	// the timeout if the Bluetooth stack supports it.
	Connect(address string, timeout time.Duration) (bleDevice, error)
}

// bleAddress parses the address of a device as reported by the Bluetooth
// stack: a MAC address on Linux, a UUID on macOS. The address type of
// tinygo.org/x/bluetooth silently keeps a zero value if it can't be parsed, so
// it is validated first.
func bleAddress(address string) (bluetooth.Address, error) {
	var addr bluetooth.Address

	if strings.ContainsRune(address, '-') {
		if _, err := bluetooth.ParseUUID(address); err != nil {
			return addr, err
		}
	} else {
		// ParseMAC only accepts uppercase hexadecimal digits, and the address
		// is what the stack turns into the BlueZ object path of the device, so
		// the normalized (lowercase) form must be uppercased first.
		address = strings.ToUpper(address)
		if _, err := bluetooth.ParseMAC(address); err != nil {
			return addr, err
		}
	}

	addr.Set(address)
	return addr, nil
}

type tinygoClient struct {
	adapter *bluetooth.Adapter
}

func (c *tinygoClient) Connect(address string, timeout time.Duration) (bleDevice, error) {
	addr, err := bleAddress(address)
	if err != nil {
		return nil, err
	}

	device, err := c.adapter.Connect(addr, bluetooth.ConnectionParams{
		ConnectionTimeout: bluetooth.NewDuration(timeout),
	})
	if err != nil {
		return nil, err
	}

	return &tinygoDevice{device: device}, nil
}

type tinygoDevice struct {
	device bluetooth.Device
}

func (d *tinygoDevice) DiscoverServices() ([]bleService, error) {
	services, err := d.device.DiscoverServices(nil)
	if err != nil {
		return nil, err
	}

	found := make([]bleService, len(services))
	for i, service := range services {
		found[i] = &tinygoService{service: service}
	}

	return found, nil
}

func (d *tinygoDevice) Disconnect() error {
	return d.device.Disconnect()
}

type tinygoService struct {
	service bluetooth.DeviceService
}

func (s *tinygoService) UUID() bluetooth.UUID {
	return s.service.UUID()
}

func (s *tinygoService) DiscoverCharacteristics() ([]bleCharacteristic, error) {
	chars, err := s.service.DiscoverCharacteristics(nil)
	if err != nil {
		return nil, err
	}

	found := make([]bleCharacteristic, len(chars))
	for i, char := range chars {
		// the value is kept in an addressable struct, since reading it requires
		// a pointer receiver
		found[i] = &tinygoCharacteristic{char: char}
	}

	return found, nil
}

type tinygoCharacteristic struct {
	char bluetooth.DeviceCharacteristic
}

func (c *tinygoCharacteristic) UUID() bluetooth.UUID {
	return c.char.UUID()
}

func (c *tinygoCharacteristic) Permissions() bluetooth.CharacteristicPermissions {
	return c.char.Permissions()
}

func (c *tinygoCharacteristic) GetMTU() (uint16, error) {
	return c.char.GetMTU()
}

func (c *tinygoCharacteristic) Read(data []byte) (int, error) {
	return c.char.Read(data)
}

func (c *tinygoCharacteristic) Write(p []byte) (int, error) {
	return c.char.Write(p)
}

func (c *tinygoCharacteristic) WriteWithoutResponse(p []byte) (int, error) {
	return c.char.WriteWithoutResponse(p)
}
