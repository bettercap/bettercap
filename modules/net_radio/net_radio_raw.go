package net_radio

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
)

const (
	rawReadDefaultTimeout = 5 * time.Second
	rawReadMaxTimeout     = 10 * time.Minute
	rawFilterMaxLength    = 64
	rawCapturePollTimeout = 100 * time.Millisecond
	ethernetHeaderLength  = 14
	ethernetMinFrameLen   = 14
)

type packetHandle interface {
	ReadPacketData() ([]byte, gopacket.CaptureInfo, error)
	WritePacketData([]byte) error
	LinkType() layers.LinkType
	Close()
}

type captureOpener func(iface string, timeout time.Duration) (packetHandle, error)

func networkCapture(iface string, timeout time.Duration) (packetHandle, error) {
	opts := network.CAPTURE_DEFAULTS
	opts.Monitor = false
	opts.Timeout = timeout
	return network.CaptureWithOptions(iface, opts)
}

func (mod *NetRadio) capture(iface string, timeout time.Duration) (packetHandle, error) {
	if mod.openCapture != nil {
		return mod.openCapture(iface, timeout)
	}
	return networkCapture(iface, timeout)
}

func rawReadTimeout(name, arg string) (time.Duration, error) {
	if arg == "" {
		return rawReadDefaultTimeout, nil
	}
	seconds, err := strconv.ParseFloat(arg, 64)
	if err != nil || seconds <= 0 || seconds > rawReadMaxTimeout.Seconds() {
		return 0, fmt.Errorf("%s: timeout must be greater than 0 and at most %v seconds", name, rawReadMaxTimeout.Seconds())
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

func parseRawFilter(name, encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, nil
	}
	if len(encoded) > rawFilterMaxLength {
		return nil, fmt.Errorf("%s: hexadecimal filter longer than %d characters", name, rawFilterMaxLength)
	}
	filter, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid hexadecimal filter: %w", name, err)
	}
	return filter, nil
}

type rawFrameReport struct {
	Interface string `json:"interface"`
	Timestamp string `json:"timestamp"`
	Hex       string `json:"hex"`
	Length    int    `json:"length"`
	LinkType  string `json:"link_type"`
	Decoded   any    `json:"decoded"`
}

type ipPacketReport struct {
	Interface string `json:"interface"`
	Timestamp string `json:"timestamp"`
	Hex       string `json:"hex"`
	Length    int    `json:"length"`
	LinkType  string `json:"link_type"`
	Version   int    `json:"version"`
	SrcIP     string `json:"src_ip"`
	DstIP     string `json:"dst_ip"`
	Decoded   any    `json:"decoded"`
}

func captureTimestamp(ci gopacket.CaptureInfo) string {
	timestamp := ci.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	return timestamp.UTC().Format(time.RFC3339Nano)
}

func (mod *NetRadio) readFirstMatch(iface string, timeout time.Duration, command, noun string, supported func(layers.LinkType) bool, accept func(layers.LinkType, []byte) ([]byte, bool), filter []byte) ([]byte, gopacket.CaptureInfo, layers.LinkType, error) {
	handle, err := mod.capture(iface, rawCapturePollTimeout)
	if err != nil {
		return nil, gopacket.CaptureInfo{}, 0, fmt.Errorf("%s: opening capture: %w", iface, err)
	}
	defer handle.Close()

	linkType := handle.LinkType()
	if supported != nil && !supported(linkType) {
		return nil, gopacket.CaptureInfo{}, linkType, fmt.Errorf("%s: %s does not support link type %s", command, iface, linkTypeName(linkType))
	}

	deadline := time.Now().Add(timeout)
	for {
		if !time.Now().Before(deadline) {
			return nil, gopacket.CaptureInfo{}, linkType, fmt.Errorf("%s: waiting for %s: timeout after %s", command, noun, timeout)
		}
		data, ci, err := handle.ReadPacketData()
		if err != nil {
			if err == pcap.NextErrorTimeoutExpired {
				continue
			}
			return nil, gopacket.CaptureInfo{}, linkType, fmt.Errorf("%s: reading packet: %w", iface, err)
		}
		payload, ok := accept(linkType, data)
		if !ok {
			continue
		}
		if filter != nil && !bytes.Contains(payload, filter) {
			continue
		}
		return payload, ci, linkType, nil
	}
}

