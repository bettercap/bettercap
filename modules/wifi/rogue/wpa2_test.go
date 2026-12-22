package rogue

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// TestWPA2DuplicateM2ResendsSameM3 verifies the authenticator answers a
// duplicate M2 with the very same M3: bumping the replay counter would
// desync the M4 the client sends for the first M3 it received.
func TestWPA2DuplicateM2ResendsSameM3(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2)
	cfg.Password = "supersecretpassword"
	cfg.Log = func(f string, a ...any) { t.Logf(f, a...) }

	ap := New(cfg, apTransport{m})

	cl := &clientState{
		mac:     testCliMAC,
		ssid:    "TestNet",
		enc:     EncryptionWPA2,
		assoc:   true,
		lastAct: time.Now(),
		assocAt: time.Now(),
	}
	// injected before Start: no goroutines read the client map yet
	ap.clients[testCliMAC.String()] = cl

	ap.Start()
	defer ap.Stop()

	ap.wpa2Start(cl) // sends M1

	// nextKey reads until an EAPOL key frame matching the predicate (M1
	// retransmits and beacons are skipped)
	nextKey := func(what string, match func(*layers.EAPOLKey) bool) (gopacket.Packet, *layers.EAPOLKey) {
		deadline := time.After(3 * time.Second)
		for {
			select {
			case pkt := <-m.apToClient:
				dot11 := mustDot11(t, pkt)
				if dot11.Type.MainType() != layers.Dot11TypeData {
					continue
				}
				ok, key, _, _ := packets.Dot11ParseEAPOL(pkt, dot11)
				if !ok || !match(key) {
					continue
				}
				return pkt, key
			case <-deadline:
				t.Fatalf("timeout waiting for %s", what)
				return nil, nil
			}
		}
	}

	_, m1key := nextKey("M1", func(k *layers.EAPOLKey) bool { return k.KeyACK && !k.KeyMIC })

	pmk, err := wpa.PMK("supersecretpassword", "TestNet")
	if err != nil {
		t.Fatal(err)
	}
	snonce := bytes.Repeat([]byte{0x42}, 32)
	ptk := wpa.DerivePTK(pmk, testAPMAC, testCliMAC, m1key.Nonce, snonce)
	rsnIE := []byte{
		0x30, 0x14, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00,
		0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x00,
	}
	m2, err := wpa.BuildEAPOLM2(m1key, wpa.MICVersionHMACSHA1, snonce, rsnIE, ptk.KCK)
	if err != nil {
		t.Fatal(err)
	}
	err, m2frame := packets.NewDot11EAPOLFrame(testCliMAC, testAPMAC, 7, m2)
	if err != nil {
		t.Fatal(err)
	}

	// first M2 -> first M3
	m.clientToAp <- toPacket(m2frame)
	_, m3a := nextKey("M3", func(k *layers.EAPOLKey) bool { return k.Install })

	// duplicate M2 -> M3 again, with an unchanged replay counter
	m.clientToAp <- toPacket(m2frame)
	_, m3b := nextKey("M3 (duplicate M2)", func(k *layers.EAPOLKey) bool { return k.Install })

	if m3a.ReplayCounter != m3b.ReplayCounter {
		t.Fatalf("duplicate M2 changed the M3 replay counter: %d then %d", m3a.ReplayCounter, m3b.ReplayCounter)
	}
}

