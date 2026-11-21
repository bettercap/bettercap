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
	"net"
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
	prepareOnly := flag.Bool("prepare", false, "only claim the device and read its ROM, do not enter monitor mode")
	txCount := flag.Int("tx", 0, "inject N probe requests and report the hardware TX counter delta, then exit")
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

	channels, _ := radio.Channels()
	fmt.Printf("[+] %d frequencies: %v\n", len(channels), channels)

	if *prepareOnly {
		return
	}

	handle, err := radio.Open()
	if err != nil {
		fail("could not open radio: %v", err)
	}
	defer radio.Close()

	fmt.Printf("[+] monitor mode up\n")

	if *txCount > 0 {
		testTX(radio, handle, *txCount)
		return
	}

	fmt.Printf("[+] listening for %s ...\n", *timeout)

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

// testTX injects harmless probe requests (nobody acts on them) and compares
// the chip's TX frame counter before and after, which validates the whole
// descriptor/TXWI/endpoint path without needing a second sniffer.
func testTX(radio network.Radio, handle network.Handle, count int) {
	type statser interface {
		TXCount() (uint64, error)
	}

	stats, ok := radio.(statser)
	if !ok {
		fail("this radio does not expose TX counters")
	}

	before, err := stats.TXCount()
	if err != nil {
		fail("could not read TX counter: %v", err)
	}

	src, _ := net.ParseMAC("02:00:ba:dc:0f:ee")
	injected := 0

	for i := 0; i < count; i++ {
		if err, pkt := packets.NewDot11ProbeRequest(src, uint16(i), "bettercap-tx-test", 1); err != nil {
			fail("could not build probe request: %v", err)
			break
		} else if err := handle.WritePacketData(pkt); err != nil {
			fail("injection failed: %v", err)
		}
		injected++
		time.Sleep(50 * time.Millisecond)
	}

	time.Sleep(500 * time.Millisecond)

	after, err := stats.TXCount()
	if err != nil {
		fail("could not read TX counter: %v", err)
	}

	fmt.Printf("[+] injected %d frames, chip TX counter delta: %d (before %d, after %d)\n",
		injected, after-before, before, after)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[!] "+format+"\n", args...)
	os.Exit(1)
}