func (mod *NetRadio) readEthernetFrame(timeout time.Duration, filter []byte) (rawFrameReport, error) {
	iface, err := mod.interfaceName()
	if err != nil {
		return rawFrameReport{}, fmt.Errorf("net.radio.read: %w", err)
	}
	data, ci, linkType, err := mod.readFirstMatch(iface, timeout, "net.radio.read", "a frame", nil,
		func(_ layers.LinkType, data []byte) ([]byte, bool) {
			return data, true
		}, filter)
	if err != nil {
		return rawFrameReport{}, err
	}
	return newRawFrameReport(iface, linkType, data, ci), nil
}

func (mod *NetRadio) readIPPacket(timeout time.Duration, filter []byte) (ipPacketReport, error) {
	iface, err := mod.interfaceName()
	if err != nil {
		return ipPacketReport{}, fmt.Errorf("net.radio.ip.read: %w", err)
	}
	data, ci, linkType, err := mod.readFirstMatch(iface, timeout, "net.radio.ip.read", "an IP packet", linkTypeSupportsIP,
		func(linkType layers.LinkType, data []byte) ([]byte, bool) {
			return extractIPPacket(linkType, data)
		}, filter)
	if err != nil {
		return ipPacketReport{}, err
	}
	version, srcIP, dstIP, err := ipPacketInfo(data)
	if err != nil {
		return ipPacketReport{}, fmt.Errorf("net.radio.ip.read: %w", err)
	}
	return ipPacketReport{
		Interface: iface,
		Timestamp: captureTimestamp(ci),
		Hex:       hex.EncodeToString(data),
		Length:    len(data),
		LinkType:  linkTypeName(linkType),
		Version:   version,
		SrcIP:     srcIP.String(),
		DstIP:     dstIP.String(),
		Decoded:   decodeIPPacket(data),
	}, nil
}

func (mod *NetRadio) writeEthernetFrame(encoded string) (map[string]any, error) {
	frame, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("net.radio.write: invalid hexadecimal frame: %w", err)
	}
	if len(frame) < ethernetMinFrameLen {
		return nil, fmt.Errorf("net.radio.write: frame too short to be Ethernet (%d bytes, at least %d required)", len(frame), ethernetMinFrameLen)
	}
	iface, err := mod.interfaceName()
	if err != nil {
		return nil, fmt.Errorf("net.radio.write: %w", err)
	}

	handle, err := mod.capture(iface, rawCapturePollTimeout)
	if err != nil {
		return nil, fmt.Errorf("%s: opening capture: %w", iface, err)
	}
	defer handle.Close()

	linkType := handle.LinkType()
	if linkType != layers.LinkTypeEthernet {
		return nil, fmt.Errorf("%s: link type %s is not Ethernet", iface, linkTypeName(linkType))
	}
	if err := handle.WritePacketData(frame); err != nil {
		return nil, fmt.Errorf("%s: writing raw frame: %w", iface, err)
	}
	return map[string]any{
		"interface": iface,
		"written":   len(frame),
		"link_type": linkTypeName(linkType),
	}, nil
}

