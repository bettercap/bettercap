package wpa

import (
	"bytes"
	"encoding/binary"
)

const MTKPingPayload = "ADV-02 zero-PMK session"

var dhcpMagic = []byte{0x63, 0x82, 0x53, 0x63}

func ARPPayload(sta, senderIP, targetIP []byte) []byte {
	out := []byte{0x00, 0x01, 0x08, 0x00, 0x06, 0x04, 0x00, 0x01}
	out = append(out, sta...)
	out = append(out, senderIP...)
	out = append(out, make([]byte, 6)...)
	return append(out, targetIP...)
}

func ARPReplyPayload(sta, senderIP, targetMAC, targetIP []byte) []byte {
	out := []byte{0x00, 0x01, 0x08, 0x00, 0x06, 0x04, 0x00, 0x02}
	out = append(out, sta...)
	out = append(out, senderIP...)
	out = append(out, targetMAC...)
	return append(out, targetIP...)
}

type MTKARP struct {
	Op  uint16
	SHA []byte
	SPA []byte
	THA []byte
	TPA []byte
}

func ParseARP(plain []byte) (*MTKARP, bool) {
	if len(plain) < 8+28 || !bytes.Equal(plain[:8], []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x06}) {
		return nil, false
	}
	arp := plain[8:]
	if !bytes.Equal(arp[0:2], []byte{0x00, 0x01}) || !bytes.Equal(arp[2:4], []byte{0x08, 0x00}) || !bytes.Equal(arp[4:6], []byte{0x06, 0x04}) {
		return nil, false
	}
	return &MTKARP{
		Op:  binary.BigEndian.Uint16(arp[6:8]),
		SHA: append([]byte(nil), arp[8:14]...),
		SPA: append([]byte(nil), arp[14:18]...),
		THA: append([]byte(nil), arp[18:24]...),
		TPA: append([]byte(nil), arp[24:28]...),
	}, true
}

func ValidARPReply(plain, senderIP, targetIP []byte) bool {
	if len(plain) < 36 || !bytes.Equal(plain[:8], []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x06}) {
		return false
	}
	arp := plain[8:]
	return bytes.Equal(arp[0:2], []byte{0x00, 0x01}) &&
		bytes.Equal(arp[2:4], []byte{0x08, 0x00}) &&
		bytes.Equal(arp[6:8], []byte{0x00, 0x02}) &&
		bytes.Equal(arp[14:18], targetIP) &&
		bytes.Equal(arp[24:28], senderIP)
}

func InetChecksum(data []byte) uint16 {
	if len(data)&1 != 0 {
		data = append(append([]byte(nil), data...), 0)
	}
	total := uint32(0)
	for i := 0; i+1 < len(data); i += 2 {
		total += uint32(binary.BigEndian.Uint16(data[i : i+2]))
	}
	for total>>16 != 0 {
		total = (total & 0xffff) + (total >> 16)
	}
	return ^uint16(total)
}

func BuildICMPPacket(srcIP, dstIP []byte, ident, icmpSeq uint16, payload []byte, reply bool) []byte {
	icmpType := byte(8)
	if reply {
		icmpType = 0
	}
	icmp := make([]byte, 8+len(payload))
	icmp[0] = icmpType
	binary.BigEndian.PutUint16(icmp[4:6], ident)
	binary.BigEndian.PutUint16(icmp[6:8], icmpSeq)
	copy(icmp[8:], payload)
	binary.BigEndian.PutUint16(icmp[2:4], InetChecksum(icmp))

	ip := make([]byte, 20)
	ip[0] = 0x45
	binary.BigEndian.PutUint16(ip[2:4], uint16(20+len(icmp)))
	binary.BigEndian.PutUint16(ip[4:6], ident)
	ip[8] = 64
	ip[9] = 1
	copy(ip[12:16], srcIP)
	copy(ip[16:20], dstIP)
	binary.BigEndian.PutUint16(ip[10:12], InetChecksum(ip))
	return append(ip, icmp...)
}

type MTKICMP struct {
	SrcIP   []byte
	DstIP   []byte
	Type    byte
	Code    byte
	Ident   uint16
	Seq     uint16
	Payload []byte
}

