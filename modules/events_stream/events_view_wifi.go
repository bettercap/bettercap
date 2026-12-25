package events_stream

import (
	"fmt"
	"io"
	"strings"

	"github.com/bettercap/bettercap/v2/modules/wifi"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/tui"
)

func (mod *EventsStream) viewWiFiApEvent(output io.Writer, e session.Event) {
	ap := e.Data.(*network.AccessPoint)
	snapshot := ap.Snapshot()
	vend := ""
	if snapshot.Vendor != "" {
		vend = fmt.Sprintf(" (%s)", snapshot.Vendor)
	}
	rssi := ""
	if snapshot.RSSI != 0 {
		rssi = fmt.Sprintf(" (%d dBm)", snapshot.RSSI)
	}

	if e.Tag == "wifi.ap.new" {
		fmt.Fprintf(output, "[%s] [%s] wifi access point %s%s detected as %s%s.\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(e.Tag),
			tui.Bold(ap.ESSID()),
			tui.Dim(tui.Yellow(rssi)),
			tui.Green(ap.BSSID()),
			tui.Dim(vend))
	} else if e.Tag == "wifi.ap.lost" {
		fmt.Fprintf(output, "[%s] [%s] wifi access point %s (%s) lost.\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(e.Tag),
			tui.Red(ap.ESSID()),
			ap.BSSID())
	} else {
		fmt.Fprintf(output, "[%s] [%s] %s\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(e.Tag),
			ap.String())
	}
}

func (mod *EventsStream) viewWiFiClientProbeEvent(output io.Writer, e session.Event) {
	probe := e.Data.(wifi.ProbeEvent)
	desc := ""
	if probe.FromAlias != "" {
		desc = fmt.Sprintf(" (%s)", probe.FromAlias)
	} else if probe.FromVendor != "" {
		desc = fmt.Sprintf(" (%s)", probe.FromVendor)
	}
	rssi := ""
	if probe.RSSI != 0 {
		rssi = fmt.Sprintf(" (%d dBm)", probe.RSSI)
	}

	fmt.Fprintf(output, "[%s] [%s] station %s%s is probing for SSID %s%s\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		probe.FromAddr,
		tui.Dim(desc),
		tui.Bold(probe.SSID),
		tui.Yellow(rssi))
}

func (mod *EventsStream) viewWiFiHandshakeEvent(output io.Writer, e session.Event) {
	hand := e.Data.(wifi.HandshakeEvent)

	from := hand.Station
	to := hand.AP
	what := "handshake"

	if ap, found := mod.Session.WiFi.Get(hand.AP); found {
		snapshot := ap.Snapshot()
		to = fmt.Sprintf("%s (%s)", tui.Bold(snapshot.Hostname), tui.Dim(snapshot.HwAddress))
		what = fmt.Sprintf("%s handshake", snapshot.Encryption)
	}

	if hand.PMKID != nil {
		what = "RSN PMKID"
	} else if hand.Full {
		what += " (full)"
	} else if hand.Half {
		what += " (half)"
	}

	fmt.Fprintf(output, "[%s] [%s] captured %s -> %s %s to %s\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		from,
		to,
		tui.Red(what),
		hand.File)
}

func (mod *EventsStream) viewWiFiClientEvent(output io.Writer, e session.Event) {
	ce := e.Data.(wifi.ClientEvent)

	ce.Client.SetAlias(mod.Session.Lan.GetAlias(ce.Client.BSSID()))

	if e.Tag == "wifi.client.new" {
		fmt.Fprintf(output, "[%s] [%s] new station %s detected for %s (%s)\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(e.Tag),
			ce.Client.String(),
			tui.Bold(ce.AP.ESSID()),
			tui.Dim(ce.AP.BSSID()))
	} else if e.Tag == "wifi.client.lost" {
		fmt.Fprintf(output, "[%s] [%s] station %s disconnected from %s (%s)\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(e.Tag),
			ce.Client.String(),
			tui.Bold(ce.AP.ESSID()),
			tui.Dim(ce.AP.BSSID()))
	}
}

func (mod *EventsStream) viewWiFiDeauthEvent(output io.Writer, e session.Event) {
	deauth := e.Data.(wifi.DeauthEvent)

	fmt.Fprintf(output, "[%s] [%s] a1=%s a2=%s a3=%s reason=%s (%d dBm)\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		deauth.Address1,
		deauth.Address2,
		deauth.Address3,
		tui.Bold(deauth.Reason),
		deauth.RSSI)
}

func (mod *EventsStream) viewWiFiBruteforceEvent(output io.Writer, e session.Event) {
	success := e.Data.(wifi.BruteforceSuccess)
	fmt.Fprintf(output, "[%s] [%s] target='%s' password='%s' auth_in=%v\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(tui.Bold(e.Tag)),
		tui.Bold(success.Target),
		tui.Bold(success.Password),
		success.Elapsed)
}

func (mod *EventsStream) viewWiFiRogueAssocEvent(output io.Writer, e session.Event) {
	assoc := e.Data.(wifi.RogueAssocEvent)
	fmt.Fprintf(output, "[%s] [%s] %s associated to rogue AP %s (%s)\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		assoc.Client,
		tui.Bold(assoc.SSID),
		assoc.AP)
}

