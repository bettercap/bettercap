package wifi

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bettercap/bettercap/v2/modules/net_recon"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/dustin/go-humanize"

	"github.com/evilsocket/islazy/ops"
	"github.com/evilsocket/islazy/tui"
)

func (mod *WiFiModule) selectedAP() *network.AccessPoint {
	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()
	return mod.ap
}

func (mod *WiFiModule) getRow(station *network.Station) ([]string, bool) {
	snapshot := station.Snapshot()
	rssi := network.ColorRSSI(int(snapshot.RSSI))
	bssid := snapshot.HwAddress
	sinceStarted := time.Since(mod.Session.StartedAt)
	sinceFirstSeen := time.Since(snapshot.FirstSeen)
	if sinceStarted > (net_recon.JustJoinedTimeInterval*2) && sinceFirstSeen <= net_recon.JustJoinedTimeInterval {
		// if endpoint was first seen in the last 10 seconds
		bssid = tui.Bold(bssid)
	}

	seen := snapshot.LastSeen.Format("15:04:05")
	sinceLastSeen := time.Since(snapshot.LastSeen)
	if sinceStarted > net_recon.AliveTimeInterval && sinceLastSeen <= net_recon.AliveTimeInterval {
		// if endpoint seen in the last 10 seconds
		seen = tui.Bold(seen)
	} else if sinceLastSeen > net_recon.PresentTimeInterval {
		// if endpoint not  seen in the last 60 seconds
		seen = tui.Dim(seen)
	}

	ssid := ops.Ternary(snapshot.Hostname == "<hidden>", tui.Dim(snapshot.Hostname), snapshot.Hostname).(string)

	encryption := snapshot.Encryption
	if len(snapshot.Cipher) > 0 {
		encryption = fmt.Sprintf("%s (%s, %s)", snapshot.Encryption, snapshot.Cipher, snapshot.Authentication)
	}

	if encryption == "OPEN" || encryption == "" {
		encryption = tui.Green("OPEN")
		ssid = tui.Green(ssid)
		bssid = tui.Green(bssid)
	} else {
		// this is ugly, but necessary in order to have this
		// method handle both access point and clients
		// transparently
		if ap, found := mod.Session.WiFi.Get(snapshot.HwAddress); found && ap.HasKeyMaterial() {
			encryption = tui.Red(encryption)
		}
	}

	sent := ops.Ternary(snapshot.Sent > 0, humanize.Bytes(snapshot.Sent), "").(string)
	recvd := ops.Ternary(snapshot.Received > 0, humanize.Bytes(snapshot.Received), "").(string)

	mod.chanLock.Lock()
	include := mod.source != "" || len(mod.frequencies) == 0 || slices.Contains(mod.frequencies, snapshot.Frequency)
	apSelected := mod.ap != nil
	mod.chanLock.Unlock()

	if int(snapshot.RSSI) < mod.minRSSI {
		include = false
	}

	if apSelected {
		if mod.showManuf {
			return []string{
				rssi,
				bssid,
				tui.Dim(snapshot.Vendor),
				strconv.Itoa(snapshot.Channel),
				sent,
				recvd,
				seen,
			}, include
		} else {
			return []string{
				rssi,
				bssid,
				strconv.Itoa(snapshot.Channel),
				sent,
				recvd,
				seen,
			}, include
		}
	} else {
		// this is ugly, but necessary in order to have this
		// method handle both access point and clients
		// transparently
		clients := ""
		if ap, found := mod.Session.WiFi.Get(snapshot.HwAddress); found {
			if ap.NumClients() > 0 {
				clients = strconv.Itoa(ap.NumClients())
			}
		}

		wps := ""
		if len(snapshot.WPS) > 0 {
			wpsInfo := snapshot.WPS
			if ver, found := wpsInfo["Version"]; found {
				wps = ver
			} else {
				wps = "✔"
			}

			if state, found := wpsInfo["State"]; found {
				if state == "Not Configured" {
					wps += " (not configured)"
				}
			}

			wps = tui.Dim(tui.Yellow(wps))
		}

		if mod.showManuf {
			return []string{
				rssi,
				bssid,
				tui.Dim(snapshot.Vendor),
				ssid,
				encryption,
				wps,
				strconv.Itoa(snapshot.Channel),
				clients,
				sent,
				recvd,
				seen,
			}, include
		} else {
			return []string{
				rssi,
				bssid,
				ssid,
				encryption,
				wps,
				strconv.Itoa(snapshot.Channel),
				clients,
				sent,
				recvd,
				seen,
			}, include
		}
	}
}

func (mod *WiFiModule) doFilter(station *network.Station) bool {
	return mod.doFilterSnapshot(station.Snapshot())
}

func (mod *WiFiModule) doFilterSnapshot(snapshot network.StationSnapshot) bool {
	if mod.selector.Expression == nil {
		return true
	}
	return mod.selector.Expression.MatchString(snapshot.HwAddress) ||
		mod.selector.Expression.MatchString(snapshot.Hostname) ||
		mod.selector.Expression.MatchString(snapshot.Alias) ||
		mod.selector.Expression.MatchString(snapshot.Vendor) ||
		mod.selector.Expression.MatchString(snapshot.Encryption)
}

