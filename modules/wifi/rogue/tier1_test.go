package rogue

import (
	"bytes"
	"net"
	"testing"
)

// RSN IE with MFPC(0x0040)|MFPR(0x0080) set: version, group CCMP, one
// pairwise CCMP, one PSK AKM, capabilities 0x00C0.
var testRSNWithPMF = []byte{
	0x30, 0x14,
	0x01, 0x00,
	0x00, 0x0f, 0xac, 0x04,
	0x01, 0x00, 0x00, 0x0f, 0xac, 0x04,
	0x01, 0x00, 0x00, 0x0f, 0xac, 0x02,
	0xc0, 0x00,
}

func TestRSNIECaps(t *testing.T) {
	caps, ok := rsnIECaps(testRSNWithPMF)
	if !ok {
		t.Fatal("could not parse caps")
	}
	if caps != 0x00c0 {
		t.Fatalf("bad caps %04x", caps)
	}

	// malformed inputs must not panic and never parse
	for _, bad := range [][]byte{
		{},
		{0x30},
		{0x30, 0x05, 1, 2},
		{0x30, 0x08, 1, 0, 0, 0, 0, 0, 0, 0},
		{0x30, 0x06, 1, 0, 0, 0, 0, 0, 4, 0},
		{0x30, 0x0a, 1, 0, 0, 0, 0, 0, 0, 0, 0xff, 0x00},
	} {
		if _, ok := rsnIECaps(bad); ok {
			t.Fatalf("malformed IE %x parsed", bad)
		}
	}

	// cloned IEs are stored verbatim (PMF bits included): clients with
	// PMF-required profiles must still recognize the twin
	ap := New(testConfig(EncryptionWPA2), nil)
	ap.LearnSecurityIE("Home", testRSNWithPMF)
	if got := ap.rsnIEFor("Home"); !bytes.Equal(got, testRSNWithPMF) {
		t.Fatalf("cloned IE modified:\n got %x\nwant %x", got, testRSNWithPMF)
	}
}

func TestESSIDStripRoundtrip(t *testing.T) {
	ap := New(Config{SSID: "Base", ESSIDStrip: true}, nil)
	if got := ap.displaySSID("Base"); got != "Base" {
		t.Fatalf("base SSID must not be stripped, got %q", got)
	}
	if got := ap.displaySSID("Home"); got != "Home\r" {
		t.Fatalf("karma SSID not stripped, got %q", got)
	}
	if got := ap.canonicalSSID("Home\r"); got != "Home" {
		t.Fatalf("stripped assoc SSID not normalized, got %q", got)
	}
	if got := ap.canonicalSSID("Home"); got != "Home" {
		t.Fatalf("plain assoc SSID mangled, got %q", got)
	}

	apOff := New(Config{SSID: "Base"}, nil)
	if got := apOff.displaySSID("Home"); got != "Home" {
		t.Fatalf("stripping disabled but SSID changed to %q", got)
	}
}

func TestPoolCredsSecurity(t *testing.T) {
	ap := New(Config{
		SSID:       "Base",
		Encryption: EncryptionOpen,
		PoolCreds:  map[string]string{"Tesla Guest": "abcd123456"},
	}, nil)

	if enc := ap.securityFor("Tesla Guest"); enc != EncryptionWPA2 {
		t.Fatalf("credentialed pool SSID served as %v", enc)
	}
	if enc := ap.securityFor("random"); enc != EncryptionOpen {
		t.Fatalf("unknown SSID must follow the base posture, got %v", enc)
	}
	if pw := ap.passwordFor("Tesla Guest"); pw != "abcd123456" {
		t.Fatalf("bad pool password %q", pw)
	}
	if pw := ap.passwordFor("Base"); pw != "" {
		t.Fatalf("base password %q", pw)
	}
}

func TestDHCPRoutesOption(t *testing.T) {
	_, route, _ := net.ParseCIDR("1.2.3.0/24")
	srv := NewDHCPServer(DHCPConfig{
		Gateway:   net.ParseIP("10.0.0.1"),
		Subnet:    net.IPv4Mask(255, 255, 255, 0),
		PoolStart: net.ParseIP("10.0.0.100"),
		PoolEnd:   net.ParseIP("10.0.0.199"),
		Routes:    []*net.IPNet{route},
	})

	// minimal DISCOVER: op + 235 zero bytes + magic + option 53
	req := make([]byte, 240)
	req[0] = 1
	copy(req[28:44], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xf5})
	req = append(req, dhcpMagic...)
	req = append(req, dhcpOptMessageType, 1, dhcpDiscover, dhcpOptEnd)

	reply, _, err := srv.Handle(req, net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xf5})
	if err != nil || reply == nil {
		t.Fatalf("Handle() error=%v reply=%v", err, reply)
	}
	_, opts := dhcpOptions(reply)
	// 1.2.3.0/24 via 10.0.0.1: width 24, 3 significant octets, gateway
	want := []byte{24, 1, 2, 3, 10, 0, 0, 1}
	for _, opt := range []byte{dhcpOptClassless, dhcpOptMSClassless} {
		v, ok := opts[opt]
		if !ok || len(v) == 0 || !bytes.Equal(v[0], want) {
			t.Fatalf("option %d = %v, want %x", opt, v, want)
		}
	}
}
