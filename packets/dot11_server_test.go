package packets

import (
	"bytes"
	"net"
	"testing"

	"github.com/gopacket/gopacket/layers"
)

var (
	testSrvBSSID, _  = net.ParseMAC("de:ad:be:ef:00:10")
	testSrvClient, _ = net.ParseMAC("de:ad:be:ef:00:11")
)

func TestNewDot11ProbeResponse(t *testing.T) {
	err, raw := NewDot11ProbeResponse(testSrvBSSID, testSrvClient, "FreeWiFi", 6, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type != layers.Dot11TypeMgmtProbeResp {
		t.Fatalf("bad type %v", dot11.Type)
	}
	if !bytes.Equal(dot11.Address1, testSrvClient) || !bytes.Equal(dot11.Address2, testSrvBSSID) {
		t.Fatalf("bad addresses %v %v", dot11.Address1, dot11.Address2)
	}
	if ok, ssid := Dot11ParseIDSSID(packet); !ok || ssid != "FreeWiFi" {
		t.Fatalf("bad ssid %q", ssid)
	}
	if found, ch := Dot11ParseDSSet(packet); !found || ch != 6 {
		t.Fatalf("bad channel %d", ch)
	}
	if ok, enc, _, _ := Dot11ParseEncryption(packet, dot11); !ok || enc != "OPEN" {
		t.Fatalf("bad encryption %q", enc)
	}

	// with RSN IE it must parse as WPA2
	rsnIE := []byte{0x30, 0x14, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x00}
	err, raw = NewDot11ProbeResponse(testSrvBSSID, testSrvClient, "SecureNet", 11, rsnIE, 2)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 = decodeTestFrame(t, raw)
	if ok, enc, _, _ := Dot11ParseEncryption(packet, dot11); !ok || enc != "WPA2" {
		t.Fatalf("bad encryption %q", enc)
	}
	if !bytes.Contains(raw, rsnIE) {
		t.Fatal("RSN IE not found verbatim in frame")
	}
}

func TestNewDot11ProbeResponseWithRawIEs(t *testing.T) {
	extra := []byte{201, 4, 0x00, 0x10, 81, 6, 255, 3, 107, 0xaa, 0xbb}
	err, raw := NewDot11ProbeResponseWithRawIEs(testSrvBSSID, testSrvClient, "RawIES", 11, nil, 9, extra)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(raw, extra) {
		t.Fatalf("raw IEs were not appended verbatim: %x", raw)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type != layers.Dot11TypeMgmtProbeResp {
		t.Fatalf("bad type %v", dot11.Type)
	}
	if ok, ssid := Dot11ParseIDSSID(packet); !ok || ssid != "RawIES" {
		t.Fatalf("bad ssid %q", ssid)
	}
	if found, ch := Dot11ParseDSSet(packet); !found || ch != 11 {
		t.Fatalf("bad channel %d", ch)
	}
}

func TestNewDot11AuthResponse(t *testing.T) {
	err, raw := NewDot11AuthResponse(testSrvBSSID, testSrvClient, layers.Dot11StatusSuccess, 3)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	ok, auth := Dot11ParseAuthFrame(packet, dot11, testSrvBSSID, testSrvClient)
	if !ok {
		t.Fatal("Dot11ParseAuthFrame failed")
	}
	if auth.Algorithm != layers.Dot11AlgorithmOpen || auth.Transaction != 2 || auth.Status != layers.Dot11StatusSuccess {
		t.Fatalf("bad auth frame %+v", auth)
	}
}

func TestNewDot11AssociationResponse(t *testing.T) {
	err, raw := NewDot11AssociationResponse(testSrvBSSID, testSrvClient, 0xc001, true, 4)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	ok, status, aid := Dot11ParseAssocResp(packet, dot11, testSrvBSSID, testSrvClient)
	if !ok {
		t.Fatal("Dot11ParseAssocResp failed")
	}
	if status != layers.Dot11StatusSuccess || aid != 0xc001 {
		t.Fatalf("bad assoc resp status=%v aid=%x", status, aid)
	}
}

func TestNewDot11DataFromDS(t *testing.T) {
	payload := []byte{0xde, 0xad, 0xbe, 0xef}
	err, raw := NewDot11DataFromDS(testSrvClient, testSrvBSSID, testSrvBSSID, 0x0800, payload, 5)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type.MainType() != layers.Dot11TypeData || !dot11.Flags.FromDS() {
		t.Fatalf("bad data frame type=%v flags=%v", dot11.Type, dot11.Flags)
	}
	if !bytes.Contains(raw, payload) {
		t.Fatal("payload missing")
	}
	if llc := packet.Layer(layers.LayerTypeLLC); llc == nil {
		t.Fatal("no LLC layer")
	}
}

func TestNewDot11EAPOLM1(t *testing.T) {
	anonce := bytes.Repeat([]byte{0x42}, 32)
	err, raw := NewDot11EAPOLM1(testSrvBSSID, testSrvClient, anonce, 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	packet, dot11 := decodeTestFrame(t, raw)
	if dot11.Type.MainType() != layers.Dot11TypeData || !dot11.Flags.FromDS() {
		t.Fatalf("bad data frame type=%v", dot11.Type)
	}
	ok, key, apMac, staMac := Dot11ParseEAPOL(packet, dot11)
	if !ok {
		t.Fatal("no EAPOL key frame")
	}
	if !bytes.Equal(apMac, testSrvBSSID) || !bytes.Equal(staMac, testSrvClient) {
		t.Fatalf("bad eapol macs %v %v", apMac, staMac)
	}
	if !key.KeyACK || key.KeyMIC || key.Install || key.ReplayCounter != 1 {
		t.Fatalf("bad M1 key info %+v", key)
	}
	if !bytes.Equal(key.Nonce, anonce) {
		t.Fatalf("bad anonce %x", key.Nonce)
	}
}
