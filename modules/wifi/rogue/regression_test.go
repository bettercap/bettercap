package rogue

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// ---------------------------------------------------------------------------
// bug 1: malformed CCMP frames (header but no room for the MIC) must be
// dropped, not crash the process
// ---------------------------------------------------------------------------

func TestCCMPShortPayloadsDropped(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2), apTransport{m})
	defer ap.Stop()

	// a client with "installed" keys, so wpa2Decrypt reaches the parsing logic
	ptk := &wpa.PTK{TK: make([]byte, 16)}
	ap.mu.Lock()
	ap.clients[testCliMAC.String()] = &clientState{
		mac:   testCliMAC,
		assoc: true,
		w2:    &wpa2State{ptk: ptk, installed: true},
	}
	ap.mu.Unlock()

	for size := wpa.CCMPHeaderLen; size < wpa.CCMPHeaderLen+8; size++ {
		payload := make([]byte, size)
		payload[3] = 0x20 // extended IV bit: the header parses, the MIC is missing
		dot11 := &layers.Dot11{
			Address1: testAPMAC,
			Address2: testCliMAC,
			Address3: testAPMAC,
			Type:     layers.Dot11TypeData,
			Flags:    layers.Dot11FlagsToDS | layers.Dot11FlagsWEP,
		}
		dot11.Payload = payload
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic on %d-byte protected payload: %v", size, r)
				}
			}()
			if plain, ok := ap.wpa2Decrypt(testCliMAC, dot11); ok || plain != nil {
				t.Fatalf("%d-byte protected payload was accepted", size)
			}
		}()
	}
}

// ---------------------------------------------------------------------------
// bug 2: attacker-controlled state must stay bounded and shut down cleanly
// ---------------------------------------------------------------------------

func TestClientAndPNLBounds(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	defer ap.Stop()

	// flood unique clients (via the authenticator path, which allocates state)
	for i := 0; i < maxTrackedClients+50; i++ {
		mac := net.HardwareAddr{0x02, 0x00, byte(i >> 16), byte(i >> 8), byte(i), 0x01}
		ap.mu.Lock()
		cl := ap.clientLocked(mac)
		cl.lastAct = time.Now()
		ap.mu.Unlock()
	}
	ap.mu.RLock()
	nClients := len(ap.clients)
	ap.mu.RUnlock()
	if nClients > maxTrackedClients {
		t.Fatalf("clients table grew past the cap: %d", nClients)
	}

	// flood unique probing clients and unique SSIDs per client
	for i := 0; i < maxTrackedClients+50; i++ {
		mac := fmt.Sprintf("02:00:00:%02x:%02x:%02x", i>>16&0xff, i>>8&0xff, i&0xff)
		ap.learnSSID(mac, "SomeSSID")
	}
	ap.mu.RLock()
	nPnl := len(ap.pnl)
	ap.mu.RUnlock()
	if nPnl > maxTrackedClients {
		t.Fatalf("pnl table grew past the cap: %d", nPnl)
	}

	for i := 0; i < maxClientSSIDs+20; i++ {
		ap.learnSSID(testCliMAC.String(), fmt.Sprintf("SSID-%d", i))
	}
	ap.mu.RLock()
	nSSIDs := len(ap.pnl[testCliMAC.String()])
	ap.mu.RUnlock()
	if nSSIDs > maxClientSSIDs {
		t.Fatalf("per-client ssid list grew past the cap: %d", nSSIDs)
	}
}

func TestGlobalSSIDEvictionCleansSecurity(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	defer ap.Stop()

	// more networks than the global cap, each with a learned posture
	for i := 0; i < maxTrackedSSIDs+10; i++ {
		ssid := fmt.Sprintf("Net-%d", i)
		ap.SeedSSID(ssid)
		ap.LearnSecurity(ssid, EncryptionWPA2)
		ap.LearnSecurityIE(ssid, []byte{0x30, 0x01, 0x00})
		ap.learnSSID(testCliMAC.String(), ssid)
	}

	ap.mu.RLock()
	defer ap.mu.RUnlock()
	if len(ap.globalPnl) > maxTrackedSSIDs {
		t.Fatalf("global pnl grew past the cap: %d", len(ap.globalPnl))
	}
	if len(ap.security) > len(ap.globalPnl) || len(ap.secIE) > len(ap.globalPnl) {
		t.Fatalf("security state not evicted with the ssid: global=%d security=%d secIE=%d",
			len(ap.globalPnl), len(ap.security), len(ap.secIE))
	}
	for ssid := range ap.security {
		if _, ok := ap.globalPnl[ssid]; !ok {
			t.Fatalf("security entry %q without a global pnl entry", ssid)
		}
	}
	for ssid := range ap.secIE {
		if _, ok := ap.globalPnl[ssid]; !ok {
			t.Fatalf("secIE entry %q without a global pnl entry", ssid)
		}
	}
}