// TestWPA2FullHandshakeAndData runs the full authenticator against a real
// supplicant: the 4-way handshake completes with the configured password and
// protected data flows in both directions.
func TestWPA2FullHandshakeAndData(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2)
	cfg.Password = "supersecretpassword"
	cfg.Log = func(f string, a ...any) { t.Logf(f, a...) }
	password := "supersecretpassword"

	dataCh := make(chan []byte, 1)
	cfg.OnClientData = func(client net.HardwareAddr, eth []byte) {
		dataCh <- eth
	}

	type capture struct {
		m1, m2 gopacket.Packet
	}
	capCh := make(chan capture, 1)
	cfg.OnHandshake = func(client net.HardwareAddr, m1, m2 gopacket.Packet) {
		select {
		case capCh <- capture{m1, m2}:
		default:
		}
	}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	client := &wpa.Client{STA: testCliMAC, Tx: clientTransport{m}, NoDeauth: true}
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
	attemptDone := make(chan bool, 1)
	go func() {
		ok, _ := client.Attempt(ctx, target, password, 500*time.Millisecond)
		attemptDone <- ok
	}()

	// precompute the PMK: the M4 must be queued before the client verifies
	// M3 and deauthenticates, there is no time for PBKDF2 in between
	pmk, err := wpa.PMK(password, "TestNet")
	if err != nil {
		t.Fatal(err)
	}

	// wait for the rogue to process M2 (it then sends M3): the capture
	// callback carries M1 and M2, everything needed to compute the PTK
	var ptk *wpa.PTK
	var m1key, m2key *layers.EAPOLKey
	select {
	case cap := <-capCh:
		var ok bool
		ok, m2key, _, _ = packets.Dot11ParseEAPOL(cap.m2, mustDot11(t, cap.m2))
		if !ok {
			t.Fatal("no EAPOL key in M2")
		}
		_, m1key, _, _ = packets.Dot11ParseEAPOL(cap.m1, mustDot11(t, cap.m1))
		ptk = wpa.DerivePTK(pmk, testAPMAC, testCliMAC, m1key.Nonce, m2key.Nonce)
	case <-time.After(5 * time.Second):
		t.Fatal("no handshake captured")
	}

	// answer M3 with M4 immediately, before the client completes its attempt
	// and deauthenticates: replay is M1's + 1 (incremented when M3 was sent)
	m4, err := wpa.BuildEAPOLM4(&layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyLength:            16,
		ReplayCounter:        m1key.ReplayCounter + 1,
	}, wpa.MICVersionHMACSHA1, ptk.KCK)
	if err != nil {
		t.Fatal(err)
	}
	err, frame := packets.NewDot11EAPOLFrame(testCliMAC, testAPMAC, 99, m4)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	// the client verifies M3 and ends its attempt
	select {
	case ok := <-attemptDone:
		if !ok {
			t.Fatal("client attempt failed (bad M3?)")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("client attempt did not complete")
	}

	// the AP must mark the client's keys as installed
	installed := false
	for i := 0; i < 50; i++ {
		if ap.wpa2KeysInstalled(testCliMAC) {
			installed = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !installed {
		t.Fatal("client keys not installed after M4")
	}

	// client to AP: protected ToDS data frame carrying a fake IPv4 payload
	ipPayload := bytes.Repeat([]byte{0x45}, 20)
	llc := append([]byte{0xaa, 0xaa, 0x03, 0, 0, 0, 0x08, 0x00}, ipPayload...)
	aad := wpa.CCMPBuildAAD(true, false, true, 0x08, testAPMAC, testCliMAC, testAPMAC, false, 0)
	nonce := wpa.CCMPBuildNonce(0, testCliMAC, 0)
	ct, mic, err := wpa.CCMPEncryptPayload(ccmpTK(ptk), nonce, aad, llc)
	if err != nil {
		t.Fatal(err)
	}
	protected := append(append([]byte(nil), wpa.CCMPHeader(0, 0)...), ct...)
	protected = append(protected, mic...)
	err, frame = packets.Serialize(
		&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
		&layers.Dot11{
			Address1: testAPMAC,
			Address2: testCliMAC,
			Address3: testAPMAC,
			Type:     layers.Dot11TypeData,
			Flags:    layers.Dot11FlagsToDS | layers.Dot11FlagsWEP,
		},
		gopacket.Payload(protected),
	)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	select {
	case eth := <-dataCh:
		if !bytes.Equal(eth[14:], ipPayload) {
			t.Fatal("decrypted payload mismatch")
		}
	case <-time.After(time.Second):
		t.Fatal("no decrypted data from the client")
	}

	// AP to client: ask the AP to send an ethernet payload, decrypt it here
	// (the client's attempt is over, nobody else reads the channel now)
	gwMAC, _ := net.ParseMAC("de:ad:be:ef:00:fe")
	outEth := append(append(append([]byte(nil), testCliMAC...), gwMAC...), 0x08, 0x00)
	outEth = append(outEth, ipPayload...)
	ap.sendToClient(testCliMAC, outEth)

	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-m.apToClient:
			dot11 := mustDot11(t, pkt)
			if dot11.Type.MainType() != layers.Dot11TypeData || !dot11.Flags.WEP() {
				continue
			}
			pn, _, ok := wpa.CCMPParseHeader(dot11.Payload)
			if !ok {
				t.Fatal("bad CCMP header from the AP")
			}
			aad := wpa.CCMPBuildAAD(true, true, false, 0x08, testCliMAC, testAPMAC, gwMAC, false, 0)
			nonce := wpa.CCMPBuildNonce(0, testAPMAC, pn)
			body := dot11.Payload
			plain, err := wpa.CCMPDecryptPayload(ccmpTK(ptk), nonce, aad, body[wpa.CCMPHeaderLen:len(body)-8], body[len(body)-8:])
			if err != nil {
				t.Fatalf("could not decrypt AP frame: %v", err)
			}
			if !bytes.Equal(plain[8:], ipPayload) {
				t.Fatal("AP payload mismatch")
			}
			return
		case <-deadline:
			t.Fatal("no protected data from the AP")
		}
	}
}