func (mod *WiFiModule) doSelection() (err error, stations []*network.Station) {
	if err = mod.selector.Update(); err != nil {
		return
	}

	selected := mod.selectedAP()
	apSelected := selected != nil
	if apSelected {
		selectedBSSID := selected.BSSID()
		if ap, found := mod.Session.WiFi.Get(selectedBSSID); found {
			stations = ap.Clients()
		} else {
			err = fmt.Errorf("could not find station %s", selectedBSSID)
			return
		}
	} else {
		stations = mod.Session.WiFi.Stations()
	}

	type selection struct {
		station  *network.Station
		snapshot network.StationSnapshot
		clients  int
	}
	filtered := make([]selection, 0, len(stations))
	for _, station := range stations {
		snapshot := station.Snapshot()
		if mod.doFilterSnapshot(snapshot) {
			nClients := 0
			if ap, found := mod.Session.WiFi.Get(snapshot.HwAddress); found {
				nClients = ap.NumClients()
			}
			filtered = append(filtered, selection{station: station, snapshot: snapshot, clients: nClients})
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		left, right := filtered[i], filtered[j]
		if apSelected {
			// an AP's client list is always sorted by MAC: the selector
			// fields (rssi, seen, ...) reshuffle rows on every refresh
			return left.snapshot.HwAddress < right.snapshot.HwAddress
		}
		switch mod.selector.SortField {
		case "seen":
			return left.snapshot.LastSeen.Before(right.snapshot.LastSeen)
		case "essid":
			if left.snapshot.Hostname == right.snapshot.Hostname {
				return left.snapshot.HwAddress < right.snapshot.HwAddress
			}
			return left.snapshot.Hostname < right.snapshot.Hostname
		case "bssid":
			return left.snapshot.HwAddress < right.snapshot.HwAddress
		case "channel":
			return left.snapshot.Frequency < right.snapshot.Frequency
		case "clients":
			if left.clients == right.clients {
				return left.snapshot.HwAddress < right.snapshot.HwAddress
			}
			return left.clients < right.clients
		case "encryption":
			if left.snapshot.Encryption == right.snapshot.Encryption {
				return left.snapshot.HwAddress < right.snapshot.HwAddress
			}
			return left.snapshot.Encryption < right.snapshot.Encryption
		case "sent":
			return left.snapshot.Sent < right.snapshot.Sent
		case "rcvd":
			return left.snapshot.Received < right.snapshot.Received
		default:
			if left.snapshot.RSSI == right.snapshot.RSSI {
				return left.snapshot.HwAddress < right.snapshot.HwAddress
			}
			// every other field sorts ascending here and gets flipped below when
			// selector.Sort == "desc"; RSSI used '>' as its "ascending" base, which
			// made it sort strongest-first by default and weakest-first on "desc" -
			// backwards from what every other column does and from what "desc" means.
			return left.snapshot.RSSI < right.snapshot.RSSI
		}
	})

	// default is asc
	if mod.selector.Sort == "desc" {
		// from https://github.com/golang/go/wiki/SliceTricks
		for i := len(filtered)/2 - 1; i >= 0; i-- {
			opp := len(filtered) - 1 - i
			filtered[i], filtered[opp] = filtered[opp], filtered[i]
		}
	}

	stations = make([]*network.Station, len(filtered))
	for i, item := range filtered {
		stations[i] = item.station
	}

	if mod.selector.Limit > 0 {
		limit := mod.selector.Limit
		max := len(stations)
		if limit > max {
			limit = max
		}
		stations = stations[0:limit]
	}

	return
}

func (mod *WiFiModule) colDecorate(colNames []string, name string, dir string) {
	for i, c := range colNames {
		if c == name {
			colNames[i] += " " + dir
			break
		}
	}
}

func (mod *WiFiModule) colNames(nrows int) []string {
	columns := []string(nil)

	if selected := mod.selectedAP(); selected == nil {
		if mod.showManuf {
			columns = []string{"RSSI", "BSSID", "Manufacturer", "SSID", "Encryption", "WPS", "Ch", "Clients", "Sent", "Recvd", "Seen"}
		} else {
			columns = []string{"RSSI", "BSSID", "SSID", "Encryption", "WPS", "Ch", "Clients", "Sent", "Recvd", "Seen"}
		}
	} else if nrows > 0 {
		if mod.showManuf {
			columns = []string{"RSSI", "BSSID", "Manufacturer", "Ch", "Sent", "Recvd", "Seen"}
		} else {
			columns = []string{"RSSI", "BSSID", "Ch", "Sent", "Recvd", "Seen"}
		}
		mod.Printf("\n%s clients:\n", selected.BSSID())
	} else {
		mod.Printf("\nNo authenticated clients detected for %s.\n", selected.BSSID())
	}

	if columns != nil {
		switch mod.selector.SortField {
		case "seen":
			mod.colDecorate(columns, "Seen", mod.selector.SortSymbol)
		case "essid":
			mod.colDecorate(columns, "SSID", mod.selector.SortSymbol)
		case "bssid":
			mod.colDecorate(columns, "BSSID", mod.selector.SortSymbol)
		case "channel":
			mod.colDecorate(columns, "Ch", mod.selector.SortSymbol)
		case "clients":
			mod.colDecorate(columns, "Clients", mod.selector.SortSymbol)
		case "encryption":
			mod.colDecorate(columns, "Encryption", mod.selector.SortSymbol)
		case "sent":
			mod.colDecorate(columns, "Sent", mod.selector.SortSymbol)
		case "rcvd":
			mod.colDecorate(columns, "Recvd", mod.selector.SortSymbol)
		case "rssi":
			mod.colDecorate(columns, "RSSI", mod.selector.SortSymbol)
		}
	}

	return columns
}

