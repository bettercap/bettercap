package packets

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

const (
	wpsTestAttrVersion      = 0x104a
	wpsTestAttrState        = 0x1044
	wpsTestAttrResponseType = 0x103b
)

func wpsTestAttr(id uint16, value ...byte) []byte {
	b := make([]byte, 4+len(value))
	binary.BigEndian.PutUint16(b[0:2], id)
	binary.BigEndian.PutUint16(b[2:4], uint16(len(value)))
	copy(b[4:], value)
	return b
}

func wpsTestInfo(responseType byte) []byte {
	var info []byte
	info = append(info, wpsTestAttr(wpsTestAttrVersion, 0x20)...)
	info = append(info, wpsTestAttr(wpsTestAttrState, 0x02)...)
	info = append(info, wpsTestAttr(wpsTestAttrResponseType, responseType)...)
	return info
}

func wpsTestIE(responseType byte) *layers.Dot11InformationElement {
	return &layers.Dot11InformationElement{
		ID:   layers.Dot11InformationElementIDVendor,
		OUI:  bytes.Clone(wpsSignatureBytes),
		Info: wpsTestInfo(responseType),
	}
}

func wpsTestRawIE(responseType byte) []byte {
	info := wpsTestInfo(responseType)
	ie := make([]byte, 2+len(wpsSignatureBytes)+len(info))
	ie[0] = byte(layers.Dot11InformationElementIDVendor)
	ie[1] = byte(len(wpsSignatureBytes) + len(info))
	copy(ie[2:], wpsSignatureBytes)
	copy(ie[2+len(wpsSignatureBytes):], info)
	return ie
}

