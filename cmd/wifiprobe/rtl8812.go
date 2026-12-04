package main

import (
	"context"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtl8812au"
)

func listRTL8812() error {
	return listAdapters("RTL8812AU", rtl8812au.Matches)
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
