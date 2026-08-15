package rogue

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	testAPMAC, _  = net.ParseMAC("de:ad:be:ef:ca:fe")
	testCliMAC, _ = net.ParseMAC("de:ad:be:ef:00:01")
)

// waitFrame returns the first frame of the given dot11 type from the channel.
func waitFrame(t *testing.T, ch chan gopacket.Packet, typ layers.Dot11Type) gopacket.Packet {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-ch:
			if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == typ {
				return pkt
			}
		case <-deadline:
			t.Fatalf("no frame of type %v", typ)
		}
	}
}

// fakeMedium is an in-memory duplex channel between the AP and a client.
type fakeMedium struct {
	apToClient chan gopacket.Packet
	clientToAp chan gopacket.Packet
}

func newFakeMedium() *fakeMedium {
	return &fakeMedium{
		apToClient: make(chan gopacket.Packet, 256),
		clientToAp: make(chan gopacket.Packet, 256),
	}
}

func toPacket(raw []byte) gopacket.Packet {
	return gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
}

type apTransport struct{ m *fakeMedium }

func (t apTransport) Send(raw []byte) error {
	t.m.apToClient <- toPacket(raw)
	return nil
}

func (t apTransport) SendBestEffort(raw []byte) error { return t.Send(raw) }
func (t apTransport) Frames() <-chan gopacket.Packet  { return t.m.clientToAp }

type clientTransport struct{ m *fakeMedium }

func (t clientTransport) Send(raw []byte) error {
	t.m.clientToAp <- toPacket(raw)
	return nil
}
func (t clientTransport) Frames() <-chan gopacket.Packet { return t.m.apToClient }

func testConfig(enc Encryption) Config {
	return Config{
		SSID:       "TestNet",
		BSSID:      testAPMAC,
		Channel:    6,
		Encryption: enc,
		Karma:      true,
		Log:        func(string, ...any) {},
	}
}

func TestKarmaProbeResponse(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	// directed probe for a random ssid: must be answered (karma on)
	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "SomeRandomSSID", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)

	pkt := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtProbeResp)
	if ok, ssid := packets.Dot11ParseIDSSID(pkt); !ok || ssid != "SomeRandomSSID" {
		t.Fatalf("bad probe response ssid %q", ssid)
	}
}

func TestOpenAssociationAndData(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)

	assocCh := make(chan string, 1)
	cfg.OnAssociation = func(client net.HardwareAddr, ssid string) {
		assocCh <- ssid
	}
	dataCh := make(chan []byte, 1)
	cfg.OnClientData = func(client net.HardwareAddr, eth []byte) {
		dataCh <- eth
	}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// auth
	err, auth := packets.NewDot11Authentication(testCliMAC, testAPMAC, layers.Dot11AlgorithmOpen, 1, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(auth)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)

	// assoc
	err, assoc := packets.NewDot11AssociationRequestEx(testCliMAC, testAPMAC, "TestNet", 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(assoc)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAssociationResp)

	select {
	case ssid := <-assocCh:
		if ssid != "TestNet" {
			t.Fatalf("bad assoc ssid %q", ssid)
		}
	case <-time.After(time.Second):
		t.Fatal("no association callback")
	}

	// data frame from the client: ToDS, LLC/SNAP + fake IPv4 payload
	ipPayload := bytes.Repeat([]byte{0x45}, 20)
	body := append([]byte{0xaa, 0xaa, 0x03, 0, 0, 0, 0x08, 0x00}, ipPayload...)
	err, frame := packets.Serialize(
		&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
		&layers.Dot11{
			Address1: testAPMAC,
			Address2: testCliMAC,
			Address3: testAPMAC,
			Type:     layers.Dot11TypeData,
			Flags:    layers.Dot11FlagsToDS,
		},
		gopacket.Payload(body),
	)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	select {
	case eth := <-dataCh:
		if len(eth) < 14+20 {
			t.Fatalf("short ethernet frame %d bytes", len(eth))
		}
		if eth[12] != 0x08 || eth[13] != 0x00 {
			t.Fatalf("bad ethertype %x", eth[12:14])
		}
		if !bytes.Equal(eth[14:], ipPayload) {
			t.Fatal("payload mismatch")
		}
	case <-time.After(time.Second):
		t.Fatal("no client data callback")
	}
}