func ParseICMP(plain []byte) (*MTKICMP, bool) {
	if len(plain) < 8+20+8 || !bytes.Equal(plain[:8], []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}) {
		return nil, false
	}
	ip := plain[8:]
	if ip[0]>>4 != 4 {
		return nil, false
	}
	ihl := int(ip[0]&0x0f) * 4
	if ihl < 20 || len(ip) < ihl+8 || ip[9] != 1 {
		return nil, false
	}
	total := int(binary.BigEndian.Uint16(ip[2:4]))
	if total < ihl+8 || len(ip) < total {
		return nil, false
	}
	icmp := ip[ihl:total]
	if len(icmp) < 8 || InetChecksum(icmp) != 0 {
		return nil, false
	}
	return &MTKICMP{
		SrcIP:   append([]byte(nil), ip[12:16]...),
		DstIP:   append([]byte(nil), ip[16:20]...),
		Type:    icmp[0],
		Code:    icmp[1],
		Ident:   binary.BigEndian.Uint16(icmp[4:6]),
		Seq:     binary.BigEndian.Uint16(icmp[6:8]),
		Payload: append([]byte(nil), icmp[8:]...),
	}, true
}

func ValidPingReply(plain, senderIP, targetIP []byte, ident, icmpSeq uint16) bool {
	if len(plain) < 36 || !bytes.Equal(plain[:8], []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}) {
		return false
	}
	ip := plain[8:]
	ihl := int(ip[0]&0x0f) * 4
	if ip[0]>>4 != 4 || ip[9] != 1 || !bytes.Equal(ip[12:16], targetIP) || !bytes.Equal(ip[16:20], senderIP) {
		return false
	}
	if ihl < 20 || len(ip) < ihl+8 {
		return false
	}
	total := int(binary.BigEndian.Uint16(ip[2:4]))
	if total < ihl+8 || len(ip) < total {
		return false
	}
	icmp := ip[ihl:total]
	return len(icmp) >= 8 && icmp[0] == 0 &&
		binary.BigEndian.Uint16(icmp[4:6]) == ident &&
		binary.BigEndian.Uint16(icmp[6:8]) == icmpSeq &&
		string(icmp[8:]) == MTKPingPayload &&
		InetChecksum(icmp) == 0
}

func BuildIPv4UDPPacket(srcIP, dstIP []byte, sport, dport uint16, payload []byte, ident uint16) []byte {
	udp := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint16(udp[0:2], sport)
	binary.BigEndian.PutUint16(udp[2:4], dport)
	binary.BigEndian.PutUint16(udp[4:6], uint16(8+len(payload)))
	copy(udp[8:], payload)
	pseudo := make([]byte, 0, 12+len(udp))
	pseudo = append(pseudo, srcIP...)
	pseudo = append(pseudo, dstIP...)
	pseudo = append(pseudo, 0, 17, byte(len(udp)>>8), byte(len(udp)))
	pseudo = append(pseudo, udp...)
	checksum := InetChecksum(pseudo)
	if checksum == 0 {
		checksum = 0xffff
	}
	binary.BigEndian.PutUint16(udp[6:8], checksum)

	ip := make([]byte, 20)
	ip[0] = 0x45
	binary.BigEndian.PutUint16(ip[2:4], uint16(20+len(udp)))
	binary.BigEndian.PutUint16(ip[4:6], ident)
	ip[8] = 64
	ip[9] = 17
	copy(ip[12:16], srcIP)
	copy(ip[16:20], dstIP)
	binary.BigEndian.PutUint16(ip[10:12], InetChecksum(ip))
	return append(ip, udp...)
}

