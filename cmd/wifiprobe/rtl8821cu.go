package main

import (
	"context"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtw88"
	"github.com/google/gousb"
)

func probe8821CU(ctx context.Context, addr string, boot bool) error {
	return withAdapterClass(addr, "RTL8821CU", gousb.ClassVendorSpec, rtw88.Matches8821CU, func(u *usr.USB) error {
		var b rtw88.Board8821CU
		var err error
		if boot {
			var major, minor uint16
			b, major, minor, err = rtw88.CheckFirmware8821CU(ctx, u)
			if err == nil {
				fmt.Printf("Firmware %d.%d reached MCU ready, package %d, WLAN powered down\n", major, minor, b.PackageType)
			}
		} else {
			b, err = rtw88.Inspect8821CU(ctx, u)
		}
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8821CU cut %d  ROM %d  RFE %d  crystal %#02x  thermal offset %+d  BT coexistence %t  antennas %d  single antenna path %c  MAC %s\n", addr, b.Cut, b.ROM, b.RFE, b.CrystalCap, b.ThermalOffset, b.Bluetooth, b.Antennas, 'A'+b.SingleAntennaPath, b.MAC)
		return nil
	})
}
