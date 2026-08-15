package rogue

import (
	"bytes"
	"net"
	"testing"

	"github.com/bettercap/bettercap/v2/packets"
)

func buildARPRequest(t *testing.T, fromIP string, fromMAC net.HardwareAddr, targetIP string) []byte {
	t.Helper()
	err, frame := packets.NewARPRequest(net.ParseIP(fromIP), fromMAC, net.ParseIP(targetIP))
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

func TestARPAnswerForeignGateway(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)
	ap.dhcp = NewDHCPServer(testDHCPConfig())

	req := buildARPRequest(t, "192.168.50.234", testCliMAC, "192.168.50.1")
	reply := ap.arpAnswer(req)
	if reply == nil {
		t.Fatal("no answer to a foreign-subnet ARP request")
	}

	// ethernet: to the requester, from our BSSID, ARP type
	if !bytes.Equal(reply[0:6], testCliMAC) {
		t.Fatalf("reply not addressed to the requester: %x", reply[0:6])
	}
	if !bytes.Equal(reply[6:12], testAPMAC) {
		t.Fatalf("reply not from our BSSID: %x", reply[6:12])
	}
	if !bytes.Equal(reply[12:14], []byte{0x08, 0x06}) {
		t.Fatalf("not an ARP frame: %x", reply[12:14])
	}
	arp := reply[14:]
	if arp[6] != 0 || arp[7] != 2 {
		t.Fatalf("not an ARP reply: op %x", arp[6:8])
	}
	// sender: the requested address at our BSSID
	if got := net.IP(arp[8:14]); !bytes.Equal(got, testAPMAC) {
		t.Fatalf("unexpected sender MAC %s", got)
	}
	if got := net.IP(arp[14:18]); got.String() != "192.168.50.1" {
		t.Fatalf("unexpected sender IP %s", got)
	}
	// target: the requester
	if got := net.IP(arp[18:24]); !bytes.Equal(got, testCliMAC) {
		t.Fatalf("unexpected target MAC %s", got)
	}
	if got := net.IP(arp[24:28]); got.String() != "192.168.50.234" {
		t.Fatalf("unexpected target IP %s", got)
	}
}

func TestARPAnswerSkipsOwnSubnet(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)
	ap.dhcp = NewDHCPServer(testDHCPConfig())

	// our gateway and pool addresses are the host stack's business (TAP):
	// answering ACD probes for them would make clients DHCP-DECLINE
	for _, target := range []string{"10.0.0.1", "10.0.0.100"} {
		if reply := ap.arpAnswer(buildARPRequest(t, "10.0.0.100", testCliMAC, target)); reply != nil {
			t.Fatalf("answered an in-subnet ARP for %s", target)
		}
	}

	// without a DHCP server there is no subnet to protect
	ap.dhcp = nil
	if reply := ap.arpAnswer(buildARPRequest(t, "10.0.0.100", testCliMAC, "10.0.0.1")); reply == nil {
		t.Fatal("no answer without a DHCP server")
	}
}

func TestARPAnswerIgnoresNonRequests(t *testing.T) {
	ap := New(testConfig(EncryptionOpen), nil)
	ap.dhcp = NewDHCPServer(testDHCPConfig())

	if reply := ap.arpAnswer([]byte("short")); reply != nil {
		t.Fatal("answered a truncated frame")
	}

	// an ARP reply must not be answered
	err, replyFrame := packets.NewARPReply(net.ParseIP("192.168.50.1"), testAPMAC, net.ParseIP("192.168.50.234"), testCliMAC)
	if err != nil {
		t.Fatal(err)
	}
	if reply := ap.arpAnswer(replyFrame); reply != nil {
		t.Fatal("answered an ARP reply")
	}
}
