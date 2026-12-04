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
)

type options8822BU struct {
	list               bool
	inspect, boot, phy string
}

func add8822BUFlags(fs *flag.FlagSet) *options8822BU {
	o := new(options8822BU)
	fs.BoolVar(&o.list, "list-rtl8822bu", false, "list attached RTL8822BU USB addresses")
	fs.StringVar(&o.inspect, "inspect-rtl8822bu", "", "read RTL8822BU factory settings at decimal BUS:ADDRESS (add -timeout to sample an active monitor)")
	fs.StringVar(&o.boot, "boot-rtl8822bu", "", "verify RTL8822BU firmware boot at decimal BUS:ADDRESS and power down")
	fs.StringVar(&o.phy, "phy-rtl8822bu", "", "boot firmware, initialize and verify both RTL8822BU radio paths at decimal BUS:ADDRESS, then power down")
	return o
}

func (o *options8822BU) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	var inspect, boot, phy, sample bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "inspect-rtl8822bu":
			inspect = true
		case "boot-rtl8822bu":
			boot = true
		case "phy-rtl8822bu":
			phy = true
		case "timeout":
			sample = true
		}
	})
	if !o.list && !inspect && !boot && !phy {
		return false, nil
	}
	n := 1
	if inspect && sample {
		n++
	}
	if fs.NFlag() != n || fs.NArg() != 0 {
		return true, errors.New("use one RTL8822BU diagnostic; -timeout requires -inspect-rtl8822bu")
	}
	if sample && duration <= 0 {
		return true, errors.New("RTL8822BU sample duration must be positive")
	}
	if o.list {
		return true, listAdapters("RTL8822BU", rtw88.Matches8822BU)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	address := o.inspect
	if boot {
		address = o.boot
	} else if phy {
		address = o.phy
	}
	return true, withAdapter(address, "RTL8822BU", rtw88.Matches8822BU, func(u *usr.USB) error {
		var board rtw88.Board
		var err error
		if boot || phy {
			var major, minor uint16
			check := rtw88.CheckFirmware8822BU
			if phy {
				check = rtw88.CheckPHY8822BU
			}
			board, major, minor, err = check(ctx, u)
			if err == nil {
				fmt.Printf("Firmware %d.%d reached MCU ready, card powered down\n", major, minor)
				if phy {
					fmt.Println("Loaded MAC and baseband tables, verified RF paths A and B")
				}
			}
		} else {
			board, err = rtw88.Inspect8822BU(ctx, u)
		}
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  RTL8822BU cut %d  ROM %d  RFE %d  crystal %#02x  MAC %s\n", address, board.Cut, board.ROM, board.RFE, board.CrystalCap, board.MAC)
		if !sample {
			return nil
		}
		return sampleRTWMonitor(ctx, duration, func(window context.Context, onFrame func(usr.Frame)) error {
			return rtw88.Sample8822BU(window, u, onFrame)
		})
	})
}

func sampleRTWMonitor(ctx context.Context, duration time.Duration, sample func(context.Context, func(usr.Frame)) error) error {
	window, cancel := context.WithTimeout(ctx, duration)
	defer cancel()
	count := 0
	err := sample(window, func(f usr.Frame) {
		if count == 0 {
			freq := ""
			if f.Freq > 0 {
				freq = fmt.Sprintf("  %d MHz", f.Freq)
			}
			fmt.Printf("First monitor frame%s  %d dBm  %d bytes\n", freq, f.RSSI, len(f.MPDU))
		}
		count++
	})
	if errors.Is(err, context.DeadlineExceeded) && window.Err() == context.DeadlineExceeded {
		fmt.Printf("%d monitor frames in %s\n", count, duration)
		return nil
	}
	return err
}