func TestDHCPLeasePruning(t *testing.T) {
	cfg := testDHCPConfig()
	cfg.Lease = 50 * time.Millisecond
	srv := NewDHCPServer(cfg)

	for i := 0; i < 10; i++ {
		mac := net.HardwareAddr{0x02, 0xaa, 0, 0, byte(i >> 8), byte(i)}
		if _, _, err := srv.Handle(buildDiscover(mac, dhcpRequest), mac); err != nil {
			t.Fatal(err)
		}
	}
	srv.mu.Lock()
	n := len(srv.leases)
	srv.mu.Unlock()
	if n != 10 {
		t.Fatalf("expected 10 leases, got %d", n)
	}

	time.Sleep(80 * time.Millisecond)

	// the next request prunes the expired ones
	mac := net.HardwareAddr{0x02, 0xbb, 0, 0, 0, 1}
	if _, _, err := srv.Handle(buildDiscover(mac, dhcpRequest), mac); err != nil {
		t.Fatal(err)
	}
	srv.mu.Lock()
	n = len(srv.leases)
	srv.mu.Unlock()
	if n != 1 {
		t.Fatalf("expired leases not pruned: %d entries left", n)
	}
}

func TestPEAPReassemblyBounds(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})
	defer ap.Stop()

	cl := &clientState{mac: testCliMAC, assoc: true}
	ec := &eapClient{id: 1}
	cl.eap = ec
	ap.mu.Lock()
	ap.clients[testCliMAC.String()] = cl
	ap.mu.Unlock()

	// a fragment declaring a huge total length is rejected immediately
	big := []byte{eapTLSFlagLength, 0xff, 0xff, 0xff, 0xff}
	big = append(big, bytes.Repeat([]byte{0x16}, 16)...)
	ap.handlePEAPData(testCliMAC, cl, ec, 1, big)
	if len(ec.rxBuf) != 0 {
		t.Fatalf("oversized conversation buffered %d bytes", len(ec.rxBuf))
	}
	if ec.tlsStarted {
		t.Fatal("TLS started from an oversized conversation")
	}

	// fragments accumulating past the cap are dropped and the conn closed
	frag := append([]byte{eapTLSFlagMore}, bytes.Repeat([]byte{0x16}, 1000)...)
	for i := 0; i < (maxPEAPReassembly/1000)+2; i++ {
		ap.handlePEAPData(testCliMAC, cl, ec, 1, frag)
	}
	if len(ec.rxBuf) > maxPEAPReassembly {
		t.Fatalf("reassembly grew past the cap: %d", len(ec.rxBuf))
	}
	if ec.conn == nil || !ec.conn.closed {
		t.Fatal("oversized conversation connection not closed")
	}
}

func TestStopClosesPEAPGoroutines(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})
	ap.Start()

	// simulate a client with a TLS goroutine blocked on a read
	cl := &clientState{mac: testCliMAC, assoc: true}
	ec := &eapClient{id: 1}
	ec.conn = newEAPTLSConn(ap, ec, testCliMAC)
	cl.eap = ec
	ap.mu.Lock()
	ap.clients[testCliMAC.String()] = cl
	ap.mu.Unlock()

	exited := make(chan bool, 1)
	ap.wg.Add(1)
	go func() {
		defer ap.wg.Done()
		buf := make([]byte, 16)
		ec.conn.Read(buf) // blocks until the conn is closed
		exited <- true
	}()

	// Stop must close the connection, making the goroutine exit promptly
	stopped := make(chan bool, 1)
	go func() {
		ap.Stop()
		stopped <- true
	}()

	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("blocked PEAP goroutine did not exit on Stop")
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not return with a blocked PEAP goroutine")
	}
}

// ---------------------------------------------------------------------------
// bug 3: per-SSID security must drive per-client traffic processing
// ---------------------------------------------------------------------------

