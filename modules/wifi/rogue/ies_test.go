package rogue

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// beaconWithIEs builds a beacon packet for ssid from bssid carrying the given
// information elements.
func beaconWithIEs(t *testing.T, bssid, ssid string, ies ...*layers.Dot11InformationElement) gopacket.Packet {
	t.Helper()
	mac, err := net.ParseMAC(bssid)
	if err != nil {
		t.Fatal(err)
	}
	stack := []gopacket.SerializableLayer{
		&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
		&layers.Dot11{
			Address1: network.BroadcastHw,
			Address2: mac,
			Address3: mac,
			Type:     layers.Dot11TypeMgmtBeacon,
		},
		&layers.Dot11MgmtBeacon{},
		packets.Dot11Info(layers.Dot11InformationElementIDSSID, []byte(ssid)),
	}
	for _, ie := range ies {
		stack = append(stack, ie)
	}
	err, raw := packets.Serialize(stack...)
	if err != nil {
		t.Fatal(err)
	}
	return toPacket(raw)
}

func ie(id layers.Dot11InformationElementID, body []byte) *layers.Dot11InformationElement {
	return &layers.Dot11InformationElement{ID: id, Length: uint8(len(body)), Info: body}
}

func TestLearnBeaconIEsSanitize(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)
	ap.cfg.Channel = 6

	htOpBody := make([]byte, 22)
	htOpBody[0] = 11 // primary channel of the real AP
	pkt := beaconWithIEs(t, "11:22:33:44:55:66", "HomeNet",
		ie(layers.Dot11InformationElementIDHTCapabilities, packets.HTCapabilitiesIE()),
		ie(61, htOpBody),
		ie(46, []byte{0x12, 0x34, 0x56, 0x78, 0x9a}), // loaded QBSS
		ie(127, []byte{0, 0, 0, 0x80}),               // interworking set
		ie(191, bytes.Repeat([]byte{1}, 12)),         // VHT caps
		ie(5, []byte{0, 1, 0, 0}),                    // TIM
	)
	ap.LearnBeaconIEs("HomeNet", pkt)

	ap.mu.RLock()
	blob := ap.phyIE["HomeNet"]
	ap.mu.RUnlock()
	if blob == nil {
		t.Fatal("nothing learned")
	}

	els := ieBytesToElements(blob)
	byID := map[byte][]byte{}
	for _, el := range els {
		byID[byte(el.ID)] = el.Info
	}

	// HT capabilities cloned verbatim
	if !bytes.Equal(byID[45], packets.HTCapabilitiesIE()) {
		t.Fatalf("HT caps modified: %x", byID[45])
	}
	// HT operation channel rewritten to ours (6, not 11)
	if got := byID[61][0]; got != 6 {
		t.Fatalf("HT op channel = %d, want 6", got)
	}
	// QBSS zeroed
	if !bytes.Equal(byID[46], make([]byte, 5)) {
		t.Fatalf("QBSS not zeroed: %x", byID[46])
	}
	// interworking bit masked off
	if byID[127][3]&0x80 != 0 {
		t.Fatalf("interworking bit not masked: %x", byID[127])
	}
	// VHT skipped on 2.4 GHz, TIM never cloned
	if _, found := byID[191]; found {
		t.Fatal("VHT cloned on a 2.4 GHz channel")
	}
	if _, found := byID[5]; found {
		t.Fatal("TIM cloned")
	}
}

func TestExtraIEsForSynth(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)
	ap.cfg.ModernPhy = true
	els := ap.extraIEsFor("never-seen")
	byID := map[byte]bool{}
	for _, el := range els {
		byID[byte(el.ID)] = true
	}
	if !byID[45] || !byID[46] {
		t.Fatalf("synthesized IEs missing HT/QBSS: %v", byID)
	}

	apOff := New(testConfig(EncryptionOpen), nil)
	apOff.cfg.ModernPhy = false
	if els := apOff.extraIEsFor("x"); els != nil {
		t.Fatal("ModernPhy off must advertise nothing")
	}
}

// TestEmptyBaseSSID: with no base SSID, nothing is beaconed or answered for
// it — only the attraction set is served.
func TestEmptyBaseSSID(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)
	cfg.SSID = ""
	cfg.Hidden = false
	cfg.Loud = false
	cfg.Pool = []string{"MagnetNet"}
	cfg.ModernPhy = false

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// only MagnetNet beacons, never an empty-SSID one
	deadline := time.After(500 * time.Millisecond)
	beacons := 0
	for {
		select {
		case pkt := <-m.apToClient:
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok || dot11.Type != layers.Dot11TypeMgmtBeacon {
				continue
			}
			beacons++
			if ok, ssid := packets.Dot11ParseIDSSID(pkt); ok && ssid != "MagnetNet" {
				t.Fatalf("unexpected beacon for %q", ssid)
			}
		case <-deadline:
			if beacons == 0 {
				t.Fatal("no pool beacons sent")
			}
			goto probes
		}
	}

probes:
	// broadcast probe: answered for the pool/learned entries, no base answer
	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)
	deadline = time.After(500 * time.Millisecond)
	for {
		select {
		case pkt := <-m.apToClient:
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok || dot11.Type != layers.Dot11TypeMgmtProbeResp {
				continue
			}
			if ok, ssid := packets.Dot11ParseIDSSID(pkt); ok && (ssid == "" || ssid == "<hidden>") {
				t.Fatalf("answered with an empty SSID")
			}
		case <-deadline:
			return
		}
	}
}
