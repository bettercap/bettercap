package rogue

import (
	"encoding/binary"
	"net"
)

// dhcpFromEthernet extracts the DHCP payload from an ethernet frame carrying
// IPv4/UDP to port 67, or returns nil.
func dhcpFromEthernet(eth []byte) []byte {
	if len(eth) < 14+20+8 {
		return nil
	}
	if binary.BigEndian.Uint16(eth[12:14]) != 0x0800 { // IPv4
		return nil
	}
	ip := eth[14:]
	ihl := int(ip[0]&0x0f) * 4
	if len(ip) < ihl+8 || ihl < 20 {
		return nil
	}
	if ip[9] != 17 { // UDP
		return nil
	}
	udp := ip[ihl:]
	if binary.BigEndian.Uint16(udp[2:4]) != 67 { // dport
		return nil
	}
	udpLen := int(binary.BigEndian.Uint16(udp[4:6]))
	if udpLen < 8 || len(udp) < udpLen {
		return nil
	}
	return udp[8:udpLen]
}

func ipChecksum(hdr []byte) uint16 {
	sum := uint32(0)
	for i := 0; i+1 < len(hdr); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(hdr[i : i+2]))
	}
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

// buildDHCPReplyEthernet wraps a DHCP payload into a full ethernet + IPv4 +
// UDP frame addressed to the client. The IPv4 destination follows RFC 2131:
// the client's ciaddr/yiaddr for unicast replies, or 255.255.255.255 when
// broadcast.
func buildDHCPReplyEthernet(srcMAC, dstMAC net.HardwareAddr, srcIP, dstIP net.IP, dhcp []byte) []byte {
	udpLen := 8 + len(dhcp)
	ipLen := 20 + udpLen

	out := make([]byte, 0, 14+ipLen)

	// ethernet
	out = append(out, dstMAC...)
	out = append(out, srcMAC...)
	out = append(out, 0x08, 0x00)

	// ipv4
	ip := make([]byte, 20)
	ip[0] = 0x45
	binary.BigEndian.PutUint16(ip[2:], uint16(ipLen))
	ip[8] = 64 // ttl
	ip[9] = 17 // udp
	copy(ip[12:16], srcIP.To4())
	copy(ip[16:20], dstIP.To4())
	binary.BigEndian.PutUint16(ip[10:], ipChecksum(ip))
	out = append(out, ip...)

	// udp (checksum 0 = not required for IPv4)
	udp := make([]byte, 8)
	binary.BigEndian.PutUint16(udp[0:], 67)
	binary.BigEndian.PutUint16(udp[2:], 68)
	binary.BigEndian.PutUint16(udp[4:], uint16(udpLen))
	out = append(out, udp...)

	out = append(out, dhcp...)
	return out
}
