package rogue

import (
	"bytes"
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
