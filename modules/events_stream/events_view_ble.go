//go:build !windows
// +build !windows

package events_stream

import (
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/tui"
)

func (mod *EventsStream) viewBLEEvent(output io.Writer, e session.Event) {
	switch e.Tag {
	case "ble.device.new", "ble.device.lost":
		dev := e.Data.(*network.BLEDevice)
		name := dev.Name
		if name != "" {
			name = " " + tui.Bold(name)
		}
		vend := dev.Vendor
		if vend != "" {
			vend = fmt.Sprintf(" (%s)", tui.Yellow(vend))
		}

		if e.Tag == "ble.device.new" {
			fmt.Fprintf(output, "[%s] [%s] new BLE device%s detected as %s%s %s.\n",
				e.Time.Format(mod.timeFormat),
				tui.Green(e.Tag),
				name,
				dev.Address,
				vend,
				tui.Dim(fmt.Sprintf("%d dBm", dev.RSSI)))
		} else {
			fmt.Fprintf(output, "[%s] [%s] BLE device%s %s%s lost.\n",
				e.Time.Format(mod.timeFormat),
				tui.Green(e.Tag),
				name,
				dev.Address,
				vend)
		}

	case "ble.device.connected", "ble.device.disconnected", "ble.connection.timeout":
		dev := e.Data.(*network.BLEDevice)
		name := dev.Name
		if name != "" {
			name = " " + tui.Bold(name)
		}

		switch e.Tag {
		case "ble.device.connected":
			fmt.Fprintf(output, "[%s] [%s] connected to BLE device%s %s.\n",
				e.Time.Format(mod.timeFormat),
				tui.Green(e.Tag),
				name,
				dev.Address)
		case "ble.device.disconnected":
			fmt.Fprintf(output, "[%s] [%s] disconnected from BLE device%s %s.\n",
				e.Time.Format(mod.timeFormat),
				tui.Green(e.Tag),
				name,
				dev.Address)
		default:
			fmt.Fprintf(output, "[%s] [%s] connection to BLE device%s %s timed out.\n",
				e.Time.Format(mod.timeFormat),
				tui.Green(e.Tag),
				name,
				dev.Address)
		}
	}
}
