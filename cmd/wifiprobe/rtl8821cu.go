package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtw88"
	"github.com/google/gousb"
)

type options8821CU struct {
	list          bool
	mode, address string
}

func add8821CUFlags(fs *flag.FlagSet) *options8821CU {
	o := new(options8821CU)
	fs.BoolVar(&o.list, "list-rtl8821cu", false, "list attached RTL8821CU WLAN USB addresses")
	for _, d := range []struct{ mode, description string }{
		{"inspect", "read factory settings from WLAN (add -timeout to sample an active monitor)"},
		{"boot", "boot firmware and read the package report"},
		{"phy", "initialize the receiver and verify RF path A"},
	} {
		fs.Func(d.mode+"-rtl8821cu", "at decimal BUS:ADDRESS, "+d.description, func(address string) error {
			o.mode, o.address = d.mode, address
			return nil
		})
	}
	return o
}

func (o *options8821CU) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	if !o.list && o.mode == "" {
		return false, nil
	}
	sample := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			sample = true
		}
	})
	allowed := 1
	if sample && o.mode == "inspect" && duration > 0 {
		allowed++
	}
	if fs.NFlag() != allowed || fs.NArg() != 0 {
		return true, errors.New("choose one RTL8821CU diagnostic, with an optional positive -timeout for inspection")
	}
	if o.list {
		return true, listAdapters("RTL8821CU", rtw88.Matches8821CU)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	addr := o.address
	return true, withAdapterClass(addr, "RTL8821CU", gousb.ClassVendorSpec, rtw88.Matches8821CU, func(u *usr.USB) error {
		var b rtw88.Board8821CU
		var err error
		if o.mode != "inspect" {
			check := rtw88.CheckFirmware8821CU
			if o.mode == "phy" {
				check = rtw88.CheckPHY8821CU
			}
			var major, minor uint16
			b, major, minor, err = check(ctx, u)
			if err == nil {
				if o.mode == "phy" {
					fmt.Println("Loaded the MAC, baseband and gain programs and verified RF path A")
				}
				fmt.Printf("Firmware %d.%d reached MCU ready, package %d, WLAN powered down\n", major, minor, b.PackageType)
			}
		} else {
			b, err = rtw88.Inspect8821CU(ctx, u)
		}
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8821CU cut %d  ROM %d  RFE %d  crystal %#02x  thermal offset %+d  BT coexistence %t  antennas %d  single antenna path %c  MAC %s\n", addr, b.Cut, b.ROM, b.RFE, b.CrystalCap, b.ThermalOffset, b.Bluetooth, b.Antennas, 'A'+b.SingleAntennaPath, b.MAC)
		if sample {
			return sampleRTWMonitor(ctx, duration, func(window context.Context, onFrame func(usr.Frame)) error {
				return rtw88.Sample8821CU(window, u, b, onFrame)
			})
		}
		return nil
	})
}