func (mod *NetRadio) writeIPPacket(encoded, dstMACArg string) (map[string]any, error) {
	packet, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("net.radio.ip.write: invalid hexadecimal packet: %w", err)
	}
	version, _, dstIP, err := ipPacketInfo(packet)
	if err != nil {
		return nil, fmt.Errorf("net.radio.ip.write: invalid IP packet: %w", err)
	}

	var explicitMAC net.HardwareAddr
	if dstMACArg != "" {
		if explicitMAC, err = net.ParseMAC(dstMACArg); err != nil {
			return nil, fmt.Errorf("net.radio.ip.write: invalid destination MAC %q: %w", dstMACArg, err)
		} else if len(explicitMAC) != 6 {
			return nil, fmt.Errorf("net.radio.ip.write: destination MAC must be 6 bytes, got %d", len(explicitMAC))
		}
	}

	iface, err := mod.interfaceName()
	if err != nil {
		return nil, fmt.Errorf("net.radio.ip.write: %w", err)
	}
	dstMAC, err := mod.resolveDestinationMAC(iface, dstIP, explicitMAC)
	if err != nil {
		return nil, fmt.Errorf("net.radio.ip.write: %w", err)
	}
	srcMAC, err := mod.sourceMAC(iface)
	if err != nil {
		return nil, fmt.Errorf("net.radio.ip.write: %w", err)
	}

	etherType := uint16(0x0800)
	if version == 6 {
		etherType = 0x86dd
	}
	frame := make([]byte, ethernetHeaderLength+len(packet))
	copy(frame[0:6], dstMAC)
	copy(frame[6:12], srcMAC)
	binary.BigEndian.PutUint16(frame[12:14], etherType)
	copy(frame[ethernetHeaderLength:], packet)

	handle, err := mod.capture(iface, rawCapturePollTimeout)
	if err != nil {
		return nil, fmt.Errorf("%s: opening capture: %w", iface, err)
	}
	defer handle.Close()

	linkType := handle.LinkType()
	if linkType != layers.LinkTypeEthernet {
		return nil, fmt.Errorf("%s: link type %s is not Ethernet", iface, linkTypeName(linkType))
	}
	if err := handle.WritePacketData(frame); err != nil {
		return nil, fmt.Errorf("%s: writing raw packet: %w", iface, err)
	}
	return map[string]any{
		"interface": iface,
		"written":   len(frame),
		"payload":   len(packet),
		"src_mac":   srcMAC.String(),
		"dst_mac":   dstMAC.String(),
		"ethertype": fmt.Sprintf("0x%04x", etherType),
		"link_type": linkTypeName(linkType),
	}, nil
}

func (mod *NetRadio) sourceMAC(iface string) (net.HardwareAddr, error) {
	if ifc, err := net.InterfaceByName(iface); err == nil && len(ifc.HardwareAddr) == 6 {
		return ifc.HardwareAddr, nil
	}
	if mod.Session != nil && mod.Session.Interface != nil {
		if len(mod.Session.Interface.HW) == 6 {
			return mod.Session.Interface.HW, nil
		}
		if mod.Session.Interface.HwAddress != "" {
			if hw, err := net.ParseMAC(mod.Session.Interface.HwAddress); err == nil && len(hw) == 6 {
				return hw, nil
			}
		}
	}
	return nil, fmt.Errorf("could not determine source MAC for %s", iface)
}

func multicastMAC(ip net.IP) net.HardwareAddr {
	if v4 := ip.To4(); v4 != nil {
		if v4.Equal(net.IPv4bcast) {
			return net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		}
		if v4.IsMulticast() {
			return net.HardwareAddr{0x01, 0x00, 0x5e, v4[1] & 0x7f, v4[2], v4[3]}
		}
		return nil
	}
	if v6 := ip.To16(); v6 != nil && v6.IsMulticast() {
		return net.HardwareAddr{0x33, 0x33, v6[12], v6[13], v6[14], v6[15]}
	}
	return nil
}

func (mod *NetRadio) resolveDestinationMAC(iface string, dstIP net.IP, explicit net.HardwareAddr) (net.HardwareAddr, error) {
	if len(explicit) != 0 {
		return explicit, nil
	}
	if dstIP == nil {
		return nil, fmt.Errorf("could not resolve destination MAC: missing destination IP")
	}
	if mac := multicastMAC(dstIP); mac != nil {
		return mac, nil
	}
	if mod.Session != nil && mod.Session.Lan != nil {
		if endpoint := mod.Session.Lan.GetByIp(dstIP.String()); endpoint != nil {
			if endpoint.HwAddress != "" {
				if mac, err := net.ParseMAC(endpoint.HwAddress); err == nil && len(mac) == 6 {
					return mac, nil
				}
			}
			if len(endpoint.HW) == 6 {
				return endpoint.HW, nil
			}
		}
	}
	if macString, err := network.ArpLookup(iface, dstIP.String(), true); err == nil {
		if mac, err := net.ParseMAC(macString); err == nil && len(mac) == 6 {
			return mac, nil
		}
	}
	return nil, fmt.Errorf("could not resolve destination MAC for %s (pass DST_MAC explicitly)", dstIP)
}

func newRawFrameReport(iface string, linkType layers.LinkType, data []byte, ci gopacket.CaptureInfo) rawFrameReport {
	var decoded map[string]any
	if linkType == layers.LinkTypeEthernet {
		decoded = decodeEthernetFrame(data)
	} else {
		decoded = map[string]any{
			"type":           "link",
			"payload_length": len(data),
			"error":          "decoding is only implemented for Ethernet frames",
		}
	}
	return rawFrameReport{
		Interface: iface,
		Timestamp: captureTimestamp(ci),
		Hex:       hex.EncodeToString(data),
		Length:    len(data),
		LinkType:  linkTypeName(linkType),
		Decoded:   decoded,
	}
}

