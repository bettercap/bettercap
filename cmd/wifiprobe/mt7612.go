package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/mt76"
	"github.com/google/gousb"
)

// Inspect reference boards independently of the registry of capture-ready radios.
func inspectMT7612() error {
	ctx, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer ctx.Close()
	devices, scanErr := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return desc.Vendor == 0x0e8d && desc.Product == 0x7612
	})
	if len(devices) == 0 && scanErr == nil {
		return errors.New("no MT7612U reference USB adapter (0e8d:7612) connected")
	}
	var failures []error
	if scanErr != nil {
		failures = append(failures, fmt.Errorf("enumerating MT7612U adapters: %w", scanErr))
	}
	for _, dev := range devices {
		desc := dev.Desc
		dev.ControlTimeout = time.Second
		board, err := mt76.ReadMT7612Board(usr.NewUSB(dev, nil))
		closeErr := dev.Close()
		if err != nil {
			failures = append(failures, fmt.Errorf("USB %d:%d: %w", desc.Bus, desc.Address, err))
		} else {
			fmt.Printf("USB %d:%d  %04x:%04x  MT%04X rev %02x  EEPROM %04x  MAC %s  RX paths %d  TX paths %d  2.4 GHz %t  5 GHz %t\n",
				desc.Bus, desc.Address, uint16(desc.Vendor), uint16(desc.Product), board.ASIC, board.Revision,
				board.EEPROMChip, board.MAC, board.RXPaths, board.TXPaths, board.Band2GHz, board.Band5GHz)
		}
		if closeErr != nil {
			failures = append(failures, closeErr)
		}
	}
	return errors.Join(failures...)
}

// Boot only the reference adapter selected from -inspect-mt7612 output.
func bootMT7612(ctx context.Context, address string) (err error) {
	bus, device, ok := strings.Cut(address, ":")
	busNum, busErr := strconv.ParseUint(bus, 10, 8)
	devNum, devErr := strconv.ParseUint(device, 10, 8)
	if !ok || busErr != nil || devErr != nil {
		return fmt.Errorf("invalid USB address %q, expected decimal BUS:ADDRESS from -inspect-mt7612", address)
	}
	usb, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, usb.Close()) }()
	devices, err := usb.OpenDevices(func(d *gousb.DeviceDesc) bool {
		return d.Vendor == 0x0e8d && d.Product == 0x7612 && d.Bus == int(busNum) && d.Address == int(devNum)
	})
	for _, dev := range devices {
		defer func() { err = errors.Join(err, dev.Close()) }()
	}
	if err != nil {
		return err
	}
	if len(devices) != 1 {
		return fmt.Errorf("no MT7612U reference adapter (0e8d:7612) at USB %s", address)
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
		return fmt.Errorf("MT7612 USB configuration: %w", err)
	}
	defer func() { err = errors.Join(err, cfg.Close()) }()
	intf, err := cfg.Interface(0, 0)
	if err != nil {
		return fmt.Errorf("claiming MT7612 USB interface: %w", err)
	}
	defer intf.Close()
	board, warm, err := mt76.BootMT7612(ctx, usr.NewUSB(dev, intf))
	if err != nil {
		return err
	}
	state := "started"
	if warm {
		state = "already running"
	}
	fmt.Printf("USB %s  MT%04X rev %02x  firmware %s\n", address, board.ASIC, board.Revision, state)
	return nil
}
