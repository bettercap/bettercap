package wifi

import (
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/rogue"
	"github.com/bettercap/bettercap/v2/network"
)

// maxRogueFindings bounds every captured-findings list exposed by the API,
// so a busy rogue AP can not grow the session payload without limit.
const maxRogueFindings = 200

func appendRogueFinding[T any](items []T, item T) []T {
	if len(items) >= maxRogueFindings {
		copy(items, items[1:])
		items[len(items)-1] = item
		return items
	}
	return append(items, item)
}

func (r *rogueState) resetFindings() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.credentials = nil
	r.identities = nil
	r.wpa3 = nil
	r.bypasses = nil
	r.passpoint = nil
	r.leases = nil
	r.handshakes = nil
}

func (r *rogueState) setActive(active rogueActiveConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active = active
}

func (r *rogueState) clearActive() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active = rogueActiveConfig{}
}

func (r *rogueState) setActiveChannel(channel int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active.Channel = channel
}

func (r *rogueState) setAP(ap *rogue.RogueAP) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ap = ap
}

func (r *rogueState) clearAP() *rogue.RogueAP {
	r.mu.Lock()
	defer r.mu.Unlock()
	ap := r.ap
	r.ap = nil
	return ap
}

func (r *rogueState) addCredential(ev RogueCredEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.credentials = appendRogueFinding(r.credentials, ev)
}

func (r *rogueState) addIdentity(ev RogueIdentityEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.identities = appendRogueFinding(r.identities, ev)
}

func (r *rogueState) addWPA3(ev RogueWPA3Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.wpa3 = appendRogueFinding(r.wpa3, ev)
}

func (r *rogueState) addBypass(ev RogueBypassEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bypasses = appendRogueFinding(r.bypasses, ev)
}

func (r *rogueState) addPasspoint(ev RoguePasspointEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.passpoint = appendRogueFinding(r.passpoint, ev)
}

func (r *rogueState) addLease(ev RogueLeaseEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// a client renewing its lease should not spam the findings list
	for i := range r.leases {
		if r.leases[i].Client == ev.Client && r.leases[i].IP == ev.IP {
			r.leases[i] = ev
			return
		}
	}
	r.leases = appendRogueFinding(r.leases, ev)
}

func (r *rogueState) addHandshake(ev HandshakeEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handshakes = appendRogueFinding(r.handshakes, ev)
}

// RogueClientSnapshot is one client associated to the rogue AP.
type RogueClientSnapshot struct {
	MAC      string    `json:"mac"`
	Vendor   string    `json:"vendor"`
	SSID     string    `json:"ssid"`
	AID      uint16    `json:"aid"`
	IP       string    `json:"ip"`
	RxBytes  uint64    `json:"rx_bytes"`
	TxBytes  uint64    `json:"tx_bytes"`
	Asleep   bool      `json:"asleep"`
	Family   string    `json:"family"`
	LastSeen time.Time `json:"last_seen"`
}

// RogueSSIDSnapshot is one SSID the rogue AP impersonates/advertises.
type RogueSSIDSnapshot struct {
	SSID       string `json:"ssid"`
	Encryption string `json:"encryption"`
	Source     string `json:"source"`
	Hot        bool   `json:"hot"`
	Clients    int    `json:"clients"`
}

type RogueCredentialSnapshot struct {
	Client   string `json:"client"`
	Username string `json:"username"`
	Password string `json:"password"`
	Hash     string `json:"hash"`
	SSID     string `json:"ssid"`
}

type RogueIdentitySnapshot struct {
	Client   string `json:"client"`
	Identity string `json:"identity"`
	Inner    bool   `json:"inner"`
	SSID     string `json:"ssid"`
}

type RogueWPA3Snapshot struct {
	Client   string `json:"client"`
	Password string `json:"password"`
}

type RogueBypassSnapshot struct {
	Client string `json:"client"`
	SSID   string `json:"ssid"`
}

type RoguePasspointSnapshot struct {
	Client  string   `json:"client"`
	InfoIDs []uint16 `json:"info_ids"`
}

type RogueLeaseSnapshot struct {
	Client string `json:"client"`
	IP     string `json:"ip"`
	AP     string `json:"ap"`
}