func linkTypeName(linkType layers.LinkType) string {
	switch linkType {
	case layers.LinkTypeEthernet:
		return "ethernet"
	case layers.LinkTypeRaw:
		return "raw"
	case layers.LinkTypeIPv4:
		return "ipv4"
	case layers.LinkTypeIPv6:
		return "ipv6"
	case layers.LinkTypeLinuxSLL:
		return "linux_sll"
	case layers.LinkTypeLinuxSLL2:
		return "linux_sll2"
	case layers.LinkTypeNull:
		return "null"
	case layers.LinkTypeLoop:
		return "loop"
	default:
		return fmt.Sprintf("linktype-%d", linkType)
	}
}

func linkTypeSupportsIP(linkType layers.LinkType) bool {
	switch linkType {
	case layers.LinkTypeEthernet, layers.LinkTypeRaw, layers.LinkTypeIPv4, layers.LinkTypeIPv6,
		layers.LinkTypeLinuxSLL, layers.LinkTypeLinuxSLL2, layers.LinkTypeNull, layers.LinkTypeLoop:
		return true
	default:
		return false
	}
}

func extractIPPacket(linkType layers.LinkType, data []byte) ([]byte, bool) {
	var payload []byte
	switch linkType {
	case layers.LinkTypeEthernet:
		if len(data) < ethernetHeaderLength {
			return nil, false
		}
		etherType := binary.BigEndian.Uint16(data[12:14])
		offset := ethernetHeaderLength
		for etherType == 0x8100 || etherType == 0x88a8 || etherType == 0x9100 {
			if len(data) < offset+4 {
				return nil, false
			}
			etherType = binary.BigEndian.Uint16(data[offset+2 : offset+4])
			offset += 4
		}
		if etherType != 0x0800 && etherType != 0x86dd {
			return nil, false
		}
		payload = data[offset:]
	case layers.LinkTypeLinuxSLL:
		if len(data) < 16 {
			return nil, false
		}
		etherType := binary.BigEndian.Uint16(data[14:16])
		if etherType != 0x0800 && etherType != 0x86dd {
			return nil, false
		}
		payload = data[16:]
	case layers.LinkTypeLinuxSLL2:
		if len(data) < 20 {
			return nil, false
		}
		etherType := binary.BigEndian.Uint16(data[0:2])
		if etherType != 0x0800 && etherType != 0x86dd {
			return nil, false
		}
		payload = data[20:]
	case layers.LinkTypeNull, layers.LinkTypeLoop:
		if len(data) < 4 {
			return nil, false
		}
		payload = data[4:]
	case layers.LinkTypeRaw, layers.LinkTypeIPv4, layers.LinkTypeIPv6:
		payload = data
	default:
		return nil, false
	}
	if len(payload) == 0 {
		return nil, false
	}
	switch payload[0] >> 4 {
	case 4:
		if len(payload) < 20 {
			return nil, false
		}
		ihl := int(payload[0]&0x0f) * 4
		if ihl < 20 || ihl > len(payload) {
			return nil, false
		}
		total := int(binary.BigEndian.Uint16(payload[2:4]))
		if total >= ihl && total <= len(payload) {
			payload = payload[:total]
		}
		return payload, true
	case 6:
		if len(payload) < 40 {
			return nil, false
		}
		payloadLen := int(binary.BigEndian.Uint16(payload[4:6]))
		if payloadLen > 0 && 40+payloadLen <= len(payload) {
			payload = payload[:40+payloadLen]
		}
		return payload, true
	default:
		return nil, false
	}
}

