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
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtl8812au"
)

type options8814AU struct {
	list, boot, phy bool
	address         *string
}

func add8814AUFlags(fs *flag.FlagSet) *options8814AU {
	o := new(options8814AU)
	fs.BoolVar(&o.list, "list-rtl8814au", false, "list attached RTL8814AU USB addresses")
	fs.Func("inspect-rtl8814au", "read RTL8814AU factory settings at decimal BUS:ADDRESS (add -timeout to sample a configured monitor)", func(addr string) error {
		o.address = &addr
		return nil
	})
	fs.Func("boot-rtl8814au", "verify cold RTL8814AU firmware startup at decimal BUS:ADDRESS and power down", func(addr string) error {
		o.address, o.boot = &addr, true
		return nil
	})
	fs.Func("phy-rtl8814au", "check RTL8814AU firmware, baseband and four radio paths at decimal BUS:ADDRESS, then power down", func(addr string) error {
		o.address, o.phy = &addr, true
		return nil
	})
	return o
}

func (o *options8814AU) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	if !o.list && o.address == nil {
		return false, nil
	}
	sample := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			sample = true
		}
	})
	n := 1
	if o.address != nil && !o.boot && !o.phy && sample {
		n++
	}
	if fs.NFlag() != n || fs.NArg() != 0 {
		return true, errors.New("choose one RTL8814AU diagnostic, with optional -timeout for inspection")
	}
	if o.list {
		return true, listAdapters("RTL8814AU", rtl8812au.Matches8814AU)
	}
	if sample && duration <= 0 {
		return true, errors.New("RTL8814AU sample duration must be positive")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return true, withAdapter(*o.address, "RTL8814AU", rtl8812au.Matches8814AU, func(u *usr.USB) error {
		var b rtl8812au.Board8814AU
		var err error
		if o.boot || o.phy {
			var major, minor uint16
			check := rtl8812au.CheckFirmware8814AU
			if o.phy {
				check = rtl8812au.CheckPHY8814AU
			}
			b, major, minor, err = check(ctx, u)
			if err == nil {
				fmt.Printf("Firmware %d.%d reached MCU ready, card powered down\n", major, minor)
				if o.phy {
					fmt.Println("Verified baseband programming and RF paths A through D")
				}
			}
		} else {
			b, err = rtl8812au.Inspect8814AU(ctx, u)
		}
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8814AU cut %d  RFE %d  RX paths %d  antenna %#02x  crystal %#02x  thermal %#02x  autoload %t  MAC %s\n", *o.address, b.Cut, b.RFE, b.RXPaths, b.Antenna, b.CrystalCap, b.Thermal, b.Autoload, b.MAC)
		if !sample {
			return nil
		}
		window, cancel := context.WithTimeout(ctx, duration)
		defer cancel()
		count := 0
		err = rtl8812au.Sample8814AU(window, u, func(f usr.Frame) {
			if count == 0 {
				fmt.Printf("First monitor frame  %d MHz  %d dBm  %d bytes\n", f.Freq, f.RSSI, len(f.MPDU))
			}
			count++
		})
		if errors.Is(err, context.DeadlineExceeded) && window.Err() == context.DeadlineExceeded {
			fmt.Printf("%d monitor frames in %s\n", count, duration)
			return nil
		}
		return err
	})
}
