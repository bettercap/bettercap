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
func withAdapter(address, label string, matches func(uint16, uint16) bool, run func(*usr.USB) error) error {
	return withAdapterClass(address, label, 0, matches, run)
}

func withAdapterClass(address, label string, class gousb.Class, matches func(uint16, uint16) bool, run func(*usr.USB) error) error {
	return withAdapterDescriptor(address, label, class, func(d *gousb.DeviceDesc) bool { return matches(uint16(d.Vendor), uint16(d.Product)) }, run)
}

func withAdapterDescriptor(address, label string, class gousb.Class, matches func(*gousb.DeviceDesc) bool, run func(*usr.USB) error) error {
	bus, device, ok := strings.Cut(address, ":")
	busNum, busErr := strconv.ParseUint(bus, 10, 8)
	devNum, devErr := strconv.ParseUint(device, 10, 8)
	if !ok || busErr != nil || devErr != nil {
		return fmt.Errorf("invalid USB address %q, expected decimal BUS:ADDRESS", address)
	}
	err := withMatchingAdapter(label, class, func(d *gousb.DeviceDesc) bool {
		return d.Bus == int(busNum) && d.Address == int(devNum) && matches(d)
	}, run)
	if errors.Is(err, errAdapterAbsent) {
		return fmt.Errorf("no %s at USB %s", label, address)
	}
	return err
}

var errAdapterAbsent = errors.New("USB adapter is absent")

func withMatchingAdapter(label string, class gousb.Class, match func(*gousb.DeviceDesc) bool, run func(*usr.USB) error) (err error) {
	usb, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, usb.Close()) }()
	devices, err := usb.OpenDevices(match)
	for _, dev := range devices {
		defer func() { err = errors.Join(err, dev.Close()) }()
	}
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return errAdapterAbsent
	}
	if len(devices) != 1 {
		return fmt.Errorf("multiple matching %s devices", label)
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
	profile := usr.Device{VID: uint16(dev.Desc.Vendor), PID: uint16(dev.Desc.Product), InterfaceClass: class}
	intf, err := profile.ClaimWLANInterface(cfg)
	if err != nil {
		return fmt.Errorf("claiming %s USB interface: %w", label, err)
	}
	defer intf.Close()
	return run(usr.NewUSB(dev, intf))
}

func listAdapters(label string, matches func(uint16, uint16) bool) (err error) {
	return listAdapterDescriptors(label, func(d *gousb.DeviceDesc) bool { return matches(uint16(d.Vendor), uint16(d.Product)) })
}

func listAdapterDescriptors(label string, matches func(*gousb.DeviceDesc) bool) (err error) {
	usb, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, usb.Close()) }()
	found := false
	_, err = usb.OpenDevices(func(d *gousb.DeviceDesc) bool {
		if matches(d) {
			fmt.Printf("USB %d:%d  %04x:%04x  %s\n", d.Bus, d.Address, uint16(d.Vendor), uint16(d.Product), label)
			found = true
		}
		return false // descriptor enumeration only
	})
	if !found && err == nil {
		return fmt.Errorf("no matching %s USB adapter connected", label)
	}
	return err
}
