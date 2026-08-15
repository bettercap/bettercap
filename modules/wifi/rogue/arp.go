package rogue

import (
	"encoding/binary"
	"net"

	"github.com/bettercap/bettercap/v2/packets"
)

// arpAnswer inspects an ethernet frame from a client and, when it is an ARP
// request for an address outside our DHCP subnet, builds a reply claiming the
// address is at our BSSID. Clients that were steered mid-session validate the
// new link by ARPing their previous gateway (iOS ARP-detect): if nobody
// answers they declare the BSSID broken and roam back before DHCP even
// starts. Requests inside the DHCP subnet are left to the host stack via the
// TAP: our own gateway address lives there, and ACD probes for leased
// addresses must stay unanswered or clients DHCP-DECLINE every offer.
func (ap *RogueAP) arpAnswer(eth []byte) []byte {
	if len(eth) < 14+28 || binary.BigEndian.Uint16(eth[12:14]) != 0x0806 {
		return nil
	}
	arp := eth[14:]
	if binary.BigEndian.Uint16(arp[0:2]) != 1 || // ethernet
		binary.BigEndian.Uint16(arp[2:4]) != 0x0800 || // ipv4
		arp[4] != 6 || arp[5] != 4 ||
		binary.BigEndian.Uint16(arp[6:8]) != 1 { // request
		return nil
	}

	target := net.IP(arp[24:28])
	if ap.dhcp != nil && ap.dhcp.inOurSubnet(target) {
		return nil
	}

	err, reply := packets.NewARPReply(target, ap.cfg.BSSID, net.IP(arp[14:18]), net.HardwareAddr(arp[8:14]))
	if err != nil {
		return nil
	}
	return reply
}
