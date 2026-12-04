//go:build windows || freebsd || netbsd || openbsd
// +build windows freebsd netbsd openbsd

package ble

import (
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
)

// BLERecon is a placeholder for the platforms that tinygo.org/x/bluetooth does
// not support: the module is registered so that it shows up in the session, but
// every command reports that it is not supported.
type BLERecon struct {
	session.SessionModule
}

func NewBLERecon(s *session.Session) *BLERecon {
	mod := &BLERecon{
		SessionModule: session.NewSessionModule("ble.recon", s),
	}

	mod.AddHandler(session.NewModuleHandler("ble.recon on", "",
		"Start Bluetooth Low Energy devices discovery.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	mod.AddHandler(session.NewModuleHandler("ble.recon off", "",
		"Stop Bluetooth Low Energy devices discovery.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	mod.AddHandler(session.NewModuleHandler("ble.clear", "",
		"Clear all devices collected by the BLE discovery module.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	mod.AddHandler(session.NewModuleHandler("ble.show", "",
		"Show discovered Bluetooth Low Energy devices.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	mod.AddHandler(session.NewModuleHandler("ble.enum MAC", "ble.enum "+network.BLEMacValidator,
		"Enumerate services and characteristics for the given BLE device.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	mod.AddHandler(session.NewModuleHandler("ble.write MAC UUID HEX_DATA", "ble.write "+network.BLEMacValidator+" "+network.BLEUUIDValidator+" ([a-fA-F0-9]+)",
		"Write the HEX_DATA buffer to the BLE device with the specified MAC address, to the characteristics with the given UUID.",
		func(args []string) error {
			return session.ErrNotSupported
		}))

	return mod
}

func (mod BLERecon) Name() string {
	return "ble.recon"
}

func (mod BLERecon) Description() string {
	return "Bluetooth Low Energy devices discovery."
}

func (mod BLERecon) Author() string {
	return "Simone Margaritelli <evilsocket@gmail.com>"
}

func (mod *BLERecon) Configure() (err error) {
	return session.ErrNotSupported
}

func (mod *BLERecon) Start() error {
	return session.ErrNotSupported
}

func (mod *BLERecon) Stop() error {
	return session.ErrNotSupported
}
