//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package network

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/evilsocket/islazy/data"
	"tinygo.org/x/bluetooth"
)

// BLEMacValidator matches the address of a device: a MAC address on Linux, a
// UUID on macOS.
const BLEMacValidator = "([a-fA-F0-9:\\-]+)"

// BLEUUIDValidator matches the short or long form of a characteristic or
// service UUID, for instance 2a19 or 00002a19-0000-1000-8000-00805f9b34fb.
const BLEUUIDValidator = "([a-fA-F0-9\\-]+)"

// NormalizeBLEAddress normalizes a BLE device address. On Linux it is the MAC
// address of the device, while on macOS CoreBluetooth identifies peripherals
// by UUID, since it does not expose their real address.
func NormalizeBLEAddress(address string) string {
	if strings.ContainsRune(address, '-') {
		return strings.ToLower(address)
	}
	return NormalizeMac(address)
}

type BLEDevNewCallback func(dev *BLEDevice)
type BLEDevLostCallback func(dev *BLEDevice)

type BLE struct {
	sync.RWMutex
	aliases *data.UnsortedKV
	devices map[string]*BLEDevice
	newCb   BLEDevNewCallback
	lostCb  BLEDevLostCallback
}

type bleJSON struct {
	Devices []*BLEDevice `json:"devices"`
}

func NewBLE(aliases *data.UnsortedKV, newcb BLEDevNewCallback, lostcb BLEDevLostCallback) *BLE {
	return &BLE{
		devices: make(map[string]*BLEDevice),
		aliases: aliases,
		newCb:   newcb,
		lostCb:  lostcb,
	}
}

func (b *BLE) MarshalJSON() ([]byte, error) {
	doc := bleJSON{
		Devices: b.Devices(),
	}
	return json.Marshal(doc)
}

func (b *BLE) Get(id string) (dev *BLEDevice, found bool) {
	b.RLock()
	defer b.RUnlock()

	dev, found = b.devices[NormalizeBLEAddress(id)]
	return
}

// AddIfNew adds a device to the list from its advertisement, or refreshes the
// existing one if it was already seen. The device is returned in both cases.
func (b *BLE) AddIfNew(scanResult bluetooth.ScanResult) *BLEDevice {
	id := NormalizeBLEAddress(scanResult.Address.String())

	b.Lock()
	devAlias := b.aliases.GetOr(id, "")
	dev, found := b.devices[id]
	if !found {
		dev = NewBLEDevice(scanResult, devAlias)
		b.devices[id] = dev
	} else {
		dev.Update(scanResult, devAlias)
	}
	b.Unlock()

	// the callback is invoked without holding the lock, since it can reach
	// back into the tracker
	if !found && b.newCb != nil {
		b.newCb(dev)
	}

	return dev
}

func (b *BLE) Remove(id string) {
	id = NormalizeBLEAddress(id)

	b.Lock()
	dev, found := b.devices[id]
	if found {
		delete(b.devices, id)
	}
	b.Unlock()

	if found && b.lostCb != nil {
		b.lostCb(dev)
	}
}

func (b *BLE) Devices() (devices []*BLEDevice) {
	b.RLock()
	defer b.RUnlock()

	devices = make([]*BLEDevice, 0)
	for _, dev := range b.devices {
		devices = append(devices, dev)
	}
	return
}

func (b *BLE) NumDevices() int {
	b.RLock()
	defer b.RUnlock()
	return len(b.devices)
}

func (b *BLE) EachDevice(cb func(mac string, d *BLEDevice)) {
	b.RLock()
	defer b.RUnlock()

	for m, dev := range b.devices {
		cb(m, dev)
	}
}

func (b *BLE) Clear() {
	b.Lock()
	defer b.Unlock()
	b.devices = make(map[string]*BLEDevice)
}