// TestWPA2ClientServices runs a client through the full 4-way handshake and
// then exercises the over-the-air services steered clients depend on: DHCP
// (DISCOVER -> OFFER -> REQUEST -> ACK + lease) and the ARP responder that
// answers for the client's previous gateway. Everything flows through the
// encrypted data path, exactly as on the radio.
func TestWPA2ClientServices(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA2)
	cfg.Password = "supersecretpassword"
	cfg.Log = func(f string, a ...any) { t.Logf(f, a...) }
	dhcpCfg := testDHCPConfig()
	cfg.DHCP = &dhcpCfg

	leaseCh := make(chan net.IP, 1)
	cfg.OnLease = func(client net.HardwareAddr, ip net.IP) {
		select {
		case leaseCh <- ip:
		default:
		}
	}

	type capture struct {
		m1, m2 gopacket.Packet
	}
	capCh := make(chan capture, 1)
	cfg.OnHandshake = func(client net.HardwareAddr, m1, m2 gopacket.Packet) {
		select {
		case capCh <- capture{m1, m2}:
		default:
		}
	}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	client := &wpa.Client{STA: testCliMAC, Tx: clientTransport{m}, NoDeauth: true}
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
	attemptDone := make(chan bool, 1)
	go func() {
		ok, _ := client.Attempt(ctx, target, "supersecretpassword", 500*time.Millisecond)
		attemptDone <- ok
	}()

	pmk, err := wpa.PMK("supersecretpassword", "TestNet")
	if err != nil {
		t.Fatal(err)
	}

	var ptk *wpa.PTK
	var m1key *layers.EAPOLKey
	select {
	case cap := <-capCh:
		var ok bool
		var m2key *layers.EAPOLKey
		ok, m2key, _, _ = packets.Dot11ParseEAPOL(cap.m2, mustDot11(t, cap.m2))
		if !ok {
			t.Fatal("no EAPOL key in M2")
		}
		_, m1key, _, _ = packets.Dot11ParseEAPOL(cap.m1, mustDot11(t, cap.m1))
		ptk = wpa.DerivePTK(pmk, testAPMAC, testCliMAC, m1key.Nonce, m2key.Nonce)
	case <-time.After(5 * time.Second):
		t.Fatal("no handshake captured")
	}

	m4, err := wpa.BuildEAPOLM4(&layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyLength:            16,
		ReplayCounter:        m1key.ReplayCounter + 1,
	}, wpa.MICVersionHMACSHA1, ptk.KCK)
	if err != nil {
		t.Fatal(err)
	}
	err, frame := packets.NewDot11EAPOLFrame(testCliMAC, testAPMAC, 99, m4)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	select {
	case ok := <-attemptDone:
		if !ok {
			t.Fatal("client attempt failed (bad M3?)")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("client attempt did not complete")
	}

	installed := false
	for i := 0; i < 50; i++ {
		if ap.wpa2KeysInstalled(testCliMAC) {
			installed = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !installed {
		t.Fatal("client keys not installed after M4")
	}

	// sendProtected encrypts an LLC-prefixed payload as a ToDS data frame
	// from the client, with Address3 as the L2 destination
	sendProtected := func(a3 net.HardwareAddr, plain []byte) {
		t.Helper()
		aad := wpa.CCMPBuildAAD(true, false, true, 0x08, testAPMAC, testCliMAC, a3, false, 0)
		nonce := wpa.CCMPBuildNonce(0, testCliMAC, 0)
		ct, mic, err := wpa.CCMPEncryptPayload(ccmpTK(ptk), nonce, aad, plain)
		if err != nil {
			t.Fatal(err)
		}
		protected := append(append([]byte(nil), wpa.CCMPHeader(0, 0)...), ct...)
		protected = append(protected, mic...)
		err, frame := packets.Serialize(
			&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
			&layers.Dot11{
				Address1: testAPMAC,
				Address2: testCliMAC,
				Address3: a3,
				Type:     layers.Dot11TypeData,
				Flags:    layers.Dot11FlagsToDS | layers.Dot11FlagsWEP,
			},
			gopacket.Payload(protected),
		)
		if err != nil {
			t.Fatal(err)
		}
		m.clientToAp <- toPacket(frame)
	}

	// readReply waits for the next protected unicast data frame to the client
	// and returns it decrypted (LLC prefixed)
	readReply := func(what string) []byte {
		t.Helper()
		deadline := time.After(2 * time.Second)
		for {
			select {
			case pkt := <-m.apToClient:
				dot11 := mustDot11(t, pkt)
				if dot11.Type.MainType() != layers.Dot11TypeData || !dot11.Flags.WEP() {
					continue
				}
				if !bytes.Equal(dot11.Address1, testCliMAC) {
					continue
				}
				pn, _, ok := wpa.CCMPParseHeader(dot11.Payload)
				if !ok {
					t.Fatalf("bad CCMP header in %s", what)
				}
				aad := wpa.CCMPBuildAAD(true, true, false, 0x08, testCliMAC, testAPMAC, dot11.Address3, false, 0)
				nonce := wpa.CCMPBuildNonce(0, testAPMAC, pn)
				body := dot11.Payload
				plain, err := wpa.CCMPDecryptPayload(ccmpTK(ptk), nonce, aad, body[wpa.CCMPHeaderLen:len(body)-8], body[len(body)-8:])
				if err != nil {
					t.Fatalf("could not decrypt %s: %v", what, err)
				}
				return plain
			case <-deadline:
				t.Fatalf("no %s from the AP", what)
				return nil
			}
		}
	}

	// --- DHCP -------------------------------------------------------------
	// a broadcast DISCOVER must come back as a unicast OFFER for 10.0.0.100
	buildDHCPPayload := func(dhcp []byte) []byte {
		udpLen := 8 + len(dhcp)
		ipLen := 20 + udpLen
		ip := make([]byte, 20)
		ip[0] = 0x45
		binary.BigEndian.PutUint16(ip[2:], uint16(ipLen))
		ip[8] = 64
		ip[9] = 17
		ip[16], ip[17], ip[18], ip[19] = 0xff, 0xff, 0xff, 0xff
		binary.BigEndian.PutUint16(ip[10:], ipChecksum(ip))
		udp := make([]byte, 8)
		binary.BigEndian.PutUint16(udp[0:], 68)
		binary.BigEndian.PutUint16(udp[2:], 67)
		binary.BigEndian.PutUint16(udp[4:], uint16(udpLen))
		payload := []byte{0xaa, 0xaa, 0x03, 0, 0, 0, 0x08, 0x00}
		payload = append(payload, ip...)
		payload = append(payload, udp...)
		return append(payload, dhcp...)
	}

	// parseBOOTP unwraps a decrypted LLC + IPv4 + UDP + BOOTP payload
	parseBOOTP := func(plain []byte) []byte {
		t.Helper()
		if len(plain) < 8+20+8 || !bytes.Equal(plain[:3], []byte{0xaa, 0xaa, 0x03}) {
			t.Fatalf("malformed decrypted payload (%d bytes)", len(plain))
		}
		ipPkt := plain[8:]
		ihl := int(ipPkt[0]&0x0f) * 4
		if len(ipPkt) < ihl+8 {
			t.Fatal("truncated IP/UDP in decrypted payload")
		}
		return ipPkt[ihl+8:]
	}

	sendProtected(network.BroadcastHw, buildDHCPPayload(buildDiscover(testCliMAC, dhcpDiscover)))
	bootp := parseBOOTP(readReply("DHCP OFFER"))
	if msgType, _ := dhcpOptions(bootp); msgType != dhcpOffer {
		t.Fatalf("expected an OFFER, got type %d", msgType)
	}
	if yiaddr := net.IP(bootp[16:20]); yiaddr.String() != "10.0.0.100" {
		t.Fatalf("bad offered address %s", yiaddr)
	}

	// a REQUEST for the offered address must produce the ACK and the lease
	sendProtected(network.BroadcastHw, buildDHCPPayload(buildRequest(testCliMAC, net.ParseIP("10.0.0.100"))))
	bootp = parseBOOTP(readReply("DHCP ACK"))
	if msgType, _ := dhcpOptions(bootp); msgType != dhcpAck {
		t.Fatalf("expected an ACK, got type %d", msgType)
	}

	select {
	case ip := <-leaseCh:
		if ip.String() != "10.0.0.100" {
			t.Fatalf("bad lease callback address %s", ip)
		}
	case <-time.After(time.Second):
		t.Fatal("no lease callback")
	}
	if got := ap.dhcp.LeaseFor(testCliMAC); got == nil || got.String() != "10.0.0.100" {
		t.Fatalf("no recorded lease for the client: %v", got)
	}

	// --- ARP responder ------------------------------------------------------
	// a steered client ARPs its previous gateway: we must answer as the BSSID
	// or it declares the link dead and roams back before DHCP even starts
	oldGw, _ := net.ParseMAC("58:11:22:34:2f:b8")
	arpBody := []byte{0, 1, 0x08, 0x00, 6, 4, 0, 1}
	arpBody = append(arpBody, testCliMAC...)
	arpBody = append(arpBody, net.ParseIP("192.168.50.234").To4()...)
	arpBody = append(arpBody, make([]byte, 6)...)
	arpBody = append(arpBody, net.ParseIP("192.168.50.1").To4()...)
	arpReq := append([]byte{0xaa, 0xaa, 0x03, 0, 0, 0, 0x08, 0x06}, arpBody...)

	sendProtected(oldGw, arpReq)
	arpReply := readReply("ARP reply")
	if len(arpReply) < 8+28 {
		t.Fatalf("malformed ARP reply (%d bytes)", len(arpReply))
	}
	arp := arpReply[8:]
	if arp[6] != 0 || arp[7] != 2 {
		t.Fatalf("not an ARP reply: op %x", arp[6:8])
	}
	if got := net.IP(arp[14:18]); got.String() != "192.168.50.1" {
		t.Fatalf("ARP reply claims %s, want the client's old gateway", got)
	}
	if got := net.HardwareAddr(arp[8:14]); !bytes.Equal(got, testAPMAC) {
		t.Fatalf("ARP reply sender %s, want our BSSID", got)
	}
}
