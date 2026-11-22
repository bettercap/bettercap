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

type options8822CU struct {
	list, boot, phy bool
	address         *string
}

func add8822CUFlags(fs *flag.FlagSet) *options8822CU {
	o := new(options8822CU)
	fs.BoolVar(&o.list, "list-rtl8822cu", false, "list attached RTL8822CU USB addresses")
	fs.Func("inspect-rtl8822cu", "read factory settings from RTL8822CU WLAN at decimal BUS:ADDRESS (add -timeout to sample an active monitor)", func(addr string) error { o.address = &addr; return nil })
	fs.Func("boot-rtl8822cu", "boot firmware and read the antenna report at decimal BUS:ADDRESS", func(addr string) error { o.address = &addr; o.boot = true; return nil })
	fs.Func("phy-rtl8822cu", "load and verify receiver programs at decimal BUS:ADDRESS, then power down", func(addr string) error { o.address = &addr; o.phy = true; return nil })
	return o
}

func (o *options8822CU) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	if !o.list && o.address == nil {
		return false, nil
	}
	sample := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			sample = true
		}
	})
	allowed := 1
	if sample && !o.list && !o.boot && !o.phy && duration > 0 {
		allowed++
	}
	if fs.NFlag() != allowed || fs.NArg() != 0 {
		return true, errors.New("choose one RTL8822CU diagnostic, with an optional positive -timeout for inspection")
	}
	if o.list {
		return true, listAdapterDescriptors("RTL8822CU", rtw88.Matches8822CU)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return true, withAdapterDescriptor(*o.address, "RTL8822CU", gousb.ClassVendorSpec, rtw88.Matches8822CU, func(u *usr.USB) error {
		var b rtw88.Board8822CU
		var err error
		if o.boot || o.phy {
			check := rtw88.CheckFirmware8822CU
			if o.phy {
				check = rtw88.CheckPHY8822CU
			}
			var major, minor uint16
			b, major, minor, err = check(ctx, u)
			if err == nil {
				if o.phy {
					fmt.Println("MCU verified receiver programs. Both synthesizers tuned to channels 36 and 1.")
				}
				fmt.Printf("Firmware %d.%d ready, package %d, hardware subtype %d, antenna count %d. WLAN powered down.\n", major, minor, b.PackageType, b.HardwareSubtype, b.AntennaCount)
			}
		} else {
			b, err = rtw88.Inspect8822CU(ctx, u)
		}
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8822CU cut %d  ROM %d  RFE %d  crystal %#02x  autoload %t  BT combo %t  2T2R %t  factory path mask %#02x  MAC %s\n", *o.address, b.Cut, b.ROM, b.RFE, b.CrystalCap, b.Autoload, b.Bluetooth, b.TwoChains, b.PathBitmap, b.MAC)
		if sample {
			return sampleRTWMonitor(ctx, duration, func(window context.Context, onFrame func(usr.Frame)) error {
				return rtw88.Sample8822CU(window, u, onFrame)
			})
		}
		return nil
	})
}
