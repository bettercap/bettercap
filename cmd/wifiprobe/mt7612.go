package main

import (
	"context"
	"errors"
	"fmt"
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
func bootMT7612(ctx context.Context, address string) error {
	match := func(vid, pid uint16) bool { return vid == 0x0e8d && pid == 0x7612 }
	return withAdapter(address, "MT7612U reference adapter (0e8d:7612)", match, func(usb *usr.USB) error {
		board, warm, err := mt76.BootMT7612(ctx, usb)
		if err != nil {
			return err
		}
		state := "started"
		if warm {
			state = "already running"
		}
		fmt.Printf("USB %s  MT%04X rev %02x  firmware %s\n", address, board.ASIC, board.Revision, state)
		return nil
	})
}
