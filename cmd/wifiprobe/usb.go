package main

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// Only claim the adapter at the selected bus address and matching the expected family.
func withAdapter(address, label string, matches func(uint16, uint16) bool, run func(*usr.USB) error) (err error) {
	bus, device, ok := strings.Cut(address, ":")
	busNum, busErr := strconv.ParseUint(bus, 10, 8)
	devNum, devErr := strconv.ParseUint(device, 10, 8)
	if !ok || busErr != nil || devErr != nil {
		return fmt.Errorf("invalid USB address %q, expected decimal BUS:ADDRESS", address)
	}
	usb, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, usb.Close()) }()
	devices, err := usb.OpenDevices(func(d *gousb.DeviceDesc) bool {
		return d.Bus == int(busNum) && d.Address == int(devNum) && matches(uint16(d.Vendor), uint16(d.Product))
	})
	for _, dev := range devices {
		defer func() { err = errors.Join(err, dev.Close()) }()
	}
	if err != nil {
		return err
	}
	if len(devices) != 1 {
		return fmt.Errorf("no %s at USB %s", label, address)
	}
	dev := devices[0]
	dev.ControlTimeout = time.Second
	if runtime.GOOS == "linux" {
		if err := dev.SetAutoDetach(true); err != nil {
			return err
		}
	}
	cfg, err := dev.Config(1)
	if err != nil {
		return fmt.Errorf("%s USB configuration: %w", label, err)
	}
	defer func() { err = errors.Join(err, cfg.Close()) }()
	intf, err := cfg.Interface(0, 0)
	if err != nil {
		return fmt.Errorf("claiming %s USB interface: %w", label, err)
	}
	defer intf.Close()
	return run(usr.NewUSB(dev, intf))
}
