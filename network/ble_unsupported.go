//go:build windows || freebsd || openbsd || netbsd
// +build windows freebsd openbsd netbsd

package network

import (
	"encoding/json"
	"time"

	"github.com/evilsocket/islazy/data"
)

const BLEMacValidator = "([a-fA-F0-9:\\-]+)"

// BLEDevice is a placeholder for the platforms that tinygo.org/x/bluetooth does
// not support. The fields are the ones the rest of the session renders, so that
// the JSON documents and the event views keep working.
type BLEDevice struct {
	LastSeen time.Time
	Alias    string
	Address  string
	Name     string
	Vendor   string
	RSSI     int16
}

type BLEDevNewCallback func(dev *BLEDevice)
type BLEDevLostCallback func(dev *BLEDevice)

type BLE struct {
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
		aliases: aliases,
		devices: make(map[string]*BLEDevice),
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
	return
}

func (b *BLE) Remove(id string) {
}

func (b *BLE) Devices() (devices []*BLEDevice) {
	return make([]*BLEDevice, 0)
}

func (b *BLE) NumDevices() int {
	return 0
}

func (b *BLE) EachDevice(cb func(mac string, d *BLEDevice)) {
}

func (b *BLE) Clear() {
}
