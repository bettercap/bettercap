package packets

import (
	"bytes"
	"net"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	testClientSTA, _ = net.ParseMAC("de:ad:be:ef:00:01")
	testClientAP, _  = net.ParseMAC("de:ad:be:ef:00:02")
)

func decodeTestFrame(t *testing.T, raw []byte) (gopacket.Packet, *layers.Dot11) {
	t.Helper()
	packet := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := Dot11Parse(packet)
	if !ok {
		t.Fatal("could not parse generated frame")
	}
	return packet, dot11
}

func TestNewDot11Authentication(t *testing.T) {
	body := []byte{0x13, 0x00, 0xaa, 0xbb, 0xcc} // fake SAE-ish body
	// built as the AP would send it: from AP to station
	err, raw := NewDot11Authentication(testClientAP, testClientSTA, Dot11AlgorithmSAE, 1, body, 42)
	if err != nil {
		t.Fatal(err)
	}

	packet, dot11 := decodeTestFrame(t, raw)

	if !bytes.Equal(dot11.Address1, testClientSTA) || !bytes.Equal(dot11.Address2, testClientAP) {
		t.Fatalf("bad addresses: %v %v", dot11.Address1, dot11.Address2)
	}

	ok, auth := Dot11ParseAuthFrame(packet, dot11, testClientAP, testClientSTA)
	if !ok {
		t.Fatal("Dot11ParseAuthFrame failed")
	}
	if auth.Algorithm != Dot11AlgorithmSAE {
		t.Fatalf("bad algorithm %v", auth.Algorithm)
	}
	if auth.Transaction != 1 {
		t.Fatalf("bad transaction %d", auth.Transaction)
	}
	if !bytes.Equal(auth.Body, body) {
		t.Fatalf("bad body %x", auth.Body)
	}

	// a frame for a different station must not match
	if ok, _ := Dot11ParseAuthFrame(packet, dot11, testClientAP, testClientAP); ok {
		t.Fatal("matched frame for a different station")
	}
}

func TestNewDot11AuthenticationChallenge(t *testing.T) {
	challenge := bytes.Repeat([]byte{0x42}, 128)
	ie := append([]byte{byte(16), byte(len(challenge))}, challenge...)

	err, raw := NewDot11Authentication(testClientAP, testClientSTA, layers.Dot11AlgorithmSharedKey, 2, ie, 7)
	if err != nil {
		t.Fatal(err)
	}

	packet, dot11 := decodeTestFrame(t, raw)

	// sent by the AP to the station
	ok, auth := Dot11ParseAuthFrame(packet, dot11, testClientAP, testClientSTA)
	if !ok {
		t.Fatal("Dot11ParseAuthFrame failed")
	}
	if auth.Algorithm != layers.Dot11AlgorithmSharedKey || auth.Transaction != 2 {
		t.Fatalf("bad algo/transaction %v %d", auth.Algorithm, auth.Transaction)
	}
	if !bytes.Equal(auth.Challenge, challenge) {
		t.Fatalf("bad challenge (%d bytes)", len(auth.Challenge))
	}
}

func TestNewDot11WEPAuthentication(t *testing.T) {
	// IV(4) || fake ciphertext
	wepBody := append([]byte{0x01, 0x02, 0x03, 0x00}, bytes.Repeat([]byte{0xff}, 140)...)
	err, raw := NewDot11WEPAuthentication(testClientSTA, testClientAP, wepBody, 3)
	if err != nil {
		t.Fatal(err)
	}

	_, dot11 := decodeTestFrame(t, raw)
	if dot11.Type != layers.Dot11TypeMgmtAuthentication {
		t.Fatalf("bad type %v", dot11.Type)
	}
	if !dot11.Flags.WEP() {
		t.Fatal("WEP flag not set")
	}
	if !bytes.Equal(dot11.Payload, wepBody) {
		t.Fatalf("bad payload (%d bytes)", len(dot11.Payload))
	}
}

func TestNewDot11AssociationRequestEx(t *testing.T) {
	rsnIE := []byte{0x30, 0x14, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x00}

	err, raw := NewDot11AssociationRequestEx(testClientSTA, testClientAP, "test-essid", 9, rsnIE)
	if err != nil {
		t.Fatal(err)
	}

	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type != layers.Dot11TypeMgmtAssociationReq {
		t.Fatalf("bad type %v", dot11.Type)
	}

	// the raw RSN IE must be there, byte for byte
	if !bytes.Contains(raw, rsnIE) {
		t.Fatal("raw RSN IE not found in frame")
	}

	// and the SSID IE must be parseable
	ok, ssid := Dot11ParseIDSSID(packet)
	if !ok || ssid != "test-essid" {
		t.Fatalf("bad ssid %q", ssid)
	}

	// without security IE (WEP/open)
	err, raw = NewDot11AssociationRequestEx(testClientSTA, testClientAP, "open-net", 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, rsnIE) {
		t.Fatal("unexpected RSN IE in frame")
	}
}

func TestNewDot11EAPOLFrame(t *testing.T) {
	eapol := []byte{0x01, 0x03, 0x00, 0x5f, 0x02, 0x01} // fake EAPOL PDU
	err, raw := NewDot11EAPOLFrame(testClientSTA, testClientAP, 11, eapol)
	if err != nil {
		t.Fatal(err)
	}

	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type.MainType() != layers.Dot11TypeData {
		t.Fatalf("bad type %v", dot11.Type)
	}
	if !dot11.Flags.ToDS() {
		t.Fatal("ToDS flag not set")
	}
	if !bytes.Equal(dot11.Address1, testClientAP) || !bytes.Equal(dot11.Address2, testClientSTA) || !bytes.Equal(dot11.Address3, testClientAP) {
		t.Fatalf("bad addresses: %v %v %v", dot11.Address1, dot11.Address2, dot11.Address3)
	}

	// the frame must decode back up to the EAPOL payload
	if llc := packet.Layer(layers.LayerTypeLLC); llc == nil {
		t.Fatal("no LLC layer")
	}
	if !bytes.Contains(raw, eapol) {
		t.Fatal("EAPOL payload not found in frame")
	}
}

func TestDot11ParseAssocResp(t *testing.T) {
	err, raw := Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1: testClientSTA,
			Address2: testClientAP,
			Address3: testClientAP,
			Type:     layers.Dot11TypeMgmtAssociationResp,
		},
		&layers.Dot11MgmtAssociationResp{
			CapabilityInfo: capabilityInfo,
			Status:         layers.Dot11StatusSuccess,
			AID:            0xc001,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	packet, dot11 := decodeTestFrame(t, raw)

	ok, status, aid := Dot11ParseAssocResp(packet, dot11, testClientAP, testClientSTA)
	if !ok {
		t.Fatal("Dot11ParseAssocResp failed")
	}
	if status != layers.Dot11StatusSuccess {
		t.Fatalf("bad status %v", status)
	}
	if aid != 0xc001 {
		t.Fatalf("bad aid %x", aid)
	}

	// not an association response
	if ok, _, _ := Dot11ParseAssocResp(packet, dot11, testClientAP, testClientAP); ok {
		t.Fatal("matched frame for a different station")
	}
}
