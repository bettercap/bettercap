package rogue

import (
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket/layers"
)

// TestSSIDFilterAllow: in allow mode only the listed SSIDs are answered.
func TestSSIDFilterAllow(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)
	cfg.Filter = NewFilter("GoodNet", true, "", true)

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// a filtered SSID gets no answer
	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "SomeRandomSSID", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)
	select {
	case pkt := <-m.apToClient:
		if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtProbeResp {
			if ok, ssid := packets.Dot11ParseIDSSID(pkt); ok && ssid == "SomeRandomSSID" {
				t.Fatal("answered a filtered SSID")
			}
		}
	case <-time.After(300 * time.Millisecond):
	}

	// the allowed one gets one
	err, probe = packets.NewDot11ProbeRequest(testCliMAC, 1, "GoodNet", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)
	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-m.apToClient:
			if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtProbeResp {
				if ok, ssid := packets.Dot11ParseIDSSID(pkt); ok && ssid == "GoodNet" {
					return
				}
			}
		case <-deadline:
			t.Fatal("no probe response for the allowed SSID")
		}
	}
}

// TestSSIDFilterDeny: in deny mode the listed SSIDs are skipped.
func TestSSIDFilterDeny(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)
	cfg.Filter = NewFilter("BlockedNet", false, "", true)

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "BlockedNet", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)
	select {
	case pkt := <-m.apToClient:
		if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtProbeResp {
			if ok, ssid := packets.Dot11ParseIDSSID(pkt); ok && ssid == "BlockedNet" {
				t.Fatal("answered a denied SSID")
			}
		}
	case <-time.After(300 * time.Millisecond):
	}
}

// TestMACFilterDeny: a denied client gets no probe response at all.
func TestMACFilterDeny(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)
	cfg.Filter = NewFilter("", true, testCliMAC.String(), false)

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "AnyNet", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)
	select {
	case pkt := <-m.apToClient:
		if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtProbeResp {
			t.Fatal("answered a denied client")
		}
	case <-time.After(300 * time.Millisecond):
	}
}
