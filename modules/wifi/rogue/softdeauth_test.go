package rogue

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// driveClientM2 hand-plays auth + assoc + M2 against the rogue (capture mode
// never answers M3) and returns after the handshake capture fired.
func driveClientM2(t *testing.T, m *fakeMedium, ap *RogueAP) {
	t.Helper()

	captured := make(chan struct{}, 1)
	prev := ap.cfg.OnHandshake
	ap.cfg.OnHandshake = func(c net.HardwareAddr, m1, m2 gopacket.Packet) {
		if prev != nil {
			prev(c, m1, m2)
		}
		select {
		case captured <- struct{}{}:
		default:
		}
	}

	// open authentication
	err, frame := packets.NewDot11Auth(testCliMAC, testAPMAC, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	// association
	err, frame = packets.NewDot11AssociationRequest(testCliMAC, testAPMAC, "TestNet", 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	// the AP answers with an assoc response and (WPA2 posture) an M1; give it
	// a beat, then inject an M2 (MIC content is irrelevant in capture mode)
	time.Sleep(200 * time.Millisecond)
	m1 := &layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyLength:            16,
		ReplayCounter:        1,
	}
	m2pdu, err := wpa.BuildEAPOLM2(m1, wpa.MICVersionHMACSHA1, bytes.Repeat([]byte{7}, 32), nil, [16]byte{})
	if err != nil {
		t.Fatal(err)
	}
	err, frame = packets.NewDot11EAPOLFrame(testCliMAC, testAPMAC, 1, m2pdu)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	select {
	case <-captured:
	case <-time.After(2 * time.Second):
		t.Fatal("no handshake captured")
	}
}

// waitDeauth returns the first deauthentication frame's reason, or fails.
func waitDeauth(t *testing.T, m *fakeMedium) layers.Dot11Reason {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-m.apToClient:
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok || dot11.Type != layers.Dot11TypeMgmtDeauthentication {
				continue
			}
			if d, ok := pkt.Layer(layers.LayerTypeDot11MgmtDeauthentication).(*layers.Dot11MgmtDeauthentication); ok {
				return d.Reason
			}
		case <-deadline:
			t.Fatal("no deauthentication frame sent")
		}
	}
}

// TestSoftDeauthAfterCapture: a capture-mode M2 is answered with a reason-5
// (AP busy) deauth, so the client retries without wrong-password penalties.
func TestSoftDeauthAfterCapture(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2)
	cfg.SoftDeauth = true
	cfg.Log = func(string, ...any) {}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	driveClientM2(t, m, ap)

	if reason := waitDeauth(t, m); reason != 5 {
		t.Fatalf("soft deauth reason = %d, want 5 (AP busy)", reason)
	}
}

// TestSoftDeauthDisabled: with the option off, captures send nothing back.
func TestSoftDeauthDisabled(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2)
	cfg.SoftDeauth = false
	cfg.Log = func(string, ...any) {}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	driveClientM2(t, m, ap)

	select {
	case pkt := <-m.apToClient:
		if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtDeauthentication {
			t.Fatal("deauth sent with soft_deauth off")
		}
	case <-time.After(500 * time.Millisecond):
	}
}