type RogueHandshakeSnapshot struct {
	File    string `json:"file"`
	AP      string `json:"ap"`
	Station string `json:"station"`
	Half    bool   `json:"half"`
	Full    bool   `json:"full"`
}

type RogueFindingsSnapshot struct {
	Credentials []RogueCredentialSnapshot `json:"credentials"`
	Identities  []RogueIdentitySnapshot   `json:"identities"`
	WPA3        []RogueWPA3Snapshot       `json:"wpa3"`
	Bypasses    []RogueBypassSnapshot     `json:"bypasses"`
	Passpoint   []RoguePasspointSnapshot  `json:"passpoint"`
	Leases      []RogueLeaseSnapshot      `json:"leases"`
	Handshakes  []RogueHandshakeSnapshot  `json:"handshakes"`
}

// RogueSnapshot is the state of the rogue AP exposed to the web UI through
// wifi.state.rogue. It includes the running configuration, clients, the
// impersonated SSIDs and the findings captured during the session.
type RogueSnapshot struct {
	Supported         bool                  `json:"supported"`
	Running           bool                  `json:"running"`
	ReconRunning      bool                  `json:"recon_running"`
	BruteforceRunning bool                  `json:"bruteforce_running"`
	Interface         string                `json:"interface"`
	SSID              string                `json:"ssid"`
	BSSID             string                `json:"bssid"`
	Channel           int                   `json:"channel"`
	Encryption        string                `json:"encryption"`
	Karma             bool                  `json:"karma"`
	Loud              bool                  `json:"loud"`
	Hidden            bool                  `json:"hidden"`
	DHCP              bool                  `json:"dhcp"`
	Forward           bool                  `json:"forward"`
	NAT               bool                  `json:"nat"`
	Upstream          string                `json:"upstream"`
	Subnet            string                `json:"subnet"`
	CaptivePortal     string                `json:"captive_portal"`
	StartedAt         string                `json:"started_at,omitempty"`
	Clients           []RogueClientSnapshot `json:"clients"`
	SSIDs             []RogueSSIDSnapshot   `json:"ssids"`
	Findings          RogueFindingsSnapshot `json:"findings"`
}

func rogueClientVendor(cl rogue.ClientInfo) string {
	vendor := network.ManufLookup(cl.MAC)
	if vendor != "" {
		return vendor
	}
	// no OUI hit: fall back to the association-IE fingerprint when it
	// identifies the vendor family
	switch cl.Family {
	case "apple":
		return "Apple (association-IE fingerprint)"
	}
	// locally administered (randomized) address — iOS and Android both
	// default to one per network
	if hw, err := net.ParseMAC(cl.MAC); err == nil && len(hw) > 0 && hw[0]&0x02 != 0 {
		return "<randomized>"
	}
	return ""
}

// Extra extends the wifi module JSON state with the live rogue AP snapshot.
func (mod *WiFiModule) Extra() map[string]interface{} {
	extra := mod.SessionModule.Extra()
	extra["rogue"] = mod.rogueSnapshot()
	return extra
}

