package rogue

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func TestANQPCapabilityListBody(t *testing.T) {
	ap := New(testConfig(EncryptionWPA2Enterprise), nil)
	want := []byte{0x01, 0x01, 0x05, 0x01, 0x07, 0x01, 0x0c, 0x01} // 257, 261, 263, 268
	if got := ap.anqpCapabilityListBody(); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}

	// with a PLMN configured, the 3GPP info id (264) is offered too
	ap.cfg.PasspointMCCMNC = "00101"
	want = []byte{0x01, 0x01, 0x05, 0x01, 0x07, 0x01, 0x08, 0x01, 0x0c, 0x01}
	if got := ap.anqpCapabilityListBody(); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestANQPRoamingConsortiumBody(t *testing.T) {
	ois := [][]byte{
		{0x5a, 0x03, 0xba, 0x00, 0x00}, // OpenRoaming (OUI-36)
		{0x00, 0x1b, 0xc5, 0x04, 0x60}, // eduroam (OUI-36)
	}
	// [len][OI] duples, no count byte (hostapd anqp_add_roaming_consortium)
	want := []byte{0x05, 0x5a, 0x03, 0xba, 0x00, 0x00, 0x05, 0x00, 0x1b, 0xc5, 0x04, 0x60}
	if got := anqpRoamingConsortiumBody(ois); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestPasspointRoamingConsortiumBody(t *testing.T) {
	ois := [][]byte{
		{0x5a, 0x03, 0xba, 0x00, 0x00},
		{0x00, 0x1b, 0xc5, 0x04, 0x60},
	}
	// beacon element: count 0, OI#1/#2 length nibbles 0x55, then the OIs
	// (hostapd hostapd_eid_roaming_consortium)
	want := []byte{0x00, 0x55, 0x5a, 0x03, 0xba, 0x00, 0x00, 0x00, 0x1b, 0xc5, 0x04, 0x60}
	if got := passpointRoamingConsortiumBody(ois); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}

	// a single OI: high nibble stays 0
	ois = ois[:1]
	want = []byte{0x00, 0x05, 0x5a, 0x03, 0xba, 0x00, 0x00}
	if got := passpointRoamingConsortiumBody(ois); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestANQPNAIRealmBody(t *testing.T) {
	want := []byte{
		0x01, 0x00, // one realm
		0x26, 0x00, // realm data length: 38 bytes
		0x00, // encoding: RFC 4282 UTF-8
		0x0b, // realm length
		'e', 'x', 'a', 'm', 'p', 'l', 'e', '.', 'c', 'o', 'm',
		0x04,                               // four EAP method entries
		0x05, 0x19, 0x01, 0x03, 0x01, 0x1a, // PEAP, inner EAP MSCHAPv2
		0x05, 0x19, 0x01, 0x03, 0x01, 0x06, // PEAP, inner EAP GTC
		0x05, 0x15, 0x01, 0x02, 0x01, 0x01, // TTLS, non-EAP inner PAP
		0x05, 0x15, 0x01, 0x02, 0x01, 0x04, // TTLS, non-EAP inner MSCHAPv2
	}
	if got := anqpNAIRealmBody([]string{"example.com"}); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestANQPDomainNameBody(t *testing.T) {
	want := append([]byte{0x0b}, []byte("example.com")...)
	want = append(want, 0x08)
	want = append(want, []byte("test.org")...)
	if got := anqpDomainNameBody([]string{"example.com", "test.org"}); !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestANQP3GPPBody(t *testing.T) {
	// PLMN nibble encoding per 3GPP TS 24.008 (wpa_supplicant plmn_id_match)
	for mccmnc, plmn := range map[string][]byte{
		"00101":  {0x00, 0xf1, 0x10}, // 2 digit MNC: MNC3 = 0xf
		"310260": {0x13, 0x00, 0x62}, // 3 digit MNC
	} {
		want := append([]byte{0x00, 0x06, 0x00, 0x04, 0x01}, plmn...)
		if got := anqp3GPPBody(mccmnc); !bytes.Equal(got, want) {
			t.Fatalf("%s: got %x, want %x", mccmnc, got, want)
		}
	}
}

// gasInitialRequestBody builds the action frame body of a GAS Initial Request
// as wpa_supplicant sends it (gas.c gas_anqp_build_initial_req).
func gasInitialRequestBody(dialogToken byte, query []byte) []byte {
	body := []byte{
		packets.Dot11ActionCatPublic,
		packets.Dot11ActionGASInitialRequest,
		dialogToken,
		0x6c, 0x02, 0x00, 0x00, // advertisement protocol element: ANQP
		byte(len(query)), byte(len(query) >> 8),
	}
	return append(body, query...)
}

func TestParseDot11GASInitialRequest(t *testing.T) {
	// conforming query: the ID list wrapped in a Query List element (256)
	query := []byte{0x00, 0x01, 0x04, 0x00, 0x01, 0x01, 0x07, 0x01}
	token, ids, ok := packets.ParseDot11GASInitialRequest(gasInitialRequestBody(0x7b, query))
	if !ok || token != 0x7b {
		t.Fatalf("parse failed: ok=%v token=%x", ok, token)
	}
	if len(ids) != 2 || ids[0] != 257 || ids[1] != 263 {
		t.Fatalf("bad ids %v", ids)
	}

	// non-conforming raw ID list (no Query List wrapper)
	token, ids, ok = packets.ParseDot11GASInitialRequest(gasInitialRequestBody(0x7b, []byte{0x01, 0x01, 0x07, 0x01}))
	if !ok || token != 0x7b || len(ids) != 2 || ids[0] != 257 || ids[1] != 263 {
		t.Fatalf("raw list: ok=%v token=%x ids=%v", ok, token, ids)
	}

	// direct element query (a specific NAI realm): the element's own id
	realmQuery := append([]byte{0x07, 0x01, 0x03, 0x00}, []byte("abc")...)
	_, ids, ok = packets.ParseDot11GASInitialRequest(gasInitialRequestBody(0x7b, realmQuery))
	if !ok || len(ids) != 1 || ids[0] != 263 {
		t.Fatalf("direct query: ok=%v ids=%v", ok, ids)
	}

	// truncated query length: tolerated, answered with what arrived
	body := gasInitialRequestBody(0x7b, []byte{0x01, 0x01, 0x07})
	body[7] = 0xff // query request length way beyond the actual data
	_, ids, ok = packets.ParseDot11GASInitialRequest(body)
	if !ok || len(ids) != 1 || ids[0] != 257 {
		t.Fatalf("truncated: ok=%v ids=%v", ok, ids)
	}

	// not a GAS initial request
	if _, _, ok = packets.ParseDot11GASInitialRequest([]byte{0x04, 0x0c, 0x00}); ok {
		t.Fatal("comeback request parsed as initial request")
	}
	if _, _, ok = packets.ParseDot11GASInitialRequest([]byte{0x05, 0x0a, 0x00}); ok {
		t.Fatal("wrong category parsed")
	}
	// non-ANQP advertisement protocol
	bad := gasInitialRequestBody(0x7b, query)
	bad[6] = 0x01
	if _, _, ok = packets.ParseDot11GASInitialRequest(bad); ok {
		t.Fatal("non-ANQP protocol parsed")
	}
}

// sendGASInitialRequest transmits a client->AP GAS Initial Request action
// frame (Address1 = DA = AP, Address2 = SA = client, Address3 = BSSID).
func sendGASInitialRequest(t *testing.T, m *fakeMedium, query []byte) {
	t.Helper()
	err, frame := packets.Serialize(
		&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
		&layers.Dot11{
			Address1:       testAPMAC,
			Address2:       testCliMAC,
			Address3:       testAPMAC,
			Type:           layers.Dot11TypeMgmtAction,
			SequenceNumber: 1,
		},
		gopacket.Payload(gasInitialRequestBody(0x42, query)),
	)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)
}

// parseGASInitialResponse validates a GAS Initial Response frame body and
// returns the ANQP elements of its payload as info id -> body.
func parseGASInitialResponse(t *testing.T, pkt gopacket.Packet, dialogToken byte) map[uint16][]byte {
	t.Helper()
	_, _, dot11 := packets.Dot11Parse(pkt)
	body := dot11.Payload
	// category, action, token, status, comeback delay, adv proto IE, length
	want := []byte{
		packets.Dot11ActionCatPublic,
		packets.Dot11ActionGASInitialResponse,
		dialogToken,
		0x00, 0x00, // status: success
		0x00, 0x00, // no comeback delay
		0x6c, 0x02, 0x7f, 0x00, // advertisement protocol element (hostapd encoding)
	}
	if len(body) < len(want)+2 || !bytes.Equal(body[:len(want)], want) {
		t.Fatalf("bad GAS initial response header %x", body)
	}
	respLen := int(binary.LittleEndian.Uint16(body[len(want):]))
	payload := body[len(want)+2:]
	if respLen != len(payload) {
		t.Fatalf("query response length %d, payload %d", respLen, len(payload))
	}
	elements := make(map[uint16][]byte)
	for len(payload) >= 4 {
		id := binary.LittleEndian.Uint16(payload)
		elen := int(binary.LittleEndian.Uint16(payload[2:]))
		payload = payload[4:]
		if elen > len(payload) {
			t.Fatalf("truncated ANQP element %d", id)
		}
		elements[id] = payload[:elen]
		payload = payload[elen:]
	}
	return elements
}

func passpointTestConfig() Config {
	cfg := testConfig(EncryptionWPA2Enterprise)
	cfg.Passpoint = true
	cfg.PasspointOIs = [][]byte{{0x5a, 0x03, 0xba, 0x00, 0x00}, {0x00, 0x1b, 0xc5, 0x04, 0x60}}
	cfg.PasspointRealms = []string{"example.com"}
	cfg.PasspointDomains = []string{"example.com"}
	cfg.PasspointMCCMNC = "00101"
	return cfg
}

func TestPasspointGASExchange(t *testing.T) {
	m := newFakeMedium()
	cfg := passpointTestConfig()

	type query struct {
		client net.HardwareAddr
		ids    []uint16
	}
	queryCh := make(chan query, 1)
	cfg.OnPasspointQuery = func(client net.HardwareAddr, infoIDs []uint16) {
		queryCh <- query{client, infoIDs}
	}

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// ask for everything we answer, wrapped in a Query List element
	wanted := []uint16{257, 261, 263, 264, 268}
	q := []byte{0x00, 0x01, byte(len(wanted) * 2), 0x00}
	for _, id := range wanted {
		q = binary.LittleEndian.AppendUint16(q, id)
	}
	sendGASInitialRequest(t, m, q)

	pkt := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAction)
	elements := parseGASInitialResponse(t, pkt, 0x42)
	for _, id := range wanted {
		if _, found := elements[id]; !found {
			t.Fatalf("ANQP element %d missing from the response", id)
		}
	}
	// spot check the exact bodies
	if want := anqp3GPPBody("00101"); !bytes.Equal(elements[264], want) {
		t.Fatalf("3GPP element %x, want %x", elements[264], want)
	}
	if want := anqpDomainNameBody(cfg.PasspointDomains); !bytes.Equal(elements[268], want) {
		t.Fatalf("domain element %x, want %x", elements[268], want)
	}

	// the query callback must have fired with the leaking client MAC
	select {
	case got := <-queryCh:
		if !bytes.Equal(got.client, testCliMAC) {
			t.Fatalf("query from %s, want %s", got.client, testCliMAC)
		}
		if len(got.ids) != len(wanted) {
			t.Fatalf("query ids %v", got.ids)
		}
	case <-time.After(time.Second):
		t.Fatal("no OnPasspointQuery callback")
	}
}

func TestPasspointUnknownIDsSkipped(t *testing.T) {
	m := newFakeMedium()
	ap := New(passpointTestConfig(), apTransport{m})
	ap.Start()
	defer ap.Stop()

	// 272 (ANQP Neighbor Report) and unknown ones are silently skipped
	q := []byte{0x00, 0x01, 0x06, 0x00, 0x10, 0x01, 0x34, 0x12, 0x0c, 0x01}
	sendGASInitialRequest(t, m, q)

	pkt := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAction)
	elements := parseGASInitialResponse(t, pkt, 0x42)
	if len(elements) != 1 {
		t.Fatalf("expected only the domain name element, got %v", elements)
	}
	if _, found := elements[268]; !found {
		t.Fatalf("domain name element missing: %v", elements)
	}
}