// an open base AP must still capture M2 of a client associating to a karma
// SSID learned as WPA2
func TestOpenBaseCapturesM2ForLearnedWPA2SSID(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen) // open base network
	password := "supersecretpassword"

	type capture struct {
		m1, m2 gopacket.Packet
	}
	capCh := make(chan capture, 1)
	cfg.OnHandshake = func(client net.HardwareAddr, m1, m2 gopacket.Packet) {
		capCh <- capture{m1, m2}
	}

	ap := New(cfg, apTransport{m})
	ap.LearnSecurity("HomeWiFi", EncryptionWPA2)
	ap.Start()
	defer ap.Stop()

	client := &wpa.Client{STA: testCliMAC, Tx: clientTransport{m}, NoDeauth: true}
	target := &wpa.Target{
		BSSID:    testAPMAC,
		ESSID:    "HomeWiFi", // karma SSID with a learned WPA2 posture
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
		// the captured M2 must verify with the client's password: crackable
		ok, key, _, _ := packets.Dot11ParseEAPOL(cap.m2, mustDot11(t, cap.m2))
		if !ok {
			t.Fatal("no EAPOL key in M2")
		}
		_, m1key, _, _ := packets.Dot11ParseEAPOL(cap.m1, mustDot11(t, cap.m1))
		pmk, err := wpa.PMK(password, "HomeWiFi")
		if err != nil {
			t.Fatal(err)
		}
		ptk := wpa.DerivePTK(pmk, testAPMAC, testCliMAC, m1key.Nonce, key.Nonce)
		if !wpa.VerifyEAPOLMIC(cap.m2, key, wpa.MICVersionHMACSHA1, ptk.KCK) {
			t.Fatal("M2 MIC does not verify with the client password")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no handshake captured for the learned WPA2 ssid on an open base")
	}
}

// a WPA2 base AP must accept plaintext traffic from a client that associated
// to a karma SSID learned as open
func TestWPA2BaseAcceptsPlaintextFromLearnedOpenSSID(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2) // WPA2 base network (capture-only)

	dataCh := make(chan []byte, 1)
	cfg.OnClientData = func(client net.HardwareAddr, eth []byte) {
		dataCh <- eth
	}

	ap := New(cfg, apTransport{m})
	ap.LearnSecurity("CafeGuest", EncryptionOpen)
	ap.Start()
	defer ap.Stop()

	// auth + assoc to the learned-open karma SSID
	err, auth := packets.NewDot11Authentication(testCliMAC, testAPMAC, layers.Dot11AlgorithmOpen, 1, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(auth)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)

	err, assoc := packets.NewDot11AssociationRequestEx(testCliMAC, testAPMAC, "CafeGuest", 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(assoc)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAssociationResp)

	// plaintext data frame: under the global WPA2 posture it would be dropped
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
		if !bytes.Equal(eth[14:], ipPayload) {
			t.Fatal("payload mismatch")
		}
	case <-time.After(time.Second):
		t.Fatal("plaintext traffic of a learned-open ssid dropped on a WPA2 base")
	}
}

// ---------------------------------------------------------------------------
// bug 4: enterprise beacons must carry the privacy flag and the 802.1X RSN IE
// ---------------------------------------------------------------------------

func TestEnterpriseBeaconPrivacy(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})

	ap.sendBeacon("CorpNet", 1)

	pkt := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtBeacon)
	dot11 := mustDot11(t, pkt)
	_, enc, _, _ := packets.Dot11ParseEncryption(pkt, dot11)
	if enc == "" {
		t.Fatal("enterprise beacon does not set the privacy flag")
	}

	// the RSN IE must advertise 802.1X (AKM 00-0f-ac-01), not PSK
	found := false
	for _, layer := range pkt.Layers() {
		if ie, ok := layer.(*layers.Dot11InformationElement); ok && ie.ID == layers.Dot11InformationElementIDRSNInfo {
			if bytes.Contains(ie.Info, []byte{0x00, 0x0f, 0xac, 0x01}) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("enterprise beacon lacks the 802.1X RSN IE")
	}
}

// ---------------------------------------------------------------------------
// bug 5: the MSCHAPv2 output must be valid hashcat mode 5500 input
// ---------------------------------------------------------------------------

func TestMSCHAPv2HashcatFormat(t *testing.T) {
	// RFC 2759 section 9.2 known-answer vector
	peer, _ := hex.DecodeString("21402324255e262a28295f2b3a337c7e")
	auth, _ := hex.DecodeString("5b5d7c7d7b3f2f3e3c2c602132262628")
	ntResp, _ := hex.DecodeString("82309ecd8d708b5ea08faa3981cd83544233114a3d85d6df")

	got := mschapv2Hash("User", peer, auth, ntResp)
	want := "User::::82309ecd8d708b5ea08faa3981cd83544233114a3d85d6df:d02e4386bce91226"
	if got != want {
		t.Fatalf("bad hashcat string:\n got %s\nwant %s", got, want)
	}
}

// ---------------------------------------------------------------------------
// bug 2 (cont.): hot SSIDs and credential dedup need hard caps; the PEAP
// connection buffer must refuse data once the conversation is dead
// ---------------------------------------------------------------------------

func TestHotSSIDBound(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	defer ap.Stop()

	for i := 0; i < maxHotSSIDs+20; i++ {
		ap.markHot(fmt.Sprintf("hot-%d", i))
	}
	ap.mu.RLock()
	n := len(ap.hotSSIDs)
	ap.mu.RUnlock()
	if n > maxHotSSIDs {
		t.Fatalf("hotSSIDs grew past the cap: %d", n)
	}
}

