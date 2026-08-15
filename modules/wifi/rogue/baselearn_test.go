package rogue

import (
	"github.com/gopacket/gopacket/layers"
	"testing"
)

// the base SSID's real AP must still be tracked (caps for steering), even
// though the persona IEs come from the operator config
func TestBaseSSIDCapsLearned(t *testing.T) {
	cfg := testConfig(EncryptionWPA2)
	cfg.SSID = "HomeNet" // the twin case: base == target
	ap := New(cfg, nil)

	rsnBody := []byte{0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x02, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x0f, 0xac, 0x06, 0x8c, 0x00}
	pkt := beaconWithIEs(t, "11:22:33:44:55:66", "HomeNet",
		ie(layers.Dot11InformationElementIDRSNInfo, rsnBody))

	dot11 := mustDot11(t, pkt)
	ap.handleBeacon(pkt, dot11)

	ap.mu.RLock()
	caps, ok := ap.realCaps["HomeNet"]
	ap.mu.RUnlock()
	t.Logf("realCaps ok=%v caps=%04x", ok, caps)
	if !ok || caps != 0x008c {
		t.Fatalf("real caps not learned for base SSID: %v %04x", ok, caps)
	}
	if !ap.PMFCapableESSID("HomeNet") {
		t.Fatal("PMFCapableESSID false for PMF-capable base network")
	}
}