func BuildDHCPPacket(sta []byte, xid uint32, msgType byte, requestedIP, serverID []byte, hostname []byte) []byte {
	options := []byte{53, 1, msgType, 61, 7, 1}
	options = append(options, sta...)
	params := []byte{1, 3, 6, 15, 28, 51, 54}
	options = append(options, 55, byte(len(params)))
	options = append(options, params...)
	if len(requestedIP) >= 4 {
		options = append(options, 50, 4)
		options = append(options, requestedIP[:4]...)
	}
	if len(serverID) >= 4 {
		options = append(options, 54, 4)
		options = append(options, serverID[:4]...)
	}
	if len(hostname) > 0 {
		if len(hostname) > 255 {
			hostname = hostname[:255]
		}
		options = append(options, 12, byte(len(hostname)))
		options = append(options, hostname...)
	}
	options = append(options, 255)

	bootp := make([]byte, 0, 240+len(options))
	bootp = append(bootp, 1, 1, 6, 0)
	bootp = binary.BigEndian.AppendUint32(bootp, xid)
	bootp = append(bootp, 0, 0, 0, 0)
	bootp = append(bootp, make([]byte, 16)...)
	chaddr := make([]byte, 16)
	copy(chaddr, sta)
	bootp = append(bootp, chaddr...)
	bootp = append(bootp, make([]byte, 64)...)
	bootp = append(bootp, make([]byte, 128)...)
	bootp = append(bootp, dhcpMagic...)
	bootp = append(bootp, options...)
	for len(bootp) < 300 {
		bootp = append(bootp, 0)
	}
	return bootp
}

type MTKDHCP struct {
	XID      uint32
	Type     byte
	Yiaddr   []byte
	Chaddr   []byte
	SrcIP    []byte
	Server   []byte
	Lease    uint32
	HasLease bool
	Subnet   []byte
	Router   []byte
	DNS      [][]byte
}

func ParseDHCP(plain []byte) (*MTKDHCP, bool) {
	if len(plain) < 8+20+8+240 || !bytes.Equal(plain[:8], []byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}) {
		return nil, false
	}
	ip := plain[8:]
	if ip[0]>>4 != 4 {
		return nil, false
	}
	ihl := int(ip[0]&0x0f) * 4
	if ihl < 20 || len(ip) < ihl+8 || ip[9] != 17 {
		return nil, false
	}
	total := int(binary.BigEndian.Uint16(ip[2:4]))
	if total < ihl+8 || len(ip) < total {
		return nil, false
	}
	udp := ip[ihl:total]
	sport := binary.BigEndian.Uint16(udp[0:2])
	dport := binary.BigEndian.Uint16(udp[2:4])
	ulen := int(binary.BigEndian.Uint16(udp[4:6]))
	if sport != 67 || dport != 68 || ulen < 8 || ihl+ulen > total || len(udp) < ulen {
		return nil, false
	}
	bootp := udp[8:ulen]
	if len(bootp) < 240 || bootp[0] != 2 || bootp[1] != 1 || bootp[2] != 6 || !bytes.Equal(bootp[236:240], dhcpMagic) {
		return nil, false
	}
	opts := make(map[byte][][]byte)
	i := 240
	for i < len(bootp) {
		code := bootp[i]
		i++
		if code == 0 {
			continue
		}
		if code == 255 {
			break
		}
		if i >= len(bootp) {
			break
		}
		length := int(bootp[i])
		i++
		if i+length > len(bootp) {
			break
		}
		opts[code] = append(opts[code], append([]byte(nil), bootp[i:i+length]...))
		i += length
	}
	optionFirst := func(code byte) []byte {
		if v := opts[code]; len(v) > 0 {
			return v[0]
		}
		return nil
	}
	msgType := optionFirst(53)
	if len(msgType) == 0 {
		return nil, false
	}
	optionIP := func(code byte) []byte {
		v := optionFirst(code)
		if len(v) >= 4 {
			return append([]byte(nil), v[:4]...)
		}
		return nil
	}
	out := &MTKDHCP{
		XID:    binary.BigEndian.Uint32(bootp[4:8]),
		Type:   msgType[0],
		Yiaddr: append([]byte(nil), bootp[16:20]...),
		Chaddr: append([]byte(nil), bootp[28:34]...),
		SrcIP:  append([]byte(nil), ip[12:16]...),
		Server: optionIP(54),
		Subnet: optionIP(1),
		Router: optionIP(3),
	}
	if lease := optionFirst(51); len(lease) >= 4 {
		out.Lease = binary.BigEndian.Uint32(lease[:4])
		out.HasLease = true
	}
	for _, raw := range opts[6] {
		for j := 0; j+4 <= len(raw); j += 4 {
			out.DNS = append(out.DNS, append([]byte(nil), raw[j:j+4]...))
		}
	}
	return out, true
}