func (mod *EventsStream) viewWiFiRogueLeaseEvent(output io.Writer, e session.Event) {
	lease := e.Data.(wifi.RogueLeaseEvent)
	vend := ""
	if v := network.ManufLookup(lease.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	fmt.Fprintf(output, "[%s] [%s] leased %s to rogue client %s%s\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		tui.Bold(lease.IP),
		lease.Client,
		tui.Dim(vend))
}

func (mod *EventsStream) viewWiFiRogueCredEvent(output io.Writer, e session.Event) {
	cred := e.Data.(wifi.RogueCredEvent)
	vend := ""
	if v := network.ManufLookup(cred.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	if cred.Password != "" {
		fmt.Fprintf(output, "[%s] [%s] captured enterprise credentials for %s from %s%s on '%s': password=%s\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(tui.Bold(e.Tag)),
			tui.Bold(cred.Username),
			cred.Client,
			tui.Dim(vend),
			cred.SSID,
			tui.Red(tui.Bold(cred.Password)))
	} else {
		fmt.Fprintf(output, "[%s] [%s] captured enterprise MSCHAPv2 hash for %s from %s%s on '%s': %s\n",
			e.Time.Format(mod.timeFormat),
			tui.Green(tui.Bold(e.Tag)),
			tui.Bold(cred.Username),
			cred.Client,
			tui.Dim(vend),
			cred.SSID,
			tui.Red(tui.Bold(cred.Hash)))
	}
}

func (mod *EventsStream) viewWiFiRogueIdentityEvent(output io.Writer, e session.Event) {
	ident := e.Data.(wifi.RogueIdentityEvent)
	vend := ""
	if v := network.ManufLookup(ident.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	where := "outer"
	if ident.Inner {
		where = "inner"
	}
	fmt.Fprintf(output, "[%s] [%s] enterprise %s identity %s from %s%s on '%s'\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		where,
		tui.Bold(ident.Identity),
		ident.Client,
		tui.Dim(vend),
		ident.SSID)
}

func (mod *EventsStream) viewWiFiRogueBypassEvent(output io.Writer, e session.Event) {
	bypass := e.Data.(wifi.RogueBypassEvent)
	vend := ""
	if v := network.ManufLookup(bypass.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	fmt.Fprintf(output, "[%s] [%s] %s%s accepted the enterprise TLV bypass (CVE-2023-52160) on '%s'\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(tui.Bold(e.Tag)),
		bypass.Client,
		tui.Dim(vend),
		bypass.SSID)
}

func (mod *EventsStream) viewWiFiRogueWPA3Event(output io.Writer, e session.Event) {
	w3 := e.Data.(wifi.RogueWPA3Event)
	vend := ""
	if v := network.ManufLookup(w3.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	fmt.Fprintf(output, "[%s] [%s] WPA3 password of %s%s recovered: %s\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(tui.Bold(e.Tag)),
		w3.Client,
		tui.Dim(vend),
		tui.Red(tui.Bold(w3.Password)))
}

func (mod *EventsStream) viewWiFiRoguePasspointEvent(output io.Writer, e session.Event) {
	query := e.Data.(wifi.RoguePasspointEvent)
	vend := ""
	if v := network.ManufLookup(query.Client); v != "" {
		vend = fmt.Sprintf(" (%s)", v)
	}
	ids := make([]string, 0, len(query.InfoIDs))
	for _, id := range query.InfoIDs {
		ids = append(ids, fmt.Sprintf("0x%04x", id))
	}
	fmt.Fprintf(output, "[%s] [%s] passpoint ANQP query from %s%s (global MAC): info ids %s\n",
		e.Time.Format(mod.timeFormat),
		tui.Green(e.Tag),
		tui.Bold(query.Client),
		tui.Dim(vend),
		strings.Join(ids, ", "))
}

func (mod *EventsStream) viewWiFiEvent(output io.Writer, e session.Event) {
	if strings.HasPrefix(e.Tag, "wifi.ap.") {
		mod.viewWiFiApEvent(output, e)
	} else if e.Tag == "wifi.deauthentication" {
		mod.viewWiFiDeauthEvent(output, e)
	} else if e.Tag == "wifi.client.probe" {
		mod.viewWiFiClientProbeEvent(output, e)
	} else if e.Tag == "wifi.client.handshake" {
		mod.viewWiFiHandshakeEvent(output, e)
	} else if e.Tag == "wifi.client.new" || e.Tag == "wifi.client.lost" {
		mod.viewWiFiClientEvent(output, e)
	} else if e.Tag == "wifi.bruteforce.success" {
		mod.viewWiFiBruteforceEvent(output, e)
	} else if e.Tag == "wifi.rogue.client.assoc" {
		mod.viewWiFiRogueAssocEvent(output, e)
	} else if e.Tag == "wifi.rogue.client.ip" {
		mod.viewWiFiRogueLeaseEvent(output, e)
	} else if e.Tag == "wifi.rogue.cred" {
		mod.viewWiFiRogueCredEvent(output, e)
	} else if e.Tag == "wifi.rogue.enterprise.identity" {
		mod.viewWiFiRogueIdentityEvent(output, e)
	} else if e.Tag == "wifi.rogue.enterprise.bypass" {
		mod.viewWiFiRogueBypassEvent(output, e)
	} else if e.Tag == "wifi.rogue.wpa3.success" {
		mod.viewWiFiRogueWPA3Event(output, e)
	} else if e.Tag == "wifi.rogue.passpoint.query" {
		mod.viewWiFiRoguePasspointEvent(output, e)
	} else {
		fmt.Fprintf(output, "[%s] [%s] %#v\n", e.Time.Format(mod.timeFormat), tui.Green(e.Tag), e)
	}
}
