//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package network

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/evilsocket/islazy/str"
	"tinygo.org/x/bluetooth"
)

// bluetoothBaseUUID is the base UUID of the Bluetooth SIG assigned 16-bit and
// 32-bit UUIDs, used to expand their short form.
const bluetoothBaseUUID = "-0000-1000-8000-00805f9b34fb"

// NormalizeBLEUUID returns the lowercase 128-bit form of a Bluetooth UUID,
// expanding the 16-bit and 32-bit short forms to their full form.
func NormalizeBLEUUID(uuid string) string {
	uuid = strings.ToLower(strings.TrimSpace(uuid))
	switch len(uuid) {
	case 4:
		return "0000" + uuid + bluetoothBaseUUID
	case 8:
		return uuid + bluetoothBaseUUID
	}
	return uuid
}

// BLECharacteristic is a GATT characteristic exposed by a BLE device.
type BLECharacteristic struct {
	UUID       string   `json:"uuid"`
	Name       string   `json:"name"`
	MTU        uint16   `json:"mtu"`
	Properties []string `json:"properties"`
	// Data is the hex encoded value of the characteristic, if it has been read.
	Data string `json:"data"`
}

func NewBLECharacteristic(uuid string) BLECharacteristic {
	char := BLECharacteristic{
		UUID:       NormalizeBLEUUID(uuid),
		Properties: make([]string, 0),
	}
	if name, found := BLE_Characteristics[char.UUID]; found {
		char.Name = name
	}
	return char
}

// BLEService is a GATT service exposed by a BLE device.
type BLEService struct {
	UUID            string              `json:"uuid"`
	Name            string              `json:"name"`
	Characteristics []BLECharacteristic `json:"characteristics"`
}

func NewBLEService(uuid string) BLEService {
	service := BLEService{
		UUID:            NormalizeBLEUUID(uuid),
		Characteristics: make([]BLECharacteristic, 0),
	}
	if name, found := BLE_Services[service.UUID]; found {
		service.Name = name
	}
	return service
}

// BLEManufacturerData is a manufacturer data entry found in the advertisement
// of a device. Data is hex encoded.
type BLEManufacturerData struct {
	CompanyID uint16 `json:"company_id"`
	Company   string `json:"company,omitempty"`
	Data      string `json:"data"`
}

// BLEServiceData is a service data entry found in the advertisement of a
// device. Data is hex encoded.
type BLEServiceData struct {
	UUID string `json:"uuid"`
	Name string `json:"name,omitempty"`
	Data string `json:"data"`
}

type BLEDevice struct {
	sync.RWMutex

	Alias    string
	LastSeen time.Time
	// Address is the MAC address of the device, or the identifier CoreBluetooth
	// assigns to the peripheral on macOS, where real addresses are not exposed.
	Address string
	Name    string
	Vendor  string
	RSSI    int16

	// data from the advertisement of the device
	AdvertisedServices []string
	ManufacturerData   []BLEManufacturerData
	ServiceData        []BLEServiceData

	// GATT services, as enumerated by the ble.enum command
	Services []BLEService
}

type BLEDeviceJSON struct {
	LastSeen           time.Time             `json:"last_seen"`
	Name               string                `json:"name"`
	MAC                string                `json:"mac"`
	Alias              string                `json:"alias"`
	Vendor             string                `json:"vendor"`
	RSSI               int16                 `json:"rssi"`
	Services           []BLEService          `json:"services"`
	AdvertisedServices []string              `json:"advertised_services,omitempty"`
	ManufacturerData   []BLEManufacturerData `json:"manufacturer_data,omitempty"`
	ServiceData        []BLEServiceData      `json:"service_data,omitempty"`
}

func NewBLEDevice(scanResult bluetooth.ScanResult, alias string) *BLEDevice {
	dev := &BLEDevice{
		LastSeen:           time.Now(),
		Address:            NormalizeBLEAddress(scanResult.Address.String()),
		AdvertisedServices: make([]string, 0),
		ManufacturerData:   make([]BLEManufacturerData, 0),
		ServiceData:        make([]BLEServiceData, 0),
		Services:           make([]BLEService, 0),
	}
	dev.update(scanResult, alias)
	return dev
}