func ipPacketInfo(packet []byte) (version int, srcIP, dstIP net.IP, err error) {
	if len(packet) == 0 {
		return 0, nil, nil, fmt.Errorf("empty IP packet")
	}
	switch packet[0] >> 4 {
	case 4:
		if len(packet) < 20 {
			return 0, nil, nil, fmt.Errorf("truncated IPv4 header: %d bytes", len(packet))
		}
		ihl := int(packet[0]&0x0f) * 4
		if ihl < 20 || ihl > len(packet) {
			return 0, nil, nil, fmt.Errorf("invalid IPv4 header length %d", ihl)
		}
		total := int(binary.BigEndian.Uint16(packet[2:4]))
		if total != 0 && (total < ihl || total > len(packet)) {
			return 0, nil, nil, fmt.Errorf("invalid IPv4 total length %d for %d bytes", total, len(packet))
		}
		return 4, net.IP(packet[12:16]), net.IP(packet[16:20]), nil
	case 6:
		if len(packet) < 40 {
			return 0, nil, nil, fmt.Errorf("truncated IPv6 header: %d bytes", len(packet))
		}
		payloadLen := int(binary.BigEndian.Uint16(packet[4:6]))
		if payloadLen != 0 && 40+payloadLen > len(packet) {
			return 0, nil, nil, fmt.Errorf("invalid IPv6 payload length %d for %d bytes", payloadLen, len(packet))
		}
		return 6, net.IP(packet[8:24]), net.IP(packet[24:40]), nil
	default:
		return 0, nil, nil, fmt.Errorf("unsupported IP version %d", packet[0]>>4)
	}
}

func etherTypeName(etherType uint16) string {
	switch etherType {
	case 0x0800:
		return "IPv4"
	case 0x0806:
		return "ARP"
	case 0x8100:
		return "802.1Q"
	case 0x86dd:
		return "IPv6"
	case 0x8847:
		return "MPLS"
	case 0x8863:
		return "PPPoE Discovery"
	case 0x8864:
		return "PPPoE Session"
	case 0x888e:
		return "EAPOL"
	case 0x88a8:
		return "802.1ad"
	case 0x88cc:
		return "LLDP"
	default:
		return "unknown"
	}
}

func decodeEthernetFrame(frame []byte) map[string]any {
	decoded := map[string]any{"type": "ethernet"}
	if len(frame) < ethernetHeaderLength {
		decoded["error"] = "truncated ethernet header"
		return decoded
	}
	decoded["dst"] = net.HardwareAddr(frame[0:6]).String()
	decoded["src"] = net.HardwareAddr(frame[6:12]).String()
	etherType := binary.BigEndian.Uint16(frame[12:14])
	offset := ethernetHeaderLength
	if etherType == 0x8100 || etherType == 0x88a8 || etherType == 0x9100 {
		tags := make([]map[string]any, 0, 2)
		for etherType == 0x8100 || etherType == 0x88a8 || etherType == 0x9100 {
			if len(frame) < offset+4 {
				decoded["error"] = "truncated vlan tag"
				decoded["payload_length"] = 0
				return decoded
			}
			tci := binary.BigEndian.Uint16(frame[offset : offset+2])
			tags = append(tags, map[string]any{
				"tpid":     fmt.Sprintf("0x%04x", etherType),
				"priority": int(tci >> 13),
				"dei":      tci&0x1000 != 0,
				"vlan_id":  int(tci & 0x0fff),
			})
			etherType = binary.BigEndian.Uint16(frame[offset+2 : offset+4])
			offset += 4
		}
		decoded["vlan_tags"] = tags
	}
	decoded["ethertype"] = fmt.Sprintf("0x%04x", etherType)
	decoded["ethertype_name"] = etherTypeName(etherType)
	payload := frame[offset:]
	decoded["payload_length"] = len(payload)
	switch etherType {
	case 0x0800, 0x86dd:
		decoded["network"] = decodeIPPacket(payload)
	case 0x0806:
		decoded["arp"] = decodeARPPacket(payload)
	}
	return decoded
}

func decodeARPPacket(data []byte) map[string]any {
	decoded := map[string]any{"type": "arp"}
	if len(data) < 8 {
		decoded["error"] = "truncated arp header"
		return decoded
	}
	htype := binary.BigEndian.Uint16(data[0:2])
	ptype := binary.BigEndian.Uint16(data[2:4])
	hlen := int(data[4])
	plen := int(data[5])
	op := binary.BigEndian.Uint16(data[6:8])
	decoded["hardware_type"] = htype
	decoded["protocol_type"] = fmt.Sprintf("0x%04x", ptype)
	decoded["hardware_length"] = hlen
	decoded["protocol_length"] = plen
	decoded["operation"] = op
	switch op {
	case 1:
		decoded["operation_name"] = "request"
	case 2:
		decoded["operation_name"] = "reply"
	default:
		decoded["operation_name"] = "unknown"
	}
	if hlen != 6 || plen != 4 || len(data) < 8+2*hlen+2*plen {
		decoded["error"] = "unsupported or truncated arp addresses"
		return decoded
	}
	offset := 8
	decoded["sender_mac"] = net.HardwareAddr(data[offset : offset+hlen]).String()
	offset += hlen
	decoded["sender_ip"] = net.IP(data[offset : offset+plen]).String()
	offset += plen
	decoded["target_mac"] = net.HardwareAddr(data[offset : offset+hlen]).String()
	offset += hlen
	decoded["target_ip"] = net.IP(data[offset : offset+plen]).String()
	return decoded
}

