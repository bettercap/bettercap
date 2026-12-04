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
	"github.com/bettercap/bettercap/v2/network/usr/chips/mt792x"
	"github.com/google/gousb"
)

type options792x struct {
	list          bool
	inspect, boot *string
}

func add792xFlags(fs *flag.FlagSet) *options792x {
	o := new(options792x)
	fs.BoolVar(&o.list, "list-mt792x", false, "list attached MT7921AU and MT7925AU USB devices")
	fs.Func("inspect-mt792x", "read the board at decimal BUS:ADDRESS (add -timeout to sample a running monitor)", func(s string) error { o.inspect = &s; return nil })
	fs.Func("boot-mt792x", "verify firmware startup on the board at decimal BUS:ADDRESS", func(s string) error { o.boot = &s; return nil })
	return o
}

func (o *options792x) run(fs *flag.FlagSet, duration time.Duration) (bool, error) {
	if !o.list && o.inspect == nil && o.boot == nil {
		return false, nil
	}
	sample := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			sample = true
		}
	})
	flags := 1
	if sample && o.inspect != nil && duration > 0 {
		flags++
	}
	if fs.NArg() != 0 || fs.NFlag() != flags {
		return true, errors.New("choose one MT792x diagnostic, with an optional positive -timeout for inspection")
	}
	matches := func(vid, pid uint16) bool { return mt792x.FamilyForUSB(vid, pid) != 0 }
	const label = "MT7921AU/MT7925AU"
	if o.list {
		return true, listAdapters(label, matches)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	address := o.inspect
	if o.boot != nil {
		address = o.boot
	}
	return true, withAdapterClass(*address, label, gousb.ClassVendorSpec, matches, func(u *usr.USB) error {
		if o.boot != nil {
			b, caps, version, err := mt792x.Boot(ctx, u)
			if err != nil {
				return err
			}
			state := "resident firmware"
			if version != "" {
				state = "firmware " + version + ", WLAN reset"
			}
			fmt.Printf("USB %s  %s rev %02x  %s  MAC %s  receive antenna mask %#x\n", *address, b.Family, b.Revision, state, caps.MAC, caps.AntennaMask)
			return nil
		}
		board, err := mt792x.Inspect(u)
		if err != nil {
			return err
		}
		fmt.Printf("USB %s  %s  silicon %04x  rev %02x  firmware power bits %#x\n", *o.inspect, board.Family, uint16(board.Family), board.Revision, board.PowerState)
		if board.PowerState != 3 {
			if sample {
				return errors.New("sampling requires a running MT792x monitor")
			}
			return nil
		}
		caps, err := mt792x.QueryCapabilities(ctx, u, board)
		if err != nil {
			return err
		}
		fmt.Printf("MAC %s  receive antenna mask %#x  2.4 GHz %t  5 GHz %t  6 GHz %t\n", caps.MAC, caps.AntennaMask, caps.Band2GHz, caps.Band5GHz, caps.Band6GHz)
		if !sample {
			return nil
		}
		window, cancel := context.WithTimeout(ctx, duration)
		defer cancel()
		count := 0
		err = mt792x.Sample(window, u, board, caps, func(f usr.Frame) {
			if count == 0 {
				fmt.Printf("First monitor frame  %d dBm  %d bytes\n", f.RSSI, len(f.MPDU))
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
