//go:build linux

package wifi

import (
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network"

	"github.com/evilsocket/islazy/tui"
)

// showRogue renders the rogue AP status: configuration and the list of
// connected clients with their traffic.
func (mod *WiFiModule) showRogue() error {
	if !mod.rogue.running.Load() || mod.rogue.ap == nil {
		return errNotRunning
	}

	ap := mod.rogue.ap

	fmt.Fprintf(mod.Session.Events.Stdout, "\nrogue AP %s (%s) on channel %d (%s)\n\n",
		tui.Bold(ap.SSIDFor(network.BroadcastHw)),
		tui.Green(ap.BSSID().String()),
		ap.Channel(),
		ap.Encryption())

	clients := ap.Clients()
	if len(clients) == 0 {
		fmt.Fprintf(mod.Session.Events.Stdout, "no clients connected.\n\n")
		return nil
	}

	rows := make([][]string, 0, len(clients))
	for _, cl := range clients {
		vendor := network.ManufLookup(cl.MAC)
		if vendor == "" {
			// no OUI hit: fall back to the association-IE fingerprint when it
			// identifies the vendor family
			switch cl.Family {
			case "apple":
				vendor = "Apple (association-IE fingerprint)"
			}
		}
		if vendor == "" {
			// locally administered (randomized) address — iOS and Android
			// both default to one per network
			if hw, err := net.ParseMAC(cl.MAC); err == nil && len(hw) > 0 && hw[0]&0x02 != 0 {
				vendor = tui.Dim("<randomized>")
			}
		}
		ip := cl.IP
		if ip == "" {
			ip = "-"
		}
		family := cl.Family
		if family == "" {
			family = "-"
		}
		state := "awake"
		if cl.Asleep {
			state = "sleeping"
		}
		rows = append(rows, []string{
			cl.MAC,
			vendor,
			cl.SSID,
			ip,
			fmt.Sprintf("%s / %s", formatBytes(cl.RxBytes), formatBytes(cl.TxBytes)),
			family,
			state,
			fmt.Sprintf("%s ago", time.Since(cl.LastSeen).Round(time.Second)),
		})
	}

	tui.Table(mod.Session.Events.Stdout,
		[]string{"Client", "Vendor", "SSID", "IP", "RX / TX", "Family", "State", "Last Seen"},
		rows)

	fmt.Fprintln(mod.Session.Events.Stdout)
	mod.Session.Refresh()
	return nil
}

func formatBytes(n uint64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f kB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
