package rogue

import (
	"testing"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket/layers"
)

// Regression test: gopacket parses the QoS control field into dot11.QOS and
// removes it from dot11.Payload, so dataPayload must not skip 2 more bytes or
// every QoS data frame (all of iOS client traffic) lands past the LLC header
// and gets dropped as "not LLC/SNAP".
func TestDataPayloadQoSNotDoubleStripped(t *testing.T) {
	llc := []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}

	raw := []byte{
		// radiotap
		0x00, 0x00, 0x08, 0x00, 0x00, 0x00, 0x00, 0x00,
		// 802.11: QoS data, ToDS
		0x88, 0x01,
		// duration
		0x00, 0x00,
		// addr1 (BSSID)
		0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe,
		// addr2 (client)
		0xde, 0xad, 0xbe, 0xef, 0x00, 0x01,
		// addr3
		0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe,
		// seq
		0x10, 0x00,
		// qos control
		0x07, 0x00,
	}
	raw = append(raw, llc...)
	raw = append(raw, 0x01, 0x02, 0x03, 0x04) // fake IP body
	raw = append(raw, 0xde, 0xad, 0xbe, 0xef) // fake FCS (gopacket strips 4)

	pkt := toPacket(raw)
	ok, _, dot11 := packets.Dot11Parse(pkt)
	if !ok {
		t.Fatal("could not parse the frame")
	}
	if dot11.Type != layers.Dot11TypeDataQOSData {
		t.Fatalf("expected QoS data, got %v", dot11.Type)
	}
	if dot11.QOS == nil {
		t.Fatal("gopacket did not parse the QoS control field")
	}
	if got := dataPayload(dot11); !hasSNAPHeader(got) {
		t.Fatalf("payload not at the LLC header: % x", got)
	}

	// a decoder that leaves the QoS control in the payload is still handled
	legacy := &layers.Dot11{Type: layers.Dot11TypeDataQOSData}
	legacy.Payload = append([]byte{0x07, 0x00}, llc...)
	if got := dataPayload(legacy); !hasSNAPHeader(got) {
		t.Fatalf("legacy payload not at the LLC header: % x", got)
	}
}
