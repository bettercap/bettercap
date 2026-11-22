package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtl8812au"
	"github.com/google/gousb"
)

func listRTL8812() (err error) {
	usb, err := usr.NewUSBContext()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, usb.Close()) }()
	found := false
	_, err = usb.OpenDevices(func(d *gousb.DeviceDesc) bool {
		if rtl8812au.Matches(uint16(d.Vendor), uint16(d.Product)) {
			fmt.Printf("USB %d:%d  %04x:%04x  RTL8812AU\n", d.Bus, d.Address, uint16(d.Vendor), uint16(d.Product))
			found = true
		}
		return false // descriptor enumeration only
	})
	if !found && err == nil {
		return errors.New("no matching RTL8812AU USB adapter connected")
	}
	return err
}

func bootRTL8812(ctx context.Context, address string) error {
	return withAdapter(address, "RTL8812AU", rtl8812au.Matches, func(u *usr.USB) error {
		board, major, minor, err := rtl8812au.Boot(ctx, u)
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8812AU  SYS_CFG %08x  cut %d  RFE %d  crystal %#02x  MAC %s  firmware %d.%d ready\n", address, board.SysConfig, board.Cut, board.RFE, board.CrystalCap, board.MAC, major, minor)
		return nil
	})
}
