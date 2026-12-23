package wifi

import (
	"encoding/binary"
	"net"
	"testing"

	"github.com/bettercap/bettercap/v2/packets"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func wifiTestWPSInfo(responseType byte) []byte {
	attr := func(id uint16, value ...byte) []byte {
		b := make([]byte, 4+len(value))
		binary.BigEndian.PutUint16(b[0:2], id)
		binary.BigEndian.PutUint16(b[2:4], uint16(len(value)))
		copy(b[4:], value)
		return b
	}
	var info []byte
	info = append(info, attr(0x104a, 0x20)...)         // Version 2.0
	info = append(info, attr(0x1044, 0x02)...)         // State Configured
	info = append(info, attr(0x103b, responseType)...) // Response Type
	return info
}

func wifiTestWPSIE(responseType byte) *layers.Dot11InformationElement {
	return &layers.Dot11InformationElement{
		ID:   layers.Dot11InformationElementIDVendor,
		OUI:  []byte{0x00, 0x50, 0xf2, 0x04},
		Info: wifiTestWPSInfo(responseType),
	}
}

func wifiTestRawWPSIE(responseType byte) []byte {
	info := wifiTestWPSInfo(responseType)
	ie := make([]byte, 2+4+len(info))
	ie[0] = byte(layers.Dot11InformationElementIDVendor)
	ie[1] = byte(4 + len(info))
	copy(ie[2:], []byte{0x00, 0x50, 0xf2, 0x04})
	copy(ie[6:], info)
	return ie
}

func TestUpdateInfoWPSAttribution(t *testing.T) {
	sess := createMockSession()
	mod := NewWiFiModule(sess)

	apBSSID, _ := net.ParseMAC("02:11:22:33:44:55")
	sta, _ := net.ParseMAC("02:aa:bb:cc:dd:ee")
	ap, _ := sess.WiFi.AddIfNew("wps-target", apBSSID.String(), 2412, -40)

	// Association Request from a WPS client: Address3 is the AP BSSID, but
	// this WPS IE belongs to the client and must not mark the AP as WPS.
	body := append([]byte{0, 0, 0, 0}, wifiTestRawWPSIE(0x01)...)
	raw := make([]byte, 24+len(body))
	raw[0] = 0x00 // Association Request
	copy(raw[4:10], apBSSID)
	copy(raw[10:16], sta)
	copy(raw[16:22], apBSSID)
	copy(raw[24:], body)
	pkt := gopacket.NewPacket(raw, layers.LayerTypeDot11, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	dot11 := pkt.Layer(layers.LayerTypeDot11).(*layers.Dot11)
	mod.updateInfo(dot11, pkt)
	if ap.HasWPS() {
		t.Fatalf("client association WPS IE attributed to AP: %v", ap.WPSInfo())
	}

	// A real AP Beacon with WPS must still be parsed and attributed.
	err, beacon := packets.NewDot11Beacon(packets.Dot11ApConfig{SSID: "wps-target", BSSID: apBSSID, Channel: 1}, 0, wifiTestWPSIE(0x03))
	if err != nil {
		t.Fatal(err)
	}
	pkt = gopacket.NewPacket(beacon, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := packets.Dot11Parse(pkt)
	if !ok {
		t.Fatal("failed to decode beacon")
	}
	mod.updateInfo(dot11, pkt)
	if !ap.HasWPS() || ap.WPSInfo()["Version"] != "2.0" || ap.WPSInfo()["Response Type"] != "AP" {
		t.Fatalf("AP beacon WPS not attributed: %v", ap.WPSInfo())
	}
}
