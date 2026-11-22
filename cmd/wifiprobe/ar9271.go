package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/chips/ar9271"
	"github.com/google/gousb"
)

type ar9271Options struct {
	list          bool
	boot, inspect string
}

func addAR9271Flags(fs *flag.FlagSet) *ar9271Options {
	var opt ar9271Options
	fs.BoolVar(&opt.list, "list-ar9271", false, "list AR9271 USB addresses for firmware bring-up")
	fs.StringVar(&opt.boot, "boot-ar9271", "", "download firmware to a freshly powered AR9271 at decimal BUS:ADDRESS and read its board identity")
	fs.StringVar(&opt.inspect, "inspect-ar9271", "", "inspect an AR9271 with running firmware at decimal BUS:ADDRESS; add -timeout to sample an active monitor")
	return &opt
}

func (opt *ar9271Options) run(fs *flag.FlagSet, timeout time.Duration, channel int) (bool, error) {
	var boot, inspect, sample, tune bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "boot-ar9271":
			boot = true
		case "inspect-ar9271":
			inspect = true
		case "timeout":
			sample = true
		case "channel":
			tune = true
		}
	})
	if !opt.list && !boot && !inspect {
		return false, nil
	}
	n := 1
	if sample && (inspect || boot) {
		n++
	}
	if tune && boot {
		n++
	}
	if fs.NArg() != 0 || fs.NFlag() != n {
		return true, errors.New("use one AR9271 diagnostic; -channel requires -boot-ar9271")
	}
	if opt.list {
		return true, listAdapters("AR9271", ar9271.Matches)
	}
	if tune && (channel < 1 || channel > 14) {
		return true, errors.New("AR9271 requires channel 1 through 14")
	}
	if !tune {
		channel = 1
	}
	if (sample || tune) && timeout <= 0 {
		return true, errors.New("AR9271 receive sample requires a positive timeout")
	}
	if !sample && !tune {
		timeout = 0
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if boot {
		return true, probeAR9271(ctx, opt.boot, true, timeout, channel)
	}
	return true, probeAR9271(ctx, opt.inspect, false, timeout, 0)
}

func probeAR9271(ctx context.Context, address string, cold bool, sample time.Duration, channel int) error {
	inspect := func(u *usr.USB) error {
		adapter, err := ar9271.Attach(ctx, u, cold)
		if err != nil {
			return err
		}
		board := adapter.Board
		d := u.Dev.Desc
		fmt.Printf("USB %d:%d  AR9271 revision %d  firmware %d.%d  EEPROM %#04x  MAC %s  RX mask %#x  TX mask %#x\n", d.Bus, d.Address, board.Revision, board.FirmwareMajor, board.FirmwareMinor, board.EEPROMVersion, board.MAC, board.RXMask, board.TXMask)
		if sample > 0 {
			var receiver *ar9271.Receiver
			if cold {
				receiver, err = adapter.StartMonitor(ctx, channel)
			} else {
				receiver, err = ar9271.OpenReceiver(ctx, u)
			}
			if err != nil {
				return err
			}
			return errors.Join(sampleAR9271(ctx, receiver, sample), receiver.Close())
		}
		return nil
	}
	if !cold {
		return withAdapter(address, "AR9271", ar9271.Matches, inspect)
	}
	var original gousb.DeviceDesc
	err := withAdapter(address, "AR9271", ar9271.Matches, func(u *usr.USB) error {
		original = *u.Dev.Desc
		original.Path = slices.Clone(original.Path)
		return ar9271.Download(ctx, u)
	})
	if err != nil {
		return err
	}
	// Firmware boot can recreate the USB device at a different address on the same port.
	lookup, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-lookup.Done():
			return fmt.Errorf("waiting for AR9271 at the original USB port: %w", lookup.Err())
		case <-tick.C:
			claimed := false
			err := withMatchingAdapter("AR9271", 0, func(d *gousb.DeviceDesc) bool { return usr.SameUSBPort(&original, d) }, func(u *usr.USB) error {
				claimed = true
				return inspect(u)
			})
			if errors.Is(err, usr.ErrUSBRestart) || (!claimed && (errors.Is(err, errAdapterAbsent) || errors.Is(err, gousb.ErrorNoDevice))) {
				continue
			}
			return err
		}
	}
}

func sampleAR9271(ctx context.Context, receiver *ar9271.Receiver, duration time.Duration) error {
	sample, cancel := context.WithTimeout(ctx, duration)
	defer cancel()
	var count int
	err := receiver.Run(sample, func(frame usr.Frame) {
		if count == 0 {
			fmt.Printf("First monitor frame  %d MHz  %d dBm  %d bytes\n", frame.Freq, frame.RSSI, len(frame.MPDU))
		}
		count++
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.DeadlineExceeded) && sample.Err() == context.DeadlineExceeded {
		fmt.Printf("%d monitor frames in %s\n", count, duration)
		return nil
	}
	return err
}