func decodeDot11MgmtFrame(t *testing.T, fc byte, a1, a2, a3 net.HardwareAddr, body []byte) (gopacket.Packet, *layers.Dot11) {
	t.Helper()
	raw := make([]byte, 24+len(body))
	raw[0] = fc
	copy(raw[4:10], a1)
	copy(raw[10:16], a2)
	copy(raw[16:22], a3)
	copy(raw[24:], body)
	pkt := gopacket.NewPacket(raw, layers.LayerTypeDot11, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	dot11, ok := pkt.Layer(layers.LayerTypeDot11).(*layers.Dot11)
	if !ok || dot11 == nil {
		t.Fatal("failed to decode Dot11 layer")
	}
	return pkt, dot11
}

func TestDot11ParseWPSAccessPointFrames(t *testing.T) {
	bssid, _ := net.ParseMAC("02:11:22:33:44:55")
	broadcast := net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	sta, _ := net.ParseMAC("02:aa:bb:cc:dd:ee")

	// A legitimate WSC IE from the AP in a Beacon.
	err, raw := NewDot11Beacon(Dot11ApConfig{SSID: "wps-ap", BSSID: bssid, Channel: 1}, 0, wpsTestIE(0x03))
	if err != nil {
		t.Fatal(err)
	}
	pkt := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, gotBSSID, info := Dot11ParseWPS(pkt, pkt.Layer(layers.LayerTypeDot11).(*layers.Dot11))
	if !ok || !bytes.Equal(gotBSSID, bssid) || info["Version"] != "2.0" || info["Response Type"] != "AP" {
		t.Fatalf("beacon WPS not parsed: ok=%v bssid=%v info=%v", ok, gotBSSID, info)
	}

	// A Probe Response from the AP is also authoritative.
	err, raw = NewDot11ProbeResponse(bssid, broadcast, "wps-ap", 6, nil, 1, wpsTestIE(0x03))
	if err != nil {
		t.Fatal(err)
	}
	pkt = gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, gotBSSID, info = Dot11ParseWPS(pkt, pkt.Layer(layers.LayerTypeDot11).(*layers.Dot11))
	if !ok || !bytes.Equal(gotBSSID, bssid) || info["Version"] != "2.0" {
		t.Fatalf("probe response WPS not parsed: ok=%v bssid=%v info=%v", ok, gotBSSID, info)
	}

	// Directed Probe Request from a client: Address3 is the AP BSSID, but
	// Address2 is the client, so it must not be attributed to the AP.
	probeBody := wpsTestRawIE(0x00)
	pkt, dot11 := decodeDot11MgmtFrame(t, 0x40, bssid, sta, bssid, probeBody)
	if ok, bssidOut, info := Dot11ParseWPS(pkt, dot11); ok || bssidOut != nil || info != nil {
		t.Fatalf("client probe request attributed to AP: bssid=%v info=%v", bssidOut, info)
	}

	// Association Request from a client with a WPS IE.
	assocBody := append([]byte{0, 0, 0, 0}, wpsTestRawIE(0x01)...)
	pkt, dot11 = decodeDot11MgmtFrame(t, 0x00, bssid, sta, bssid, assocBody)
	if ok, bssidOut, info := Dot11ParseWPS(pkt, dot11); ok || bssidOut != nil || info != nil {
		t.Fatalf("client association request attributed to AP: bssid=%v info=%v", bssidOut, info)
	}

	// Beacon with a mismatched transmitter/BSSID is not trusted.
	pkt, dot11 = decodeDot11MgmtFrame(t, 0x80, broadcast, sta, bssid, append(make([]byte, 12), wpsTestRawIE(0x03)...))
	if ok, bssidOut, info := Dot11ParseWPS(pkt, dot11); ok || bssidOut != nil || info != nil {
		t.Fatalf("mismatched transmitter attributed: bssid=%v info=%v", bssidOut, info)
	}

	// A Beacon whose WPS Response Type is Enrollee is not an AP WPS IE.
	pkt, dot11 = decodeDot11MgmtFrame(t, 0x80, broadcast, bssid, bssid, append(make([]byte, 12), wpsTestRawIE(0x01)...))
	if ok, bssidOut, info := Dot11ParseWPS(pkt, dot11); ok || bssidOut != nil || info != nil {
		t.Fatalf("non-AP response type attributed: bssid=%v info=%v", bssidOut, info)
	}

	// Management frames with DS bits set are malformed/not AP WPS frames.
	raw = make([]byte, 24+12+len(wpsTestRawIE(0x03)))
	raw[0] = 0x80
	raw[1] = 0x01 // ToDS
	copy(raw[4:10], broadcast)
	copy(raw[10:16], bssid)
	copy(raw[16:22], bssid)
	copy(raw[36:], wpsTestRawIE(0x03))
	pkt = gopacket.NewPacket(raw, layers.LayerTypeDot11, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	dot11 = pkt.Layer(layers.LayerTypeDot11).(*layers.Dot11)
	if ok, _, _ := Dot11ParseWPS(pkt, dot11); ok {
		t.Fatal("accepted WPS IE from frame with DS bits set")
	}
}

func TestDot11ParseWPSRejectsClientWPSOnly(t *testing.T) {
	bssid, _ := net.ParseMAC("02:11:22:33:44:55")
	sta, _ := net.ParseMAC("02:aa:bb:cc:dd:ee")

	probeBody := wpsTestRawIE(0x00)
	pkt, dot11 := decodeDot11MgmtFrame(t, 0x40, bssid, sta, bssid, probeBody)
	if ok, _, info := Dot11ParseWPS(pkt, dot11); ok {
		t.Fatalf("unexpected WPS info %v", info)
	}

	// A malformed/empty WPS IE must not produce a successful parse.
	body := append(make([]byte, 12), 221, 4, 0x00, 0x50, 0xf2, 0x04)
	pkt, dot11 = decodeDot11MgmtFrame(t, 0x80, net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, bssid, bssid, body)
	if ok, _, info := Dot11ParseWPS(pkt, dot11); ok {
		t.Fatalf("accepted empty WPS IE: %v", info)
	}
}