func TestWPA2HandshakeCapture(t *testing.T) {
	m := newfakeMediumWithTicker()
	cfg := testConfig(EncryptionWPA2)

	password := "supersecretpassword"
	type capture struct {
		m1, m2 gopacket.Packet
	}
	capCh := make(chan capture, 1)
	cfg.OnHandshake = func(client net.HardwareAddr, m1, m2 gopacket.Packet) {
		capCh <- capture{m1, m2}
	}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	client := &wpa.Client{STA: testCliMAC, Tx: clientTransport{m}}
	target := &wpa.Target{
		BSSID:    testAPMAC,
		ESSID:    "TestNet",
		Security: wpa.SecurityWPA2,
		SecurityIE: []byte{
			0x30, 0x14, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00,
			0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x00,
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	go client.Attempt(ctx, target, password, 500*time.Millisecond)

	select {
	case cap := <-capCh:
		// verify the M2 MIC with the real password: this proves the captured
		// half-handshake is crackable
		ok, key, _, _ := packets.Dot11ParseEAPOL(cap.m2, mustDot11(t, cap.m2))
		if !ok {
			t.Fatal("no EAPOL key in M2")
		}
		_, m1key, _, _ := packets.Dot11ParseEAPOL(cap.m1, mustDot11(t, cap.m1))
		pmk, err := wpa.PMK(password, "TestNet")
		if err != nil {
			t.Fatal(err)
		}
		ptk := wpa.DerivePTK(pmk, testAPMAC, testCliMAC, m1key.Nonce, key.Nonce)
		if !wpa.VerifyEAPOLMIC(cap.m2, key, wpa.MICVersionHMACSHA1, ptk.KCK) {
			t.Fatal("M2 MIC does not verify with the real password")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no handshake captured")
	}
}

func mustDot11(t *testing.T, pkt gopacket.Packet) *layers.Dot11 {
	t.Helper()
	ok, _, dot11 := packets.Dot11Parse(pkt)
	if !ok {
		t.Fatal("no dot11 layer")
	}
	return dot11
}

// newfakeMediumWithTicker mirrors newFakeMedium; separate to allow future tweaks.
func newfakeMediumWithTicker() *fakeMedium { return newFakeMedium() }

func TestClientsSortedByMAC(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)

	macs := []string{
		"02:00:00:00:00:cc",
		"02:00:00:00:00:11",
		"02:00:00:00:00:7a",
	}
	for _, m := range macs {
		hw, err := net.ParseMAC(m)
		if err != nil {
			t.Fatal(err)
		}
		ap.clients[m] = &clientState{mac: hw, assoc: true, lastAct: time.Now()}
	}

	clients := ap.Clients()
	if len(clients) != len(macs) {
		t.Fatalf("expected %d clients, got %d", len(macs), len(clients))
	}
	for i, want := range []string{macs[1], macs[2], macs[0]} {
		if clients[i].MAC != want {
			t.Fatalf("client %d: expected %s, got %s", i, want, clients[i].MAC)
		}
	}
}

// TestAnyDataClientActive verifies the steering hold: only associated clients
// with a real data path and recent activity pause attraction.
func TestAnyDataClientActive(t *testing.T) {
	newAP := func() *RogueAP { return New(testConfig(EncryptionOpen), nil) }
	add := func(ap *RogueAP, mac string, cl *clientState) {
		hw, err := net.ParseMAC(mac)
		if err != nil {
			t.Fatal(err)
		}
		cl.mac = hw
		ap.clients[mac] = cl
	}

	// an open-network client with traffic right now holds steering
	ap := newAP()
	add(ap, "02:00:00:00:00:01", &clientState{ssid: "Free", enc: EncryptionOpen, assoc: true, lastAct: time.Now()})
	if !ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("active open client not detected")
	}

	// a WPA2 client with installed keys holds steering
	ap = newAP()
	add(ap, "02:00:00:00:00:02", &clientState{ssid: "Net", enc: EncryptionWPA2, assoc: true, lastAct: time.Now(), w2: &wpa2State{installed: true}})
	if !ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("active installed client not detected")
	}

	// idle beyond the window: steering resumes
	ap = newAP()
	add(ap, "02:00:00:00:00:03", &clientState{ssid: "Free", enc: EncryptionOpen, assoc: true, lastAct: time.Now().Add(-time.Minute)})
	if ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("idle client should not hold steering")
	}

	// capture-mode (no keys, mid handshake-capture loop) never holds steering
	ap = newAP()
	add(ap, "02:00:00:00:00:04", &clientState{ssid: "Net", enc: EncryptionWPA2, assoc: true, lastAct: time.Now()})
	if ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("capture-mode client must not hold steering")
	}

	// handshake in flight (not installed yet) does not count as data path
	ap = newAP()
	add(ap, "02:00:00:00:00:05", &clientState{ssid: "Net", enc: EncryptionWPA2, assoc: true, lastAct: time.Now(), w2: &wpa2State{}})
	if ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("mid-handshake client must not hold steering")
	}

	// never associated: no
	ap = newAP()
	add(ap, "02:00:00:00:00:06", &clientState{ssid: "Free", enc: EncryptionOpen, lastAct: time.Now()})
	if ap.AnyDataClientActive(10 * time.Second) {
		t.Fatal("non-associated client must not hold steering")
	}
}