func ipProtocolName(protocol byte) string {
	switch protocol {
	case 1:
		return "icmp"
	case 2:
		return "igmp"
	case 6:
		return "tcp"
	case 17:
		return "udp"
	case 41:
		return "ipv6"
	case 47:
		return "gre"
	case 50:
		return "esp"
	case 51:
		return "ah"
	case 58:
		return "icmpv6"
	case 89:
		return "ospf"
	default:
		return "unknown"
	}
}

func decodeIPPacket(data []byte) map[string]any {
	if len(data) == 0 {
		return map[string]any{"error": "empty IP packet"}
	}
	switch data[0] >> 4 {
	case 4:
		return decodeIPv4Packet(data)
	case 6:
		return decodeIPv6Packet(data)
	default:
		return map[string]any{
			"version": int(data[0] >> 4),
			"error":   "unsupported IP version",
		}
	}
}

func decodeIPv4Packet(data []byte) map[string]any {
	decoded := map[string]any{"type": "ipv4"}
	if len(data) < 20 {
		decoded["error"] = "truncated IPv4 header"
		return decoded
	}
	ihl := int(data[0]&0x0f) * 4
	if ihl < 20 || ihl > len(data) {
		decoded["error"] = fmt.Sprintf("invalid IPv4 header length %d", ihl)
		return decoded
	}
	total := int(binary.BigEndian.Uint16(data[2:4]))
	if total == 0 || total > len(data) {
		total = len(data)
	}
	if total < ihl {
		total = len(data)
	}
	protocol := data[9]
	flagsField := binary.BigEndian.Uint16(data[6:8])
	decoded["version"] = 4
	decoded["ihl"] = ihl
	decoded["dscp"] = int(data[1] >> 2)
	decoded["ecn"] = int(data[1] & 0x03)
	decoded["length"] = total
	decoded["id"] = binary.BigEndian.Uint16(data[4:6])
	decoded["flags"] = map[string]bool{
		"reserved":       flagsField&0x8000 != 0,
		"dont_fragment":  flagsField&0x4000 != 0,
		"more_fragments": flagsField&0x2000 != 0,
	}
	decoded["fragment_offset"] = int(flagsField & 0x1fff)
	decoded["ttl"] = int(data[8])
	decoded["protocol"] = int(protocol)
	decoded["protocol_name"] = ipProtocolName(protocol)
	decoded["checksum"] = fmt.Sprintf("0x%04x", binary.BigEndian.Uint16(data[10:12]))
	decoded["src"] = net.IP(data[12:16]).String()
	decoded["dst"] = net.IP(data[16:20]).String()
	payload := data[ihl:total]
	decoded["payload_length"] = len(payload)
	if transport := decodeTransport(protocol, payload); transport != nil {
		decoded["transport"] = transport
	}
	return decoded
}

