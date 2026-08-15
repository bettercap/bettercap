package network

import (
	"net"
	"sort"
	"time"
)

const (
	// maxProbeHistoryClients bounds how many probing stations are kept in the
	// recon probe history; past it, the least recently active station goes.
	maxProbeHistoryClients = 512
	// maxProbeHistorySSIDs bounds how many distinct SSIDs are kept per
	// station; past it, the least recently probed one goes.
	maxProbeHistorySSIDs = 32
)

// AddProbe records that the given station directed-probed for the given SSID.
// The rogue AP seeds its impersonation pool from this history: clients that
// stay silent while the rogue runs still get their saved networks answered.
// Broadcast probes never reach this (they carry no SSID).
func (w *WiFi) AddProbe(clientMac, ssid string) {
	if ssid == "" || isBogusMacESSID(ssid) {
		return
	}
	if _, err := net.ParseMAC(clientMac); err != nil {
		return
	}
	clientMac = NormalizeMac(clientMac)

	now := time.Now()

	w.mu.Lock()
	defer w.mu.Unlock()

	seen, found := w.probes[clientMac]
	if !found {
		if len(w.probes) >= maxProbeHistoryClients {
			w.evictOldestProberLocked()
		}
		seen = make(map[string]time.Time)
		w.probes[clientMac] = seen
	} else if _, found = seen[ssid]; !found && len(seen) >= maxProbeHistorySSIDs {
		// evict the least recently probed SSID of this station
		var oldest string
		var oldestAt time.Time
		for known, at := range seen {
			if oldest == "" || at.Before(oldestAt) {
				oldest, oldestAt = known, at
			}
		}
		delete(seen, oldest)
	}

	seen[ssid] = now
}

// evictOldestProberLocked drops the station whose most recent probe is the
// oldest. Callers must hold w.mu.
func (w *WiFi) evictOldestProberLocked() {
	var victim string
	var victimAt time.Time
	for mac, seen := range w.probes {
		var last time.Time
		for _, at := range seen {
			if at.After(last) {
				last = at
			}
		}
		if victim == "" || last.Before(victimAt) {
			victim, victimAt = mac, last
		}
	}
	delete(w.probes, victim)
}

// ProbedSSIDs returns the aggregated, alphabetically sorted set of SSIDs that
// any observed station directed-probed for.
func (w *WiFi) ProbedSSIDs() []string {
	w.mu.RLock()
	set := make(map[string]struct{}, len(w.probes))
	for _, seen := range w.probes {
		for ssid := range seen {
			set[ssid] = struct{}{}
		}
	}
	w.mu.RUnlock()

	list := make([]string, 0, len(set))
	for ssid := range set {
		list = append(list, ssid)
	}
	sort.Strings(list)
	return list
}

// ProbedSSIDsFor returns the SSIDs the given station probed for, sorted.
func (w *WiFi) ProbedSSIDsFor(clientMac string) []string {
	clientMac = NormalizeMac(clientMac)

	w.mu.RLock()
	seen := w.probes[clientMac]
	list := make([]string, 0, len(seen))
	for ssid := range seen {
		list = append(list, ssid)
	}
	w.mu.RUnlock()

	sort.Strings(list)
	return list
}