func (mod *WiFiModule) showStatusBar() {
	name := ""
	if mod.iface != nil {
		name = mod.iface.Name()
	} else if _, configured := mod.StringParam("wifi.interface"); configured != "" {
		name = configured
	} else if mod.Session.Interface != nil {
		name = mod.Session.Interface.Name()
	}
	parts := []string{
		fmt.Sprintf("%s (ch. %d)", name, network.GetInterfaceChannel(name)),
		fmt.Sprintf("%s %s", tui.Red("↑"), humanize.Bytes(mod.Session.Queue.Stats.Sent)),
		fmt.Sprintf("%s %s", tui.Green("↓"), humanize.Bytes(mod.Session.Queue.Stats.Received)),
		fmt.Sprintf("%d pkts", mod.Session.Queue.Stats.PktReceived),
	}

	if nErrors := mod.Session.Queue.Stats.Errors; nErrors > 0 {
		parts = append(parts, fmt.Sprintf("%d errs", nErrors))
	}

	if nHandshakes := mod.Session.WiFi.NumHandshakes(); nHandshakes > 0 {
		parts = append(parts, fmt.Sprintf("%d handshakes", nHandshakes))
	}

	mod.Printf("\n%s\n\n", strings.Join(parts, " / "))
}

func (mod *WiFiModule) Show() (err error) {
	var stations []*network.Station
	if err, stations = mod.doSelection(); err != nil {
		return
	}

	if err, mod.showManuf = mod.BoolParam("wifi.show.manufacturer"); err != nil {
		return err
	}

	rows := make([][]string, 0)
	for _, s := range stations {
		if row, include := mod.getRow(s); include {
			rows = append(rows, row)
		}
	}
	nrows := len(rows)
	if nrows > 0 {
		tui.Table(mod.Session.Events.Stdout, mod.colNames(nrows), rows)
	}

	mod.showStatusBar()

	if mod.Session.Input != nil {
		mod.Session.Refresh()
	}

	return nil
}

func (mod *WiFiModule) ShowWPS(bssid string) (err error) {
	if mod.Running() == false {
		return session.ErrAlreadyStopped(mod.Name())
	}

	toShow := []*network.Station{}
	if bssid == network.BroadcastMac {
		for _, station := range mod.Session.WiFi.List() {
			if station.HasWPS() {
				toShow = append(toShow, station.Station())
			}
		}
	} else {
		if station, found := mod.Session.WiFi.Get(bssid); found {
			if station.HasWPS() {
				toShow = append(toShow, station.Station())
			}
		}
	}

	if len(toShow) == 0 {
		return fmt.Errorf("no WPS enabled access points matched the criteria")
	}

	sort.Slice(toShow, func(i, j int) bool { return toShow[i].BSSID() < toShow[j].BSSID() })

	colNames := []string{"Name", "Value"}

	for _, station := range toShow {
		ssid := ops.Ternary(station.ESSID() == "<hidden>", tui.Dim(station.ESSID()), station.ESSID()).(string)

		rows := [][]string{
			{tui.Green("essid"), ssid},
			{tui.Green("bssid"), station.BSSID()},
		}

		wpsInfo := station.WPSInfo()
		keys := []string{}
		for name := range wpsInfo {
			keys = append(keys, name)
		}
		sort.Strings(keys)

		for _, name := range keys {
			rows = append(rows, []string{
				tui.Green(name),
				tui.Yellow(wpsInfo[name]),
			})
		}

		tui.Table(mod.Session.Events.Stdout, colNames, rows)
	}

	return nil
}

func (mod *WiFiModule) showRadios() error {
	radios, scanErr := usr.AttachedRadios()
	if len(radios) != 0 {
		rows := make([][]string, 0, len(radios))
		for _, radio := range radios {
			selector := fmt.Sprintf("usb%d", radio.Index)
			if scanErr != nil {
				selector = fmt.Sprintf("usb:%04x:%04x", radio.VID, radio.PID)
			}
			rows = append(rows, []string{
				selector,
				fmt.Sprintf("%04x:%04x", radio.VID, radio.PID),
				radio.Name,
				fmt.Sprintf("%d:%d", radio.Bus, radio.Address),
			})
		}
		tui.Table(mod.Session.Events.Stdout, []string{"wifi.interface", "VID:PID", "Driver", "Bus:Address"}, rows)
	}
	return scanErr
}
