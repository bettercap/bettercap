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
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtw89"
	"github.com/google/gousb"
)

type options8922AU struct {
	list, boot, phy bool
	address         *string
}

func add8922AUFlags(fs *flag.FlagSet) *options8922AU {
	o := new(options8922AU)
	fs.BoolVar(&o.list, "list-rtl8922au", false, "list attached RTL8922AU WLAN USB addresses")
	fs.Func("inspect-rtl8922au", "read silicon and firmware details at decimal BUS:ADDRESS (add -timeout to sample a running monitor)", func(s string) error { o.address = &s; return nil })
	fs.Func("boot-rtl8922au", "boot WLAN and baseband at decimal BUS:ADDRESS, read factory settings and power down", func(s string) error { o.address = &s; o.boot = true; return nil })
	fs.Func("phy-rtl8922au", "program both MACs and factory-selected RF tables at decimal BUS:ADDRESS, then power down", func(s string) error { o.address = &s; o.phy = true; return nil })
	return o
}

func (o *options8922AU) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	if !o.list && o.address == nil {
		return false, nil
	}
	sample := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			sample = true
		}
	})
	flags := 1
	if sample && o.address != nil && !o.boot && !o.phy && duration > 0 {
		flags++
	}
	if fs.NFlag() != flags || fs.NArg() != 0 {
		return true, errors.New("choose one RTL8922AU diagnostic, with an optional positive -timeout for inspection")
	}
	if o.list {
		return true, listAdapters("RTL8922AU", rtw89.Matches8922AU)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return true, withAdapterClass(*o.address, "RTL8922AU", gousb.ClassVendorSpec, rtw89.Matches8922AU, func(u *usr.USB) error {
		if o.boot || o.phy {
			boot := rtw89.Boot
			stage := "WLAN and baseband booted"
			if o.phy {
				boot = rtw89.BootPHY
				stage = "MAC and RF programmed, channel 36 and 1 synthesizers verified"
			}
			f, err := boot(ctx, u)
			if err != nil {
				return err
			}
			fmt.Printf("USB %s  %s  factory MAC %s  RFE %d  crystal cap %#02x  WLAN powered down\n", *o.address, stage, f.Address, f.RFE, f.CrystalCap)
			return nil
		}
		b, err := rtw89.Inspect(ctx, u)
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8922AU cut %d  analog cut %d  hardware ID %02x  analog ID %04x  firmware status %d\n", *o.address, b.Cut, b.AnalogCut, b.HardwareID, b.AnalogID, b.FirmwareStatus)
		fw, err := rtw89.FirmwareForCut(b.Cut)
		if err != nil {
			return err
		}
		fmt.Printf("Firmware image %d.%d.%d.%d  cut %d  %d WLAN and %d baseband sections\n", fw.Version[0], fw.Version[1], fw.Version[2], fw.Version[3], fw.Cut, fw.WLANSections, fw.BBSections)
		if sample {
			return sampleRTWMonitor(ctx, duration, func(window context.Context, onFrame func(usr.Frame)) error { return rtw89.Sample(window, u, onFrame) })
		}
		return nil
	})
}
