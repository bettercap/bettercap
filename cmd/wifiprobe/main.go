// Command wifiprobe brings up a userland WiFi radio and prints what it sees.
//
// It exists to debug chip bring-up without starting a whole bettercap session:
//
//	go run ./cmd/wifiprobe -iface usb0 -timeout 10s
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/gopacket/gopacket"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/all"
	"github.com/bettercap/bettercap/v2/network/usr/chips/rtw88"
	"github.com/bettercap/bettercap/v2/packets"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "[!]", err)
		os.Exit(1)
	}
}

func run() error {
	iface := flag.String("iface", "usb0", "radio spec: usb0, usb1, usb:VID:PID")
	timeout := flag.Duration("timeout", 10*time.Second, "how long to listen for frames")
	list := flag.Bool("list", false, "list supported devices and exit")
	inspect := flag.Bool("inspect-mt7612", false, "inspect attached MT7612U reference adapters (0e8d:7612) using read-only USB requests")
	boot := flag.String("boot-mt7612", "", "start firmware on one MT7612U reference adapter at USB BUS:ADDRESS")
	ar9271Options := addAR9271Flags(flag.CommandLine)
	rtl8822buOptions := add8822BUFlags(flag.CommandLine)
	rtl8814auOptions := add8814AUFlags(flag.CommandLine)
	list8821cu := flag.Bool("list-rtl8821cu", false, "list attached RTL8821CU WLAN USB addresses")
	var inspect8821cu, boot8821cu *string
	flag.Func("boot-rtl8821cu", "boot RTL8821CU firmware, read the package report at decimal BUS:ADDRESS, then power down", func(addr string) error { boot8821cu = &addr; return nil })
	flag.Func("inspect-rtl8821cu", "read factory settings from one RTL8821CU WLAN interface at decimal BUS:ADDRESS", func(addr string) error { inspect8821cu = &addr; return nil })
	list8812 := flag.Bool("list-rtl8812", false, "list connected RTL8812AU USB addresses for firmware bring-up")
	var boot8812 *string
	flag.Func("boot-rtl8812", "boot firmware on one RTL8812AU at decimal USB BUS:ADDRESS", func(address string) error {
		boot8812 = &address
		return nil
	})
	prepareOnly := flag.Bool("prepare", false, "only claim the device and read its ROM, do not enter monitor mode")
	channel := flag.Int("channel", 0, "listen or send diagnostic probes on this channel (default: driver startup channel)")
	txCount := flag.Int("tx", 0, "inject N probe requests and report the hardware TX counter delta, then exit")
	flag.Parse()

	if handled, err := rtl8814auOptions.run(flag.CommandLine, *timeout); handled {
		return err
	}
	if handled, err := rtl8822buOptions.run(flag.CommandLine, *timeout); handled {
		return err
	}
	if handled, err := ar9271Options.run(flag.CommandLine, *timeout, *channel); handled {
		return err
	}
	if *list8821cu || inspect8821cu != nil || boot8821cu != nil {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			return errors.New("choose a standalone RTL8821CU diagnostic")
		}
		if *list8821cu {
			return listAdapters("RTL8821CU", rtw88.Matches8821CU)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		if boot8821cu != nil {
			return probe8821CU(ctx, *boot8821cu, true)
		}
		return probe8821CU(ctx, *inspect8821cu, false)
	}
	if *list8812 {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			return errors.New("-list-rtl8812 is a standalone USB listing")
		}
		return listRTL8812()
	}
	if boot8812 != nil {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			return errors.New("-boot-rtl8812 takes a single USB BUS:ADDRESS")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return bootRTL8812(ctx, *boot8812)
	}
	if *boot != "" {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			return errors.New("-boot-mt7612 takes a single USB BUS:ADDRESS")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return bootMT7612(ctx, *boot)
	}
	if *inspect {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			return errors.New("-inspect-mt7612 is a standalone inspection of all matching adapters")
		}
		return inspectMT7612()
	}

	if *list {
		devs := usr.Devices()
		if len(devs) == 0 {
			fmt.Println("no userland drivers registered")
			return nil
		}
		for _, d := range devs {
			fmt.Printf("%04x:%04x\t%s\n", d.VID, d.PID, d.Info.Name)
		}
		return nil
	}

	radio, err := network.NewRadio(*iface)
	if err != nil {
		return fmt.Errorf("could not create radio: %v", err)
	}

	start := time.Now()
	if err = radio.Prepare(); err != nil {
		return fmt.Errorf("could not prepare radio: %v", err)
	}
	fmt.Printf("[+] %s ready in %s: %s (%s)\n",
		radio.Name(), time.Since(start).Round(time.Millisecond),
		radio.Endpoint().HwAddress, radio.Caps())

	channels, _ := radio.Channels()
	fmt.Printf("[+] %d frequencies: %v\n", len(channels), channels)

	defer radio.Close()
	if *prepareOnly {
		return nil
	}

	handle, err := radio.Open()
	if err != nil {
		return fmt.Errorf("could not open radio: %v", err)
	}

	if *channel != 0 {
		if err := radio.SetChannel(*channel); err != nil {
			return fmt.Errorf("could not tune channel %d: %v", *channel, err)
		}
	}
	fmt.Printf("[+] monitor mode up\n")

	if *txCount > 0 {
		return testTX(radio, handle, *txCount, *channel)
	}

	fmt.Printf("[+] listening for %s ...\n", *timeout)

	src := gopacket.NewPacketSource(handle, handle.LinkType())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	packetsIn := src.PacketsCtx(ctx)
	deadline := time.After(*timeout)

	frames, bssids := 0, 0
	seen := map[string]bool{}

	for {
		var packet gopacket.Packet
		select {
		case <-deadline:
			fmt.Printf("[+] %d frames, %d BSSIDs\n", frames, bssids)
			return nil
		case p, ok := <-packetsIn:
			if !ok {
				return errors.New("capture stream closed")
			}
			packet = p
		}
		frames++

		ok, radiotap, dot11 := packets.Dot11Parse(packet)
		if !ok {
			continue
		}

		bssid := dot11.Address3.String()
		if seen[bssid] {
			continue
		}

		ok, ssid := packets.Dot11ParseIDSSID(packet)
		if !ok || ssid == "" {
			continue
		}

		seen[bssid] = true
		bssids++

		rssi := int8(0)
		freq := 0
		if radiotap != nil && len(radiotap.RadioTapValues) > 0 {
			rssi = radiotap.RadioTapValues[0].DBMAntennaSignal
			freq = int(radiotap.RadioTapValues[0].ChannelFrequency)
		}

		fmt.Printf("[+] bssid=%s ssid=%q rssi=%d dBm chan=%d\n",
			bssid, ssid, rssi, network.Dot11Freq2Chan(freq))
	}
}