func TestCredSeenBound(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})
	defer ap.Stop()

	for i := 0; i < maxTrackedClients+50; i++ {
		ap.fireCred(CredEvent{
			Client:   fmt.Sprintf("02:00:00:00:%02x:%02x", i>>8&0xff, i&0xff),
			Username: fmt.Sprintf("user-%d", i),
			Hash:     "x",
		})
	}
	ap.mu.RLock()
	n := len(ap.credSeen)
	ap.mu.RUnlock()
	if n > maxTrackedClients {
		t.Fatalf("credSeen grew past the cap: %d", n)
	}
}

func TestEAPConnFeedAfterCloseAndBound(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})
	defer ap.Stop()

	ec := &eapClient{id: 1}
	conn := newEAPTLSConn(ap, ec, testCliMAC)

	conn.feed([]byte{1, 2, 3})
	conn.Close()
	conn.feed([]byte{4, 5, 6}) // must be refused
	if conn.rdBuf.Len() != 3 {
		t.Fatalf("feed after close accumulated %d bytes", conn.rdBuf.Len())
	}

	// a flood beyond the hard limit closes the connection instead of growing
	ec2 := &eapClient{id: 1}
	conn2 := newEAPTLSConn(ap, ec2, testCliMAC)
	conn2.feed(make([]byte, maxPEAPReassembly+1))
	if !conn2.closed {
		t.Fatal("oversized feed did not close the connection")
	}
	if conn2.rdBuf.Len() != 0 {
		t.Fatalf("oversized feed buffered %d bytes", conn2.rdBuf.Len())
	}
}

func TestEAPStateClosedAfterTLSExit(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA2Enterprise), apTransport{m})
	ap.Start()
	defer ap.Stop()

	ap.mu.Lock()
	cl := ap.clientLocked(testCliMAC)
	cl.assoc = true
	ec := &eapClient{id: 1}
	cl.eap = ec
	ap.mu.Unlock()

	// a junk "client hello": the TLS handshake fails, the goroutine must
	// close the conversation on its way out
	hello := append([]byte{eapTLSFlagLength, 0, 0, 0, 8}, []byte{0x16, 0x03, 0x01, 0xff, 0xff, 0xff, 0xff, 0xff}...)
	ap.handlePEAPData(testCliMAC, cl, ec, 1, hello)

	closed := false
	for i := 0; i < 100; i++ {
		ec.conn.mu.Lock()
		closed = ec.conn.closed
		ec.conn.mu.Unlock()
		if closed {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !closed {
		t.Fatal("connection not closed after the TLS goroutine exited")
	}

	// late records must not accumulate without a reader
	ap.handlePEAPData(testCliMAC, cl, ec, 2, append([]byte{0}, []byte{9, 9, 9}...))
	ec.conn.mu.Lock()
	n := ec.conn.rdBuf.Len()
	ec.conn.mu.Unlock()
	if n != 0 {
		t.Fatalf("dead conversation accumulated %d bytes", n)
	}
}

// ---------------------------------------------------------------------------
// bug 3 (cont.): open beacons must be classified as open
// ---------------------------------------------------------------------------

func TestOpenBeaconClassification(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	defer ap.Stop()

	err, raw := packets.NewDot11Beacon(packets.Dot11ApConfig{
		SSID:       "CafeWiFi",
		BSSID:      testCliMAC,
		Channel:    6,
		Encryption: false,
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	pkt := toPacket(raw)
	ap.handleBeacon(pkt, mustDot11(t, pkt))

	if got := ap.securityFor("CafeWiFi"); got != EncryptionOpen {
		t.Fatalf("open beacon classified as %v", got)
	}
}

// ---------------------------------------------------------------------------
// bug 5 (cont.): domain-qualified usernames
// ---------------------------------------------------------------------------

func TestMSCHAPv2HashcatFormatDomain(t *testing.T) {
	// RFC 2759 section 9.2 vector, with the Name field domain-qualified: the
	// challenge hash must still be computed on the bare account name
	peer, _ := hex.DecodeString("21402324255e262a28295f2b3a337c7e")
	auth, _ := hex.DecodeString("5b5d7c7d7b3f2f3e3c2c602132262628")
	ntResp, _ := hex.DecodeString("82309ecd8d708b5ea08faa3981cd83544233114a3d85d6df")

	got := mschapv2Hash(`BIGCO\User`, peer, auth, ntResp)
	want := "User::BIGCO::82309ecd8d708b5ea08faa3981cd83544233114a3d85d6df:d02e4386bce91226"
	if got != want {
		t.Fatalf("bad hashcat string:\n got %s\nwant %s", got, want)
	}
}