func TestPasspointAdvertisement(t *testing.T) {
	m := newFakeMedium()
	ap := New(passpointTestConfig(), apTransport{m})
	ap.Start()
	defer ap.Stop()

	pkt := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtBeacon)
	interworking, roaming, extcap, hs20 := false, false, false, false
	for _, layer := range pkt.Layers() {
		ie, ok := layer.(*layers.Dot11InformationElement)
		if !ok {
			continue
		}
		switch ie.ID {
		case layers.Dot11InformationElementIDInterworking:
			// free public access network with internet
			interworking = len(ie.Info) == 1 && ie.Info[0] == 0x13
		case layers.Dot11InformationElementIDRoamingConsortium:
			roaming = bytes.Equal(ie.Info, passpointRoamingConsortiumBody(ap.cfg.PasspointOIs))
		case layers.Dot11InformationElementIDExtCapability:
			// bit 31: interworking service
			extcap = len(ie.Info) >= 4 && ie.Info[3]&0x80 != 0
		case layers.Dot11InformationElementIDVendor:
			// gopacket keeps the OUI type in OUI (4 bytes)
			hs20 = len(ie.OUI) == 4 && bytes.Equal(ie.OUI, []byte{0x50, 0x6f, 0x9a, 0x10}) &&
				bytes.Equal(ie.Info, []byte{0x10})
		}
	}
	if !interworking || !roaming || !extcap || !hs20 {
		t.Fatalf("incomplete passpoint advertisement: interworking=%v roaming=%v extcap=%v hs20=%v",
			interworking, roaming, extcap, hs20)
	}
}

func TestPasspointDisabledNoGASResponse(t *testing.T) {
	m := newFakeMedium()
	cfg := passpointTestConfig()
	cfg.Passpoint = false

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	q := []byte{0x00, 0x01, 0x02, 0x00, 0x01, 0x01}
	sendGASInitialRequest(t, m, q)

	// only beacons are expected: no action frame within the window
	deadline := time.After(300 * time.Millisecond)
	for {
		select {
		case pkt := <-m.apToClient:
			if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtAction {
				t.Fatal("GAS response sent with passpoint disabled")
			}
		case <-deadline:
			return
		}
	}
}