// testTX compares the hardware counter before and after the requested probe burst.
func testTX(radio network.Radio, handle network.Handle, count, channel int) error {
	type statser interface {
		TXCount() (uint64, error)
	}

	stats, ok := radio.(statser)
	if !ok {
		return errors.New("this radio does not expose TX counters")
	}

	before, err := stats.TXCount()
	if err != nil {
		return fmt.Errorf("could not read TX counter: %v", err)
	}

	if channel == 0 {
		channel = 1
	}
	sendProbe := func(seq int) error {
		if !radio.Caps().Inject {
			prober, ok := radio.(interface{ SendDiagnosticProbe() error })
			if !ok {
				return errors.New("this radio does not support diagnostic probes")
			}
			return prober.SendDiagnosticProbe()
		}
		err, pkt := packets.NewDot11ProbeRequest(radio.Endpoint().HW, uint16(seq), "bettercap-tx-test", channel)
		if err != nil {
			return err
		}
		return handle.WritePacketData(pkt)
	}
	injected := 0
	for i := 0; i < count; i++ {
		if err := sendProbe(i); err != nil {
			return fmt.Errorf("diagnostic probe failed: %v", err)
		}
		injected++
		time.Sleep(50 * time.Millisecond)
	}

	time.Sleep(500 * time.Millisecond)

	after, err := stats.TXCount()
	if err != nil {
		return fmt.Errorf("could not read TX counter: %v", err)
	}

	if after < before {
		return fmt.Errorf("TX counter went backwards (%d to %d)", before, after)
	}
	fmt.Printf("[+] injected %d frames, chip TX counter delta: %d (before %d, after %d)\n",
		injected, after-before, before, after)
	if after == before {
		return errors.New("the hardware TX counter did not advance")
	}
	return nil
}
