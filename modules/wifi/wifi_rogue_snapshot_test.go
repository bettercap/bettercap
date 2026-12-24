package wifi

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/rogue"
)

func TestRogueSnapshotAndExtra(t *testing.T) {
	sess := createMockSession()
	mod := NewWiFiModule(sess)

	mod.rogue.running.Store(true)
	if err := mod.SetRunning(true, nil); err != nil {
		t.Fatalf("could not mark wifi module running: %v", err)
	}
	mod.rogue.setActive(rogueActiveConfig{
		SSID:          "CorpWiFi",
		BSSID:         "02:00:00:00:00:01",
		Interface:     "wlan1",
		Channel:       6,
		Encryption:    "WPA2-ENTERPRISE",
		Karma:         true,
		Loud:          true,
		Hidden:        true,
		DHCP:          true,
		Forward:       true,
		NAT:           true,
		Upstream:      "eth0",
		Subnet:        "10.0.0.0/24",
		CaptivePortal: "/tmp/portal",
		StartedAt:     time.Now(),
	})
	mod.rogue.addCredential(RogueCredEvent{
		Client:   "aa:bb:cc:dd:ee:01",
		Username: "alice",
		Password: "s3cret",
		SSID:     "CorpWiFi",
	})
	mod.rogue.addIdentity(RogueIdentityEvent{
		Client:   "aa:bb:cc:dd:ee:01",
		Identity: "alice@corp.example",
		Inner:    true,
		SSID:     "CorpWiFi",
	})
	mod.rogue.addWPA3(RogueWPA3Event{Client: "aa:bb:cc:dd:ee:02", Password: "wpa3pass"})
	mod.rogue.addBypass(RogueBypassEvent{Client: "aa:bb:cc:dd:ee:03", SSID: "CorpWiFi"})
	mod.rogue.addPasspoint(RoguePasspointEvent{Client: "aa:bb:cc:dd:ee:04", InfoIDs: []uint16{1, 258}})
	mod.rogue.addLease(RogueLeaseEvent{Client: "aa:bb:cc:dd:ee:01", IP: "10.0.0.100", AP: "02:00:00:00:00:01"})
	// a renewed lease replaces the previous entry instead of duplicating it
	mod.rogue.addLease(RogueLeaseEvent{Client: "aa:bb:cc:dd:ee:01", IP: "10.0.0.100", AP: "02:00:00:00:00:01"})
	mod.rogue.addHandshake(HandshakeEvent{
		File:    "/tmp/shake.pcap",
		AP:      "02:00:00:00:00:01",
		Station: "aa:bb:cc:dd:ee:01",
		Half:    true,
	})

	snap := mod.rogueSnapshot()
	if !snap.Running || snap.SSID != "CorpWiFi" || snap.BSSID != "02:00:00:00:00:01" ||
		snap.Channel != 6 || snap.Encryption != "WPA2-ENTERPRISE" || snap.Interface != "wlan1" ||
		!snap.Karma || !snap.Loud || !snap.Hidden || !snap.DHCP || !snap.Forward || !snap.NAT ||
		snap.Upstream != "eth0" || snap.Subnet != "10.0.0.0/24" || snap.CaptivePortal != "/tmp/portal" ||
		snap.StartedAt == "" {
		t.Fatalf("unexpected active snapshot: %+v", snap)
	}
	if len(snap.Findings.Credentials) != 1 || snap.Findings.Credentials[0].Username != "alice" ||
		snap.Findings.Credentials[0].Password != "s3cret" {
		t.Fatalf("unexpected credentials: %+v", snap.Findings.Credentials)
	}
	if len(snap.Findings.Identities) != 1 || !snap.Findings.Identities[0].Inner {
		t.Fatalf("unexpected identities: %+v", snap.Findings.Identities)
	}
	if len(snap.Findings.WPA3) != 1 || snap.Findings.WPA3[0].Password != "wpa3pass" {
		t.Fatalf("unexpected wpa3 findings: %+v", snap.Findings.WPA3)
	}
	if len(snap.Findings.Bypasses) != 1 || len(snap.Findings.Passpoint) != 1 ||
		len(snap.Findings.Leases) != 1 || len(snap.Findings.Handshakes) != 1 {
		t.Fatalf("unexpected findings: %+v", snap.Findings)
	}
	if len(snap.Findings.Passpoint[0].InfoIDs) != 2 || snap.Findings.Passpoint[0].InfoIDs[1] != 258 {
		t.Fatalf("unexpected passpoint ids: %+v", snap.Findings.Passpoint)
	}

	// the wifi module Extra() must expose the snapshot for /api/session
	extra := mod.Extra()
	if _, found := extra["rogue"]; !found {
		t.Fatal("wifi module Extra() does not expose the rogue snapshot")
	}
	buf, err := json.Marshal(extra["rogue"])
	if err != nil {
		t.Fatalf("could not marshal rogue snapshot: %v", err)
	}
	text := string(buf)
	for _, want := range []string{`"running":true`, `"ssid":"CorpWiFi"`, `"username":"alice"`, `"info_ids":[1,258]`} {
		if !strings.Contains(text, want) {
			t.Fatalf("snapshot JSON missing %q: %s", want, text)
		}
	}

	// stopping clears the active config but keeps captured findings for review
	mod.rogue.running.Store(false)
	if err := mod.SetRunning(false, nil); err != nil {
		t.Fatalf("could not mark wifi module stopped: %v", err)
	}
	mod.rogue.clearActive()
	snap = mod.rogueSnapshot()
	if snap.Running || snap.SSID != "" || len(snap.Findings.Credentials) != 1 {
		t.Fatalf("unexpected stopped snapshot: %+v", snap)
	}
}

func TestRogueFindingsAreBounded(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	for i := 0; i < maxRogueFindings+10; i++ {
		mod.rogue.addWPA3(RogueWPA3Event{Client: "aa:bb:cc:dd:ee:00", Password: "p"})
	}
	snap := mod.rogueSnapshot()
	if len(snap.Findings.WPA3) != maxRogueFindings {
		t.Fatalf("expected %d findings, got %d", maxRogueFindings, len(snap.Findings.WPA3))
	}
}

func TestRogueAPSSIDs(t *testing.T) {
	bssid, _ := net.ParseMAC("02:00:00:00:00:01")
	ap := rogue.New(rogue.Config{
		SSID:       "Base",
		BSSID:      bssid,
		Channel:    6,
		Encryption: rogue.EncryptionOpen,
		Pool:       []string{"PoolSSID"},
	}, nil)
	ap.SeedSSID("LearnedSSID")
	ap.BoostSSID("LearnedSSID")
	ap.LearnSecurity("LearnedSSID", rogue.EncryptionWPA2)

	ssids := ap.SSIDs()
	if len(ssids) != 3 {
		t.Fatalf("expected 3 SSIDs, got %+v", ssids)
	}
	if ssids[0].SSID != "Base" || ssids[0].Source != "base" || ssids[0].Encryption != "OPEN" {
		t.Fatalf("base SSID not first or wrong: %+v", ssids[0])
	}
	byName := map[string]rogue.SSIDInfo{}
	for _, info := range ssids {
		byName[info.SSID] = info
	}
	if got := byName["PoolSSID"]; got.Source != "pool" || got.Encryption != "OPEN" {
		t.Fatalf("unexpected pool SSID info: %+v", got)
	}
	if got := byName["LearnedSSID"]; got.Source != "learned" || got.Encryption != "WPA2" || !got.Hot {
		t.Fatalf("unexpected learned SSID info: %+v", got)
	}
}