func decodeIPv6Packet(data []byte) map[string]any {
	decoded := map[string]any{"type": "ipv6"}
	if len(data) < 40 {
		decoded["error"] = "truncated IPv6 header"
		return decoded
	}
	first := binary.BigEndian.Uint32(data[0:4])
	payloadLen := int(binary.BigEndian.Uint16(data[4:6]))
	nextHeader := data[6]
	end := len(data)
	if payloadLen > 0 && 40+payloadLen <= len(data) {
		end = 40 + payloadLen
	}
	decoded["version"] = 6
	decoded["traffic_class"] = int((first >> 20) & 0xff)
	decoded["flow_label"] = first & 0xfffff
	decoded["length"] = payloadLen
	decoded["hop_limit"] = int(data[7])
	decoded["next_header"] = int(nextHeader)
	decoded["next_header_name"] = ipProtocolName(nextHeader)
	decoded["src"] = net.IP(data[8:24]).String()
	decoded["dst"] = net.IP(data[24:40]).String()
	offset := 40
	transportProtocol := nextHeader
walk:
	for hops := 0; hops < 4 && offset < end; hops++ {
		switch transportProtocol {
		case 0, 43, 60:
			if offset+2 > end {
				break walk
			}
			headerLen := (int(data[offset+1]) + 1) * 8
			if headerLen <= 0 || offset+headerLen > end {
				break walk
			}
			transportProtocol = data[offset]
			offset += headerLen
		case 44:
			if offset+8 > end {
				break walk
			}
			transportProtocol = data[offset]
			offset += 8
		case 51:
			if offset+2 > end {
				break walk
			}
			headerLen := (int(data[offset+1]) + 2) * 4
			if headerLen <= 0 || offset+headerLen > end {
				break walk
			}
			transportProtocol = data[offset]
			offset += headerLen
		default:
			break walk
		}
	}
	if transportProtocol != nextHeader {
		decoded["transport_protocol"] = int(transportProtocol)
		decoded["transport_protocol_name"] = ipProtocolName(transportProtocol)
	}
	payload := data[offset:end]
	decoded["payload_length"] = len(payload)
	if transport := decodeTransport(transportProtocol, payload); transport != nil {
		decoded["transport"] = transport
	}
	return decoded
}

func decodeTransport(protocol byte, payload []byte) map[string]any {
	switch protocol {
	case 6:
		decoded := map[string]any{"type": "tcp"}
		if len(payload) < 20 {
			decoded["error"] = "truncated TCP header"
			return decoded
		}
		dataOffset := int(payload[12]>>4) * 4
		decoded["src_port"] = int(binary.BigEndian.Uint16(payload[0:2]))
		decoded["dst_port"] = int(binary.BigEndian.Uint16(payload[2:4]))
		decoded["seq"] = binary.BigEndian.Uint32(payload[4:8])
		decoded["ack"] = binary.BigEndian.Uint32(payload[8:12])
		decoded["data_offset"] = dataOffset
		flags := payload[13]
		decoded["flags"] = map[string]bool{
			"fin": flags&0x01 != 0,
			"syn": flags&0x02 != 0,
			"rst": flags&0x04 != 0,
			"psh": flags&0x08 != 0,
			"ack": flags&0x10 != 0,
			"urg": flags&0x20 != 0,
			"ece": flags&0x40 != 0,
			"cwr": flags&0x80 != 0,
		}
		decoded["window"] = int(binary.BigEndian.Uint16(payload[14:16]))
		decoded["checksum"] = fmt.Sprintf("0x%04x", binary.BigEndian.Uint16(payload[16:18]))
		decoded["urgent"] = int(binary.BigEndian.Uint16(payload[18:20]))
		if dataOffset >= 20 && dataOffset <= len(payload) {
			decoded["payload_length"] = len(payload) - dataOffset
		}
		return decoded
	case 17:
		decoded := map[string]any{"type": "udp"}
		if len(payload) < 8 {
			decoded["error"] = "truncated UDP header"
			return decoded
		}
		decoded["src_port"] = int(binary.BigEndian.Uint16(payload[0:2]))
		decoded["dst_port"] = int(binary.BigEndian.Uint16(payload[2:4]))
		decoded["length"] = int(binary.BigEndian.Uint16(payload[4:6]))
		decoded["checksum"] = fmt.Sprintf("0x%04x", binary.BigEndian.Uint16(payload[6:8]))
		decoded["payload_length"] = len(payload) - 8
		return decoded
	case 1, 58:
		decoded := map[string]any{"type": "icmp"}
		if protocol == 58 {
			decoded["type"] = "icmpv6"
		}
		if len(payload) < 4 {
			decoded["error"] = "truncated ICMP header"
			return decoded
		}
		decoded["icmp_type"] = int(payload[0])
		decoded["code"] = int(payload[1])
		decoded["checksum"] = fmt.Sprintf("0x%04x", binary.BigEndian.Uint16(payload[2:4]))
		if len(payload) >= 8 {
			decoded["id"] = int(binary.BigEndian.Uint16(payload[4:6]))
			decoded["seq"] = int(binary.BigEndian.Uint16(payload[6:8]))
		}
		decoded["payload_length"] = len(payload) - 4
		return decoded
	default:
		return nil
	}
}
