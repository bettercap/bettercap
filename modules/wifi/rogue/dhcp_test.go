package rogue

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
)

func testDHCPConfig() DHCPConfig {
	return DHCPConfig{
		Gateway:      net.ParseIP("10.0.0.1"),
		Subnet:       net.CIDRMask(24, 32),
		PoolStart:    net.ParseIP("10.0.0.100"),
		PoolEnd:      net.ParseIP("10.0.0.200"),
		RouteOverlap: true,
	}
}

func buildDiscover(mac net.HardwareAddr, msgType byte) []byte {
	pkt := make([]byte, 240)
	pkt[0] = 1 // BOOTREQUEST
	pkt[1] = 1 // ethernet
	pkt[2] = 6 // hlen
	copy(pkt[28:34], mac)
	pkt = append(pkt, dhcpMagic...)
	pkt = append(pkt, dhcpOptMessageType, 1, msgType, dhcpOptEnd)
	return pkt
}

func TestDHCPOffer(t *testing.T) {
	srv := NewDHCPServer(testDHCPConfig())
	mac, _ := net.ParseMAC("de:ad:be:ef:00:99")

	reply, leased, err := srv.Handle(buildDiscover(mac, dhcpDiscover), mac)
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil {
		t.Fatal("no reply to DISCOVER")
	}
	if leased != nil {
		t.Fatalf("an OFFER is not a lease yet, got %s", leased)
	}

	msgType, opts := dhcpOptions(reply)
	if msgType != dhcpOffer {
		t.Fatalf("bad reply type %d", msgType)
	}
	if !bytes.Equal(opts[dhcpOptRouter][0], net.ParseIP("10.0.0.1").To4()) {
		t.Fatal("bad router option")
	}
	if _, ok := opts[dhcpOptClassless]; !ok {
		t.Fatal("missing classless route option (route overlap)")
	}
	if _, ok := opts[dhcpOptMSClassless]; !ok {
		t.Fatal("missing MS classless route option")
	}
	if _, ok := opts[dhcpOptCaptive]; ok {
		t.Fatal("unexpected captive portal option without configuration")
	}

	// same MAC must get the same lease on REQUEST
	reply, leased2, err := srv.Handle(buildDiscover(mac, dhcpRequest), mac)
	if err != nil {
		t.Fatal(err)
	}
	if msgType, _ := dhcpOptions(reply); msgType != dhcpAck {
		t.Fatalf("expected ACK, got %d", msgType)
	}
	if leased2.String() != "10.0.0.100" {
		t.Fatalf("bad lease %s", leased2)
	}
}

func TestDHCPCaptivePortalOption(t *testing.T) {
	cfg := testDHCPConfig()
	api := "https://portal.example/api"
	cfg.CaptivePortal = api
	srv := NewDHCPServer(cfg)
	mac, _ := net.ParseMAC("de:ad:be:ef:00:99")

	reply, _, err := srv.Handle(buildDiscover(mac, dhcpDiscover), mac)
	if err != nil {
		t.Fatal(err)
	}
	_, opts := dhcpOptions(reply)
	vals := opts[dhcpOptCaptive]
	if len(vals) != 1 || string(vals[0]) != api {
		t.Fatalf("bad captive portal option: %q", vals)
	}
}

func TestDHCPIgnoresNonRequests(t *testing.T) {
	srv := NewDHCPServer(testDHCPConfig())
	mac, _ := net.ParseMAC("de:ad:be:ef:00:99")

	if reply, _, err := srv.Handle(buildDiscover(mac, 7), mac); err != nil || reply != nil {
		t.Fatal("should ignore unknown message types")
	}
	if reply, _, err := srv.Handle([]byte{1, 2, 3}, mac); err == nil || reply != nil {
		t.Fatal("should error on truncated packets")
	}
}