// Update refreshes the device with the data of a new advertisement.
func (dev *BLEDevice) Update(scanResult bluetooth.ScanResult, alias string) {
	dev.Lock()
	defer dev.Unlock()
	dev.update(scanResult, alias)
}

func (dev *BLEDevice) update(scanResult bluetooth.ScanResult, alias string) {
	dev.LastSeen = time.Now()
	dev.RSSI = scanResult.RSSI

	if alias != "" {
		dev.Alias = alias
	}
	if name := str.Trim(scanResult.LocalName()); name != "" {
		dev.Name = name
	}

	// devices may change the data they advertise over time, so every entry is
	// replaced instead of being accumulated
	for _, uuid := range scanResult.ServiceUUIDs() {
		if name, found := BLE_Services[uuid.String()]; found {
			dev.addAdvertisedService(name)
		} else {
			dev.addAdvertisedService(uuid.String())
		}
	}

	for _, manu := range scanResult.ManufacturerData() {
		dev.setManufacturerData(manu)
	}

	for _, svc := range scanResult.ServiceData() {
		dev.setServiceData(svc)
	}

	dev.Vendor = dev.resolveVendor()
}

func (dev *BLEDevice) addAdvertisedService(service string) {
	for _, existing := range dev.AdvertisedServices {
		if existing == service {
			return
		}
	}
	dev.AdvertisedServices = append(dev.AdvertisedServices, service)
}

func (dev *BLEDevice) setManufacturerData(manu bluetooth.ManufacturerDataElement) {
	entry := BLEManufacturerData{
		CompanyID: manu.CompanyID,
		Company:   BLE_Companies[manu.CompanyID],
		Data:      hex.EncodeToString(manu.Data),
	}

	for i, existing := range dev.ManufacturerData {
		if existing.CompanyID == entry.CompanyID {
			dev.ManufacturerData[i] = entry
			return
		}
	}
	dev.ManufacturerData = append(dev.ManufacturerData, entry)
}

func (dev *BLEDevice) setServiceData(svc bluetooth.ServiceDataElement) {
	uuid := NormalizeBLEUUID(svc.UUID.String())
	entry := BLEServiceData{
		UUID: uuid,
		Name: BLE_Services[uuid],
		Data: hex.EncodeToString(svc.Data),
	}

	for i, existing := range dev.ServiceData {
		if existing.UUID == entry.UUID {
			dev.ServiceData[i] = entry
			return
		}
	}
	dev.ServiceData = append(dev.ServiceData, entry)
}

// resolveVendor determines the manufacturer of the device from the company
// identifier of its advertisement data, falling back to the OUI of its
// address, which is only meaningful when it is not a randomized address.
func (dev *BLEDevice) resolveVendor() string {
	for _, manu := range dev.ManufacturerData {
		if manu.Company != "" {
			return manu.Company
		}
	}

	if strings.ContainsRune(dev.Address, ':') {
		return ManufLookup(dev.Address)
	}

	return ""
}

// SetServices replaces the GATT services of the device.
func (dev *BLEDevice) SetServices(services []BLEService) {
	dev.Lock()
	defer dev.Unlock()
	dev.Services = services
}

// SetName sets the name of the device, unless it already has one.
func (dev *BLEDevice) SetName(name string) {
	dev.Lock()
	defer dev.Unlock()
	if name = str.Trim(name); name != "" && dev.Name == "" {
		dev.Name = name
	}
}

func (d *BLEDevice) ToJSON() BLEDeviceJSON {
	d.RLock()
	defer d.RUnlock()

	return BLEDeviceJSON{
		LastSeen:           d.LastSeen,
		Name:               d.Name,
		MAC:                d.Address,
		Alias:              d.Alias,
		Vendor:             d.Vendor,
		RSSI:               d.RSSI,
		Services:           d.Services,
		AdvertisedServices: d.AdvertisedServices,
		ManufacturerData:   d.ManufacturerData,
		ServiceData:        d.ServiceData,
	}
}

func (d *BLEDevice) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.ToJSON())
}
