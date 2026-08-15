package rogue

import "strings"

// Filter restricts which clients and SSIDs the rogue AP interacts with.
// An empty list with allow=false accepts everything; allow=true accepts only
// the listed entries.
type Filter struct {
	ssids     map[string]bool
	ssidAllow bool
	macs      map[string]bool
	macAllow  bool
}

// NewFilter builds a Filter from comma separated lists of SSIDs and MACs,
// each with an allow (true) or deny (false) mode.
func NewFilter(ssids string, ssidAllow bool, macs string, macAllow bool) *Filter {
	f := &Filter{
		ssids:     make(map[string]bool),
		ssidAllow: ssidAllow,
		macs:      make(map[string]bool),
		macAllow:  macAllow,
	}
	for _, s := range strings.Split(ssids, ",") {
		if s = strings.TrimSpace(s); s != "" {
			f.ssids[s] = true
		}
	}
	for _, m := range strings.Split(macs, ",") {
		if m = strings.TrimSpace(strings.ToLower(m)); m != "" {
			f.macs[m] = true
		}
	}
	return f
}

// allowSSID returns true when the rogue should interact for this SSID.
func (f *Filter) allowSSID(ssid string) bool {
	// an empty list means no filtering, regardless of the mode
	if f == nil || len(f.ssids) == 0 {
		return true
	}
	_, listed := f.ssids[ssid]
	if f.ssidAllow {
		return listed
	}
	return !listed
}

// allowMAC returns true when the rogue should interact with this client.
func (f *Filter) allowMAC(mac string) bool {
	// an empty list means no filtering, regardless of the mode
	if f == nil || len(f.macs) == 0 {
		return true
	}
	_, listed := f.macs[strings.ToLower(mac)]
	if f.macAllow {
		return listed
	}
	return !listed
}