func (mod *WiFiModule) rogueSnapshot() RogueSnapshot {
	snap := RogueSnapshot{
		Supported: rogueSupported(),
		// mod.rogue.running is also set during the startup phase, before the
		// AP is actually serving. The module flag flips only once startRogue
		// succeeded, so combine both to keep the UI from showing a half-built
		// rogue AP as running.
		Running:           mod.rogue.running.Load() && mod.Running(),
		ReconRunning:      mod.Running(),
		BruteforceRunning: mod.bruteforce != nil && mod.bruteforce.running.Load(),
		Clients:           make([]RogueClientSnapshot, 0),
		SSIDs:             make([]RogueSSIDSnapshot, 0),
		Findings: RogueFindingsSnapshot{
			Credentials: make([]RogueCredentialSnapshot, 0),
			Identities:  make([]RogueIdentitySnapshot, 0),
			WPA3:        make([]RogueWPA3Snapshot, 0),
			Bypasses:    make([]RogueBypassSnapshot, 0),
			Passpoint:   make([]RoguePasspointSnapshot, 0),
			Leases:      make([]RogueLeaseSnapshot, 0),
			Handshakes:  make([]RogueHandshakeSnapshot, 0),
		},
	}

	mod.rogue.mu.RLock()
	active := mod.rogue.active
	ap := mod.rogue.ap
	credentials := append([]RogueCredEvent(nil), mod.rogue.credentials...)
	identities := append([]RogueIdentityEvent(nil), mod.rogue.identities...)
	wpa3 := append([]RogueWPA3Event(nil), mod.rogue.wpa3...)
	bypasses := append([]RogueBypassEvent(nil), mod.rogue.bypasses...)
	passpoint := append([]RoguePasspointEvent(nil), mod.rogue.passpoint...)
	leases := append([]RogueLeaseEvent(nil), mod.rogue.leases...)
	handshakes := append([]HandshakeEvent(nil), mod.rogue.handshakes...)
	mod.rogue.mu.RUnlock()

	snap.Interface = active.Interface
	snap.SSID = active.SSID
	snap.BSSID = active.BSSID
	snap.Channel = active.Channel
	snap.Encryption = active.Encryption
	snap.Karma = active.Karma
	snap.Loud = active.Loud
	snap.Hidden = active.Hidden
	snap.DHCP = active.DHCP
	snap.Forward = active.Forward
	snap.NAT = active.NAT
	snap.Upstream = active.Upstream
	snap.Subnet = active.Subnet
	snap.CaptivePortal = active.CaptivePortal
	if !active.StartedAt.IsZero() {
		snap.StartedAt = active.StartedAt.Format(time.RFC3339)
	}

	for _, ev := range credentials {
		snap.Findings.Credentials = append(snap.Findings.Credentials, RogueCredentialSnapshot{
			Client:   ev.Client,
			Username: ev.Username,
			Password: ev.Password,
			Hash:     ev.Hash,
			SSID:     ev.SSID,
		})
	}
	for _, ev := range identities {
		snap.Findings.Identities = append(snap.Findings.Identities, RogueIdentitySnapshot{
			Client:   ev.Client,
			Identity: ev.Identity,
			Inner:    ev.Inner,
			SSID:     ev.SSID,
		})
	}
	for _, ev := range wpa3 {
		snap.Findings.WPA3 = append(snap.Findings.WPA3, RogueWPA3Snapshot{
			Client:   ev.Client,
			Password: ev.Password,
		})
	}
	for _, ev := range bypasses {
		snap.Findings.Bypasses = append(snap.Findings.Bypasses, RogueBypassSnapshot{
			Client: ev.Client,
			SSID:   ev.SSID,
		})
	}
	for _, ev := range passpoint {
		ids := append([]uint16(nil), ev.InfoIDs...)
		if ids == nil {
			ids = make([]uint16, 0)
		}
		snap.Findings.Passpoint = append(snap.Findings.Passpoint, RoguePasspointSnapshot{
			Client:  ev.Client,
			InfoIDs: ids,
		})
	}
	for _, ev := range leases {
		snap.Findings.Leases = append(snap.Findings.Leases, RogueLeaseSnapshot{
			Client: ev.Client,
			IP:     ev.IP,
			AP:     ev.AP,
		})
	}
	for _, ev := range handshakes {
		snap.Findings.Handshakes = append(snap.Findings.Handshakes, RogueHandshakeSnapshot{
			File:    ev.File,
			AP:      ev.AP,
			Station: ev.Station,
			Half:    ev.Half,
			Full:    ev.Full,
		})
	}

	if snap.Running && ap != nil {
		for _, cl := range ap.Clients() {
			snap.Clients = append(snap.Clients, RogueClientSnapshot{
				MAC:      cl.MAC,
				Vendor:   rogueClientVendor(cl),
				SSID:     cl.SSID,
				AID:      cl.AID,
				IP:       cl.IP,
				RxBytes:  cl.RxBytes,
				TxBytes:  cl.TxBytes,
				Asleep:   cl.Asleep,
				Family:   cl.Family,
				LastSeen: cl.LastSeen,
			})
		}
		for _, info := range ap.SSIDs() {
			snap.SSIDs = append(snap.SSIDs, RogueSSIDSnapshot{
				SSID:       info.SSID,
				Encryption: info.Encryption,
				Source:     info.Source,
				Hot:        info.Hot,
				Clients:    info.Clients,
			})
		}
	}

	return snap
}
