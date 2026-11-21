// Command wifiprobe brings up a userland WiFi radio and prints what it sees.
//
// It exists to debug chip bring-up without starting a whole bettercap session:
//
//	go run -tags usbwifi ./cmd/wifiprobe -iface usb0 -timeout 10s
//
// Without the usbwifi build tag no chip driver is registered and the probe
// exits with a clear error.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gopacket/gopacket"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/packets"
)

func main() {
	iface := flag.String("iface", "usb0", "radio spec: usb0, usb1, usb:VID:PID")
	timeout := flag.Duration("timeout", 10*time.Second, "how long to listen for frames")
	list := flag.Bool("list", false, "list supported devices and exit")
	flag.Parse()

	if *list {
		devs := usr.Devices()
		if len(devs) == 0 {
			fmt.Println("no userland drivers registered (build with -tags usbwifi)")
			return
		}
		for _, d := range devs {
			fmt.Printf("%04x:%04x\t%s\n", d.VID, d.PID, d.Info.Name)
		}
		return
	}

	radio, err := network.NewRadio(*iface)
	if err != nil {
		fail("could not create radio: %v", err)
	}

	start := time.Now()
	if err = radio.Prepare(); err != nil {
		fail("could not prepare radio: %v", err)
	}
	fmt.Printf("[+] %s ready in %s: %s (%s)\n",
		radio.Name(), time.Since(start).Round(time.Millisecond),
		radio.Endpoint().HwAddress, radio.Caps())

	handle, err := radio.Open()
	if err != nil {
		fail("could not open radio: %v", err)
	}
	defer radio.Close()

	fmt.Printf("[+] monitor mode up, listening for %s ...\n", *timeout)

	src := gopacket.NewPacketSource(handle, handle.LinkType())
	deadline := time.After(*timeout)

	frames, bssids := 0, 0
	seen := map[string]bool{}

	for {
		select {
		case <-deadline:
			fmt.Printf("[+] %d frames, %d BSSIDs\n", frames, bssids)
			return
		default:
		}

		packet, err := src.NextPacket()
		if err != nil {
			fail("read error: %v", err)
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

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[!] "+format+"\n", args...)
	os.Exit(1)
}
