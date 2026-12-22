package packets

import (
	"bytes"
	"net"
	"reflect"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func TestDot11Vars(t *testing.T) {
	var units = []struct {
		got interface{}
		exp interface{}
	}{
		{openFlags, 1057},
		{wpaFlags, 1041},
		{fakeApRates, []byte{0x82, 0x84, 0x8b, 0x96, 0x0c, 0x12, 0x18, 0x24}},
		{fakeApESRates, []byte{0x30, 0x48, 0x60, 0x6c}},
		{fakeApWpaRSN, []byte{
			0x01, 0x00, // RSN Version 1
			0x00, 0x0f, 0xac, 0x02, // Group Cipher Suite : 00-0f-ac TKIP
			0x02, 0x00, // 2 Pairwise Cipher Suites (next two lines)
			0x00, 0x0f, 0xac, 0x04, // AES Cipher / CCMP
			0x00, 0x0f, 0xac, 0x02, // TKIP Cipher
			0x01, 0x00, // 1 Authentication Key Management Suite (line below)
			0x00, 0x0f, 0xac, 0x02, // Pre-Shared Key
			0x00, 0x00,
		}},
		{wpaSignatureBytes, []byte{0, 0x50, 0xf2, 1}},
	}
	for _, u := range units {
		if !reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

func BuildDot11ApConfig() Dot11ApConfig {
	ssid := "I still love Ruby, don't worry!"
	bssid, _ := net.ParseMAC("pi:ca:tw:as:he:re")
	channel := 1
	encryption := false

	config := Dot11ApConfig{
		SSID:       ssid,
		BSSID:      bssid,
		Channel:    channel,
		Encryption: encryption,
	}

	return config
}

func TestDot11ApConfig(t *testing.T) {
	ssid := "I still love Ruby, don't worry!"
	bssid, _ := net.ParseMAC("pi:ca:tw:as:he:re")
	channel := 1
	encryption := false

	config := Dot11ApConfig{
		SSID:       ssid,
		BSSID:      bssid,
		Channel:    channel,
		Encryption: encryption,
	}

	var units = []struct {
		got interface{}
		exp interface{}
	}{
		{config.SSID, ssid},
		{config.BSSID, bssid},
		{config.Channel, channel},
		{config.Encryption, encryption},
	}

	for _, u := range units {
		if !reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

func TestDot11Info(t *testing.T) {
	id := layers.Dot11InformationElementIDSSID
	info := []byte{}

	dot11InfoElement := Dot11Info(id, info)

	var units = []struct {
		got interface{}
		exp interface{}
	}{
		{dot11InfoElement.ID, id},
		{dot11InfoElement.Length, uint8(len(info))},
		{dot11InfoElement.Info, info},
	}

	for _, u := range units {
		if !reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

func TestNewDot11Beacon(t *testing.T) {
	conf := BuildDot11ApConfig()
	seq := uint16(0)

	err, bytes := NewDot11Beacon(conf, seq)

	if err != nil {
		t.Error(err)
	}

	if len(bytes) <= 0 {
		t.Error("unable to create new dot11 beacon")
	}
}

func TestNewDot11Deauth(t *testing.T) {
	mac, _ := net.ParseMAC("00:00:00:00:00:00")
	seq := uint16(0)

	err, bytes := NewDot11Deauth(mac, mac, mac, seq)

	if err != nil {
		t.Error(err)
	}

	if len(bytes) <= 0 {
		t.Error("unable to create new dot11 beacon")
	}
}

func TestNewDot11CSAAction(t *testing.T) {
	client, _ := net.ParseMAC("de:ad:be:ef:00:01")
	bssid, _ := net.ParseMAC("de:ad:be:ef:ca:fe")

	err, raw := NewDot11CSAAction(client, bssid, 11, 7)
	if err != nil {
		t.Fatal(err)
	}

	pkt := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := Dot11Parse(pkt)
	if !ok {
		t.Fatal("could not parse CSA action frame")
	}
	if dot11.Type != layers.Dot11TypeMgmtAction {
		t.Fatalf("bad type %v", dot11.Type)
	}
	// category 0 (spectrum management), action 4 (channel switch), then the
	// CSA information element with the target channel
	want := []byte{0, 4, byte(layers.Dot11InformationElementIDSwitchChannelAnnounce), 3, 0, 11, 1}
	if !bytes.Equal(dot11.Payload, want) {
		t.Fatalf("bad CSA payload %x", dot11.Payload)
	}
}

func TestNewDot11BTMRequest(t *testing.T) {
	client, _ := net.ParseMAC("de:ad:be:ef:00:01")
	apBSSID, _ := net.ParseMAC("de:ad:be:ef:ca:fe")
	rogueBSSID, _ := net.ParseMAC("00:11:22:33:44:55")

	prefRogue := uint8(255)
	prefReal := uint8(0)
	candidates := []Dot11NeighborReport{
		{BSSID: rogueBSSID, Channel: 6, Preference: &prefRogue},
		{BSSID: apBSSID, Channel: 11, Preference: &prefReal},
	}

	err, raw := NewDot11BTMRequest(client, apBSSID, 9,
		BTMModePreferredCandidateList|BTMModeAbridged|BTMModeDisassociationImminent,
		30, 255, candidates, 7)
	if err != nil {
		t.Fatal(err)
	}

	pkt := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := Dot11Parse(pkt)
	if !ok {
		t.Fatal("could not parse BTM request frame")
	}
	if dot11.Type != layers.Dot11TypeMgmtAction {
		t.Fatalf("bad type %v", dot11.Type)
	}
	if !bytes.Equal(dot11.Address1, client) || !bytes.Equal(dot11.Address2, apBSSID) {
		t.Fatalf("bad addressing %s %s", dot11.Address1, dot11.Address2)
	}

	// category 10 (WNM), action 7 (BTM request), dialog 9, mode 0x07,
	// disassoc timer 30, validity 255, then the two neighbor report elements
	want := []byte{
		10, 7, 9, 0x07, 30, 0, 255,
		52, 16, // neighbor report element, 16 bytes
		0x00, 0x11, 0x22, 0x33, 0x44, 0x55, // rogue BSSID
		0, 0, 0, 0, // bssid info
		81, 6, 6, // op class 81, channel 6, ERP
		3, 1, 255, // preference subelement
		52, 16,
		0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe,
		0, 0, 0, 0,
		81, 11, 6,
		3, 1, 0,
	}
	if !bytes.Equal(dot11.Payload, want) {
		t.Fatalf("bad BTM payload:\n got %x\nwant %x", dot11.Payload, want)
	}
}

func TestNewDot11NeighborReportResponse(t *testing.T) {
	client, _ := net.ParseMAC("de:ad:be:ef:00:01")
	bssid, _ := net.ParseMAC("00:11:22:33:44:55")

	err, raw := NewDot11NeighborReportResponse(client, bssid, 4,
		[]Dot11NeighborReport{{BSSID: bssid, Channel: 1}}, 3)
	if err != nil {
		t.Fatal(err)
	}

	pkt := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := Dot11Parse(pkt)
	if !ok {
		t.Fatal("could not parse neighbor report response")
	}
	// category 5 (radio measurement), action 1 (response), dialog 4, report
	want := []byte{
		5, 1, 4,
		52, 13,
		0x00, 0x11, 0x22, 0x33, 0x44, 0x55,
		0, 0, 0, 0,
		81, 1, 6,
	}
	if !bytes.Equal(dot11.Payload, want) {
		t.Fatalf("bad neighbor report payload:\n got %x\nwant %x", dot11.Payload, want)
	}
}

func BuildDot11Packet() gopacket.Packet {
	mac, _ := net.ParseMAC("00:00:00:00:00:00")
	seq := uint16(0)
	_, bytes := Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       mac,
			Address2:       mac,
			Address3:       mac,
			Type:           layers.Dot11TypeMgmtDeauthentication,
			SequenceNumber: seq,
		},
		&layers.Dot11MgmtDeauthentication{
			Reason: layers.Dot11ReasonClass2FromNonAuth,
		},
	)

	return gopacket.NewPacket(bytes, layers.LayerTypeRadioTap, gopacket.Default)
}

func TestDot11Parse(t *testing.T) {
	packet := BuildDot11Packet()

	ok, radiotap, dot11 := Dot11Parse(packet)

	var units = []struct {
		got interface{}
		exp interface{}
	}{
		// testing for the known bad cases
		{ok, false},
		{radiotap, nil},
		{dot11, nil},
	}

	for _, u := range units {
		if reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

func TestDot11ParseIDSSID(t *testing.T) {
	conf := BuildDot11ApConfig()
	seq := uint16(0)

	err, bytes := NewDot11Beacon(conf, seq)

	if err != nil {
		t.Error(err)
	}

	packet := gopacket.NewPacket(bytes, layers.LayerTypeRadioTap, gopacket.Default)

	ok, id := Dot11ParseIDSSID(packet)

	var units = []struct {
		got interface{}
		exp interface{}
	}{
		{ok, true},
		{id, "I still love Ruby, don't worry!"},
	}

	for _, u := range units {
		if !reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

// A partial capture may contain a complete SSID or none at all. If the
// capture reader reports a name, it must match the one in the fixture.
func FuzzBeaconCaptureSSID(f *testing.F) {
	f.Add("test network", uint16(0xffff))
	f.Add("", uint16(0xffff))
	f.Add("test network", uint16(0))
	f.Fuzz(func(t *testing.T, ssid string, captured uint16) {
		if len(ssid) > 32 {
			return
		}
		conf := BuildDot11ApConfig()
		conf.SSID = ssid
		err, fixture := NewDot11Beacon(conf, 0)
		if err != nil {
			t.Fatal(err)
		}
		n := min(int(captured), len(fixture))
		packet := gopacket.NewPacket(fixture[:n], layers.LayerTypeRadioTap, gopacket.Default)
		found, name := Dot11ParseIDSSID(packet)
		if n == len(fixture) && !found {
			t.Fatal("complete capture lost its SSID")
		}
		want := ssid
		if want == "" {
			want = "<hidden>"
		}
		if found && name != want {
			t.Fatalf("SSID changed after decoding %d captured bytes", n)
		}
	})
}

func TestDot11ParseEncryption(t *testing.T) {
	ssid := "I still love Ruby, don't worry!"
	bssid, _ := net.ParseMAC("pi:ca:tw:as:he:re")
	channel := 1
	encryption := true

	config := Dot11ApConfig{
		SSID:       ssid,
		BSSID:      bssid,
		Channel:    channel,
		Encryption: encryption,
	}

	seq := uint16(0)

	err, bytes := NewDot11Beacon(config, seq)

	if err != nil {
		t.Error(err)
	}

	packet := gopacket.NewPacket(bytes, layers.LayerTypeRadioTap, gopacket.Default)
	_, _, dot11 := Dot11Parse(packet)

	found, enc, cipher, auth := Dot11ParseEncryption(packet, dot11)

	var units = []struct {
		got interface{}
		exp interface{}
	}{
		{found, true},
		{enc, "WPA2"},
		{cipher, "TKIP"},
		{auth, "PSK"},
	}

	for _, u := range units {
		if !reflect.DeepEqual(u.exp, u.got) {
			t.Fatalf("expected '%v', got '%v'", u.exp, u.got)
		}
	}
}

func TestDot11IsDataFor(t *testing.T) {
	mac, _ := net.ParseMAC("00:00:00:00:00:00")
	seq := uint16(0)
	_, bytes := Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       mac,
			Address2:       mac,
			Address3:       mac,
			Type:           layers.Dot11TypeData,
			SequenceNumber: seq,
		},
	)
	packet := gopacket.NewPacket(bytes, layers.LayerTypeRadioTap, gopacket.Default)
	station, _ := net.ParseMAC("00:00:00:00:00:00")
	_, _, dot11 := Dot11Parse(packet)
	if !Dot11IsDataFor(dot11, station) {
		t.Error("unable to determine dot11 packet is for a given station")
	}
}

// TODO: add Dot11ParseDSSet test. Not sure how to build proper
// example packet to complete this test, for now. <3
//func TestDot11ParseDSSet(t *testing.T) {
//}