// buildRequest is buildDiscover plus a requested-ip option (option 50).
func buildRequest(mac net.HardwareAddr, reqIP net.IP) []byte {
	pkt := make([]byte, 240)
	pkt[0] = 1
	pkt[1] = 1
	pkt[2] = 6
	copy(pkt[28:34], mac)
	pkt = append(pkt, dhcpMagic...)
	pkt = append(pkt, dhcpOptMessageType, 1, dhcpRequest)
	pkt = append(pkt, dhcpOptRequestedIP, 4)
	pkt = append(pkt, reqIP.To4()...)
	pkt = append(pkt, dhcpOptEnd)
	return pkt
}

func TestDHCPRenewalCopiesClientAddressAndFlags(t *testing.T) {
	srv := NewDHCPServer(testDHCPConfig())
	mac, _ := net.ParseMAC("de:ad:be:ef:00:99")

	req := buildDiscover(mac, dhcpRequest)
	clientIP := net.ParseIP("10.0.0.100").To4()
	copy(req[12:16], clientIP)
	binary.BigEndian.PutUint16(req[10:12], 0x8000)
	copy(req[24:28], net.ParseIP("10.0.0.1").To4()) // arbitrary giaddr is not used

	reply, leased, err := srv.Handle(req, mac)
	if err != nil {
		t.Fatal(err)
	}
	msgType, _ := dhcpOptions(reply)
	if msgType != dhcpAck {
		t.Fatalf("expected ACK, got %d", msgType)
	}
	if !bytes.Equal(reply[12:16], clientIP) {
		t.Fatalf("ciaddr not copied: got %v want %v", net.IP(reply[12:16]), clientIP)
	}
	if binary.BigEndian.Uint16(reply[10:12]) != 0x8000 {
		t.Fatalf("flags not copied: got %#x", binary.BigEndian.Uint16(reply[10:12]))
	}
	if leased == nil || !leased.Equal(clientIP) {
		t.Fatalf("bad lease: %v", leased)
	}
}

func TestDHCPReplyEthernetDestination(t *testing.T) {
	srcMAC, _ := net.ParseMAC("00:c0:ca:91:68:87")
	dstMAC, _ := net.ParseMAC("80:45:dd:70:60:9d")
	srcIP := net.ParseIP("10.0.0.1")
	dstIP := net.ParseIP("10.0.0.100")

	eth := buildDHCPReplyEthernet(srcMAC, dstMAC, srcIP, dstIP, make([]byte, 300))
	if !bytes.Equal(eth[0:6], dstMAC) {
		t.Fatalf("ethernet destination = %v, want %v", net.HardwareAddr(eth[0:6]), dstMAC)
	}
	if got := net.IP(eth[14+16 : 14+20]); !got.Equal(dstIP) {
		t.Fatalf("IPv4 destination = %v, want %v", got, dstIP)
	}
	if got := net.IP(eth[14+12 : 14+16]); !got.Equal(srcIP) {
		t.Fatalf("IPv4 source = %v, want %v", got, srcIP)
	}
}

// a REQUEST renewing an address of a foreign subnet must be NAKed so the
// client restarts from DISCOVER (e.g. after wifi.rogue.subnet changed)
func TestDHCPNakForeignSubnet(t *testing.T) {
	srv := NewDHCPServer(testDHCPConfig())
	mac, _ := net.ParseMAC("de:ad:be:ef:00:42")

	reply, leased, err := srv.Handle(buildRequest(mac, net.ParseIP("172.16.9.9")), mac)
	if err != nil {
		t.Fatal(err)
	}
	if leased != nil {
		t.Fatalf("a NAK must not lease, got %s", leased)
	}
	msgType, _ := dhcpOptions(reply)
	if msgType != dhcpNak {
		t.Fatalf("expected a NAK for a foreign renewal, got type %d", msgType)
	}

	// same client, no requested address: normal flow resumes
	reply, leased, err = srv.Handle(buildDiscover(mac, dhcpRequest), mac)
	if err != nil {
		t.Fatal(err)
	}
	if msgType, _ := dhcpOptions(reply); msgType != dhcpAck {
		t.Fatalf("expected an ACK after the NAK, got type %d", msgType)
	}
	if leased == nil || !leased.Equal(net.ParseIP("10.0.0.100")) {
		t.Fatalf("bad lease after NAK recovery: %v", leased)
	}
}
