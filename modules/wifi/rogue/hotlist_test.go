package rogue

import (
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket/layers"
)

func hotContains(list []string, ssid string) bool {
	for _, s := range list {
		if s == ssid {
			return true
		}
	}
	return false
}

// TestHotListIncludesOccupiedSSIDs: a karma SSID with an associated client
// must be beaconed at full rate for as long as the client stays — clients
// judge the link by beacon continuity and bail within seconds on the pool
// rotation cadence.
func TestHotListIncludesOccupiedSSIDs(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	if hotContains(ap.hotList(), "SomeNet") {
		t.Fatal("karma SSID hot before any client")
	}

	err, auth := packets.NewDot11Authentication(testCliMAC, testAPMAC, layers.Dot11AlgorithmOpen, 1, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(auth)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)

	err, assoc := packets.NewDot11AssociationRequestEx(testCliMAC, testAPMAC, "SomeNet", 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(assoc)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAssociationResp)

	if !hotContains(ap.hotList(), "SomeNet") {
		t.Fatal("occupied karma SSID not in the beacon burst set")
	}

	// the client leaves: the SSID falls back to the rotation set
	err, deauth := packets.NewDot11DeauthReason(testAPMAC, testCliMAC, testAPMAC, 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(deauth)

	deadline := time.Now().Add(2 * time.Second)
	for hotContains(ap.hotList(), "SomeNet") {
		if time.Now().After(deadline) {
			t.Fatal("departed client's SSID still in the beacon burst set")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
