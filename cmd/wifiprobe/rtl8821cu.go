package main

import (
	"context"
	"fmt"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtw88"
	"github.com/google/gousb"
)

func inspect8821CU(ctx context.Context, addr string) error {
	return withAdapterClass(addr, "RTL8821CU", gousb.ClassVendorSpec, rtw88.Matches8821CU, func(u *usr.USB) error {
		b, err := rtw88.Inspect8821CU(ctx, u)
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8821CU cut %d  ROM %d  RFE %d  crystal %#02x  thermal offset %+d  BT coexistence %t  antennas %d  single antenna path %c  MAC %s\n", addr, b.Cut, b.ROM, b.RFE, b.CrystalCap, b.ThermalOffset, b.Bluetooth, b.Antennas, 'A'+b.SingleAntennaPath, b.MAC)
		return nil
	})
}
