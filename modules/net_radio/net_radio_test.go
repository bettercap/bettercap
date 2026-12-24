package net_radio

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
)

type fakePacketHandle struct {
	linkType   layers.LinkType
	frames     [][]byte
	timestamps []time.Time
	index      int
	written    [][]byte
	readErr    error
	writeErr   error
	closed     bool
}

func (h *fakePacketHandle) LinkType() layers.LinkType {
	if h.linkType == 0 {
		return layers.LinkTypeEthernet
	}
	return h.linkType
}

func (h *fakePacketHandle) ReadPacketData() ([]byte, gopacket.CaptureInfo, error) {
	if h.readErr != nil {
		return nil, gopacket.CaptureInfo{}, h.readErr
	}
	if h.index < len(h.frames) {
		data := append([]byte(nil), h.frames[h.index]...)
		timestamp := time.Unix(1700000000, 0).UTC()
		if h.index < len(h.timestamps) {
			timestamp = h.timestamps[h.index]
		}
		h.index++
		return data, gopacket.CaptureInfo{
			Timestamp:     timestamp,
			CaptureLength: len(data),
			Length:        len(data),
		}, nil
	}
	time.Sleep(time.Millisecond)
	return nil, gopacket.CaptureInfo{}, pcap.NextErrorTimeoutExpired
}

func (h *fakePacketHandle) WritePacketData(data []byte) error {
	if h.writeErr != nil {
		return h.writeErr
	}
	h.written = append(h.written, append([]byte(nil), data...))
	return nil
}

func (h *fakePacketHandle) Close() {
	h.closed = true
}

func createMockSession() *session.Session {
	iface := &network.Endpoint{
		IpAddress: "192.168.1.100",
		HwAddress: "aa:bb:cc:dd:ee:ff",
		Hostname:  "test0",
	}
	iface.SetIP("192.168.1.100")
	iface.SetBits(24)
	iface.IP = net.ParseIP("192.168.1.100")
	iface.HW, _ = net.ParseMAC("aa:bb:cc:dd:ee:ff")

	env, _ := session.NewEnvironment("")
	return &session.Session{
		Interface: iface,
		Env:       env,
		Events:    session.NewEventPool(false, false),
		StartedAt: time.Now(),
		Active:    true,
		Modules:   make(session.ModuleList, 0),
	}
}

func newTestModule() (*session.Session, *NetRadio, *bytes.Buffer) {
	s := createMockSession()
	mod := NewNetRadio(s)
	s.Modules = append(s.Modules, mod)
	var stdout bytes.Buffer
	s.Events.OnPrint(func(format string, args ...interface{}) {
		fmt.Fprintf(&stdout, format, args...)
	})
	return s, mod, &stdout
}

func mustMAC(t *testing.T, address string) []byte {
	t.Helper()
	mac, err := net.ParseMAC(address)
	if err != nil {
		t.Fatal(err)
	}
	return mac
}

func testEthernetFrame(t *testing.T, dst, src string, etherType uint16, payload []byte) []byte {
	t.Helper()
	frame := make([]byte, ethernetHeaderLength+len(payload))
	copy(frame[0:6], mustMAC(t, dst))
	copy(frame[6:12], mustMAC(t, src))
	binary.BigEndian.PutUint16(frame[12:14], etherType)
	copy(frame[ethernetHeaderLength:], payload)
	return frame
}

func testUDPIPv4Packet(t *testing.T, src, dst net.IP, payload []byte) []byte {
	t.Helper()
	src4, dst4 := src.To4(), dst.To4()
	if src4 == nil || dst4 == nil {
		t.Fatal("IPv4 addresses required")
	}
	udpLength := 8 + len(payload)
	packet := make([]byte, 20+udpLength)
	packet[0] = 0x45
	binary.BigEndian.PutUint16(packet[2:4], uint16(len(packet)))
	binary.BigEndian.PutUint16(packet[4:6], 0x1234)
	binary.BigEndian.PutUint16(packet[6:8], 0x4000)
	packet[8] = 64
	packet[9] = 17
	copy(packet[12:16], src4)
	copy(packet[16:20], dst4)
	binary.BigEndian.PutUint16(packet[20:22], 5353)
	binary.BigEndian.PutUint16(packet[22:24], 53)
	binary.BigEndian.PutUint16(packet[24:26], uint16(udpLength))
	copy(packet[28:], payload)
	return packet
}

func testUDPIPv6Packet(t *testing.T, src, dst net.IP, payload []byte) []byte {
	t.Helper()
	src16, dst16 := src.To16(), dst.To16()
	if src16 == nil || dst16 == nil {
		t.Fatal("IPv6 addresses required")
	}
	udpLength := 8 + len(payload)
	packet := make([]byte, 40+udpLength)
	packet[0] = 0x60
	binary.BigEndian.PutUint16(packet[4:6], uint16(udpLength))
	packet[6] = 17
	packet[7] = 64
	copy(packet[8:24], src16)
	copy(packet[24:40], dst16)
	binary.BigEndian.PutUint16(packet[40:42], 5353)
	binary.BigEndian.PutUint16(packet[42:44], 53)
	binary.BigEndian.PutUint16(packet[44:46], uint16(udpLength))
	copy(packet[48:], payload)
	return packet
}

func testVLANFrame(t *testing.T, dst, src string, vlan uint16, etherType uint16, payload []byte) []byte {
	t.Helper()
	frame := make([]byte, 18+len(payload))
	copy(frame[0:6], mustMAC(t, dst))
	copy(frame[6:12], mustMAC(t, src))
	binary.BigEndian.PutUint16(frame[12:14], 0x8100)
	binary.BigEndian.PutUint16(frame[14:16], vlan)
	binary.BigEndian.PutUint16(frame[16:18], etherType)
	copy(frame[18:], payload)
	return frame
}

func testARPFrame(t *testing.T) []byte {
	t.Helper()
	arp := make([]byte, 28)
	binary.BigEndian.PutUint16(arp[0:2], 1)
	binary.BigEndian.PutUint16(arp[2:4], 0x0800)
	arp[4] = 6
	arp[5] = 4
	binary.BigEndian.PutUint16(arp[6:8], 1)
	copy(arp[8:14], mustMAC(t, "aa:bb:cc:dd:ee:ff"))
	copy(arp[14:18], net.ParseIP("192.168.1.100").To4())
	copy(arp[18:24], mustMAC(t, "ff:ff:ff:ff:ff:ff"))
	copy(arp[24:28], net.ParseIP("192.168.1.1").To4())
	return testEthernetFrame(t, "ff:ff:ff:ff:ff:ff", "aa:bb:cc:dd:ee:ff", 0x0806, arp)
}

func TestNetRadioModule(t *testing.T) {
	s, mod, _ := newTestModule()
	if mod.Name() != "net.radio" || mod.Description() == "" || mod.Author() == "" {
		t.Fatalf("unexpected module metadata: %q %q %q", mod.Name(), mod.Description(), mod.Author())
	}
	expected := []string{
		"net.radio.show",
		"net.radio.info",
		"net.radio.read [TIMEOUT] [HEX_FILTER]",
		"net.radio.write HEX",
		"net.radio.ip.read [TIMEOUT] [HEX_FILTER]",
		"net.radio.ip.write HEX [DST_MAC]",
	}
	handlers := make(map[string]bool)
	for _, handler := range mod.Handlers() {
		handlers[handler.Name] = true
	}
	for _, name := range expected {
		if !handlers[name] {
			t.Errorf("missing handler %q", name)
		}
	}
	if err := s.Run("net.radio.show"); err != nil {
		t.Fatal(err)
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	if len(interfaces) > 0 {
		s.Env.Set("net.radio.interface", interfaces[0].Name)
		var stdout bytes.Buffer
		s.Events.OnPrint(func(format string, args ...interface{}) {
			fmt.Fprintf(&stdout, format, args...)
		})
		if err := s.Run("net.radio.info"); err != nil {
			t.Fatal(err)
		}
		var info map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
			t.Fatalf("info JSON: %s (%v)", stdout.String(), err)
		}
		if info["interface"] != interfaces[0].Name {
			t.Fatalf("info interface = %v, want %s", info["interface"], interfaces[0].Name)
		}
	}
}

func TestRawEthernetReadAndWrite(t *testing.T) {
	s, mod, stdout := newTestModule()

	for _, test := range []struct {
		command string
		wantErr string
	}{
		{"net.radio.read 0", "timeout"},
		{"net.radio.read 5 abc", "hexadecimal filter"},
		{"net.radio.read 5 " + strings.Repeat("aa", 33), "longer than"},
		{"net.radio.write abc", "odd length"},
		{"net.radio.write 001122", "too short"},
		{"net.radio.ip.write 4500", "invalid IP packet"},
	} {
		if err := s.Run(test.command); err == nil || !strings.Contains(err.Error(), test.wantErr) {
			t.Fatalf("%s: expected error containing %q, got %v", test.command, test.wantErr, err)
		}
	}

	otherPacket := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("192.168.1.1"), []byte("OTHER"))
	otherFrame := testEthernetFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 0x0800, otherPacket)
	targetPacket := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("8.8.8.8"), []byte("TEST"))
	targetFrame := testEthernetFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 0x0800, targetPacket)

	handle := &fakePacketHandle{frames: [][]byte{targetFrame}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		if iface != "test0" {
			t.Fatalf("unexpected interface %q", iface)
		}
		return handle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.read 0.5"); err != nil {
		t.Fatal(err)
	}
	if !handle.closed {
		t.Fatal("capture handle was not closed after read")
	}
	var report struct {
		Interface string         `json:"interface"`
		Timestamp string         `json:"timestamp"`
		Hex       string         `json:"hex"`
		Length    int            `json:"length"`
		LinkType  string         `json:"link_type"`
		Decoded   map[string]any `json:"decoded"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("read JSON: %s (%v)", stdout.String(), err)
	}
	if report.Interface != "test0" || report.Hex != hex.EncodeToString(targetFrame) || report.Length != len(targetFrame) ||
		report.LinkType != "ethernet" || report.Timestamp == "" {
		t.Fatalf("read report: %+v", report)
	}
	if report.Decoded["type"] != "ethernet" || report.Decoded["src"] != "aa:bb:cc:dd:ee:ff" ||
		report.Decoded["dst"] != "02:11:22:33:44:55" || report.Decoded["ethertype"] != "0x0800" ||
		report.Decoded["ethertype_name"] != "IPv4" || report.Decoded["payload_length"] != float64(len(targetPacket)) {
		t.Fatalf("decoded ethernet: %+v", report.Decoded)
	}
	networkLayer, ok := report.Decoded["network"].(map[string]any)
	if !ok {
		t.Fatalf("missing network layer: %+v", report.Decoded)
	}
	if networkLayer["type"] != "ipv4" || networkLayer["version"] != float64(4) || networkLayer["src"] != "192.168.1.100" ||
		networkLayer["dst"] != "8.8.8.8" || networkLayer["protocol"] != float64(17) ||
		networkLayer["protocol_name"] != "udp" || networkLayer["ttl"] != float64(64) {
		t.Fatalf("decoded IPv4: %+v", networkLayer)
	}
	transport, ok := networkLayer["transport"].(map[string]any)
	if !ok || transport["type"] != "udp" || transport["src_port"] != float64(5353) ||
		transport["dst_port"] != float64(53) || transport["payload_length"] != float64(len("TEST")) {
		t.Fatalf("decoded UDP: %+v", networkLayer)
	}

	// A filter should skip non matching frames and stop on a matching one.
	filteredHandle := &fakePacketHandle{frames: [][]byte{otherFrame, targetFrame}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return filteredHandle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.read 0.5 " + hex.EncodeToString([]byte("TEST"))); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Hex != hex.EncodeToString(targetFrame) {
		t.Fatalf("filtered read got %s", report.Hex)
	}

	// A capture without any matching frame times out and still closes cleanly.
	timedOutHandle := &fakePacketHandle{}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return timedOutHandle, nil
	}
	if err := s.Run("net.radio.read 0.02"); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout, got %v", err)
	}
	if !timedOutHandle.closed {
		t.Fatal("capture handle was not closed after timeout")
	}

	// Writing a raw Ethernet frame preserves the bytes exactly.
	writeHandle := &fakePacketHandle{}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return writeHandle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.write " + hex.EncodeToString(targetFrame)); err != nil {
		t.Fatal(err)
	}
	var written map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &written); err != nil {
		t.Fatalf("write JSON: %s (%v)", stdout.String(), err)
	}
	if written["interface"] != "test0" || written["written"] != float64(len(targetFrame)) || written["link_type"] != "ethernet" {
		t.Fatalf("write report: %+v", written)
	}
	if len(writeHandle.written) != 1 || !bytes.Equal(writeHandle.written[0], targetFrame) {
		t.Fatalf("written frame = %x, want %x", writeHandle.written, targetFrame)
	}
	if !writeHandle.closed {
		t.Fatal("capture handle was not closed after write")
	}

	// A non Ethernet capture refuses raw Ethernet writes.
	rawHandle := &fakePacketHandle{linkType: layers.LinkTypeRaw}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return rawHandle, nil
	}
	if err := s.Run("net.radio.write " + hex.EncodeToString(targetFrame)); err == nil || !strings.Contains(err.Error(), "not Ethernet") {
		t.Fatalf("expected non Ethernet error, got %v", err)
	}

	writeErr := errors.New("TX failed")
	errorHandle := &fakePacketHandle{writeErr: writeErr}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return errorHandle, nil
	}
	if err := s.Run("net.radio.write " + hex.EncodeToString(targetFrame)); !errors.Is(err, writeErr) {
		t.Fatalf("expected write error, got %v", err)
	}

	readErr := errors.New("capture failed")
	errorHandle = &fakePacketHandle{readErr: readErr}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return errorHandle, nil
	}
	if err := s.Run("net.radio.read 0.5"); !errors.Is(err, readErr) {
		t.Fatalf("expected read error, got %v", err)
	}
}

func TestRawIPRead(t *testing.T) {
	s, mod, stdout := newTestModule()

	packet := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("8.8.8.8"), []byte("IP_TEST"))
	frame := testEthernetFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 0x0800, packet)
	arpFrame := testARPFrame(t)

	// Non IP frames are skipped until an IP packet is found.
	handle := &fakePacketHandle{frames: [][]byte{arpFrame, frame}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return handle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.ip.read 0.5"); err != nil {
		t.Fatal(err)
	}
	if !handle.closed {
		t.Fatal("capture handle was not closed")
	}
	var report struct {
		Interface string         `json:"interface"`
		Timestamp string         `json:"timestamp"`
		Hex       string         `json:"hex"`
		Length    int            `json:"length"`
		LinkType  string         `json:"link_type"`
		Version   int            `json:"version"`
		SrcIP     string         `json:"src_ip"`
		DstIP     string         `json:"dst_ip"`
		Decoded   map[string]any `json:"decoded"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("IP read JSON: %s (%v)", stdout.String(), err)
	}
	if report.Interface != "test0" || report.Hex != hex.EncodeToString(packet) || report.Length != len(packet) ||
		report.LinkType != "ethernet" || report.Version != 4 || report.SrcIP != "192.168.1.100" ||
		report.DstIP != "8.8.8.8" {
		t.Fatalf("IP read report: %+v", report)
	}
	if report.Decoded["type"] != "ipv4" || report.Decoded["src"] != "192.168.1.100" ||
		report.Decoded["dst"] != "8.8.8.8" || report.Decoded["protocol_name"] != "udp" {
		t.Fatalf("decoded IPv4: %+v", report.Decoded)
	}
	transport, ok := report.Decoded["transport"].(map[string]any)
	if !ok || transport["type"] != "udp" || transport["src_port"] != float64(5353) || transport["dst_port"] != float64(53) {
		t.Fatalf("decoded UDP: %+v", report.Decoded)
	}

	// VLAN-tagged and IPv6 packets are extracted as raw IP packets too.
	ipv6Packet := testUDPIPv6Packet(t, net.ParseIP("2001:db8::1"), net.ParseIP("2001:db8::2"), []byte("V6"))
	vlanFrame := testVLANFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 42, 0x86dd, ipv6Packet)
	handle = &fakePacketHandle{frames: [][]byte{vlanFrame}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return handle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.ip.read 0.5"); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Hex != hex.EncodeToString(ipv6Packet) || report.Version != 6 ||
		report.SrcIP != "2001:db8::1" || report.DstIP != "2001:db8::2" {
		t.Fatalf("IPv6 report: %+v", report)
	}
	if report.Decoded["type"] != "ipv6" || report.Decoded["next_header_name"] != "udp" ||
		report.Decoded["transport"].(map[string]any)["payload_length"] != float64(len("V6")) {
		t.Fatalf("decoded IPv6: %+v", report.Decoded)
	}

	// The IP filter applies to the IP packet bytes.
	otherPacket := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("1.1.1.1"), []byte("OTHER"))
	otherFrame := testEthernetFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 0x0800, otherPacket)
	handle = &fakePacketHandle{frames: [][]byte{otherFrame, frame}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return handle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.ip.read 0.5 " + hex.EncodeToString([]byte("IP_TEST"))); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Hex != hex.EncodeToString(packet) {
		t.Fatalf("filtered IP read got %s", report.Hex)
	}

	// Raw IP link types are read directly.
	rawHandle := &fakePacketHandle{linkType: layers.LinkTypeRaw, frames: [][]byte{packet}}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return rawHandle, nil
	}
	stdout.Reset()
	if err := s.Run("net.radio.ip.read 0.5"); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Hex != hex.EncodeToString(packet) || report.LinkType != "raw" {
		t.Fatalf("raw link IP report: %+v", report)
	}
	if !rawHandle.closed {
		t.Fatal("raw capture handle was not closed")
	}

	// Unsupported link types are rejected before waiting.
	unsupportedHandle := &fakePacketHandle{linkType: layers.LinkType(250)}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return unsupportedHandle, nil
	}
	if err := s.Run("net.radio.ip.read 0.5"); err == nil || !strings.Contains(err.Error(), "does not support link type") {
		t.Fatalf("expected unsupported link type error, got %v", err)
	}
	if !unsupportedHandle.closed {
		t.Fatal("unsupported capture handle was not closed")
	}

	// ARP decoding is covered by the Ethernet decoder.
	decoded := decodeEthernetFrame(arpFrame)
	arp, ok := decoded["arp"].(map[string]any)
	if !ok || arp["operation_name"] != "request" || arp["sender_mac"] != "aa:bb:cc:dd:ee:ff" ||
		arp["sender_ip"] != "192.168.1.100" || arp["target_ip"] != "192.168.1.1" {
		t.Fatalf("decoded ARP: %+v", decoded)
	}
	vlanDecoded := decodeEthernetFrame(vlanFrame)
	tags, ok := vlanDecoded["vlan_tags"].([]map[string]any)
	if !ok || len(tags) != 1 || tags[0]["vlan_id"] != 42 || vlanDecoded["ethertype_name"] != "IPv6" {
		t.Fatalf("decoded VLAN: %+v", vlanDecoded)
	}
}

func TestRawIPWrite(t *testing.T) {
	s, mod, stdout := newTestModule()

	var writtenHandle *fakePacketHandle
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		writtenHandle = &fakePacketHandle{linkType: layers.LinkTypeEthernet}
		return writtenHandle, nil
	}

	packet := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("192.168.1.5"), []byte("TEST"))
	stdout.Reset()
	if err := s.Run("net.radio.ip.write " + hex.EncodeToString(packet) + " 02:11:22:33:44:55"); err != nil {
		t.Fatal(err)
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("IP write JSON: %s (%v)", stdout.String(), err)
	}
	if report["interface"] != "test0" || report["written"] != float64(14+len(packet)) ||
		report["payload"] != float64(len(packet)) || report["src_mac"] != "aa:bb:cc:dd:ee:ff" ||
		report["dst_mac"] != "02:11:22:33:44:55" || report["ethertype"] != "0x0800" ||
		report["link_type"] != "ethernet" {
		t.Fatalf("IP write report: %+v", report)
	}
	expectedFrame := testEthernetFrame(t, "02:11:22:33:44:55", "aa:bb:cc:dd:ee:ff", 0x0800, packet)
	if len(writtenHandle.written) != 1 || !bytes.Equal(writtenHandle.written[0], expectedFrame) {
		t.Fatalf("written frame = %x, want %x", writtenHandle.written, expectedFrame)
	}
	if !writtenHandle.closed {
		t.Fatal("capture handle was not closed")
	}

	// IPv4 multicast destinations get the standard Ethernet multicast mapping.
	multicastPacket := testUDPIPv4Packet(t, net.ParseIP("192.168.1.100"), net.ParseIP("239.1.2.3"), []byte("MCAST"))
	stdout.Reset()
	if err := s.Run("net.radio.ip.write " + hex.EncodeToString(multicastPacket)); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["dst_mac"] != "01:00:5e:01:02:03" {
		t.Fatalf("multicast dst_mac = %v", report["dst_mac"])
	}
	expectedFrame = testEthernetFrame(t, "01:00:5e:01:02:03", "aa:bb:cc:dd:ee:ff", 0x0800, multicastPacket)
	if !bytes.Equal(writtenHandle.written[0], expectedFrame) {
		t.Fatalf("multicast frame = %x, want %x", writtenHandle.written[0], expectedFrame)
	}

	// IPv6 multicast and explicit destination MACs are supported as well.
	ipv6Packet := testUDPIPv6Packet(t, net.ParseIP("2001:db8::1"), net.ParseIP("ff02::1"), []byte("V6"))
	stdout.Reset()
	if err := s.Run("net.radio.ip.write " + hex.EncodeToString(ipv6Packet)); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report["dst_mac"] != "33:33:00:00:00:01" || report["ethertype"] != "0x86dd" {
		t.Fatalf("IPv6 write report: %+v", report)
	}
	expectedFrame = testEthernetFrame(t, "33:33:00:00:00:01", "aa:bb:cc:dd:ee:ff", 0x86dd, ipv6Packet)
	if !bytes.Equal(writtenHandle.written[0], expectedFrame) {
		t.Fatalf("IPv6 frame = %x, want %x", writtenHandle.written[0], expectedFrame)
	}

	// Invalid packets and invalid MAC lengths are rejected before capturing.
	for _, test := range []struct {
		command string
		wantErr string
	}{
		{"net.radio.ip.write 00", "invalid IP packet"},
		{"net.radio.ip.write 60000000000000000000", "invalid IP packet"},
		{"net.radio.ip.write " + hex.EncodeToString(packet) + " 02:11:22:33:44:55:66", "unknown or invalid syntax"},
	} {
		if err := s.Run(test.command); err == nil || !strings.Contains(err.Error(), test.wantErr) {
			t.Fatalf("%s: expected error containing %q, got %v", test.command, test.wantErr, err)
		}
	}

	// Link type and write errors are reported to the caller.
	rawHandle := &fakePacketHandle{linkType: layers.LinkTypeRaw}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return rawHandle, nil
	}
	if err := s.Run("net.radio.ip.write " + hex.EncodeToString(packet) + " 02:11:22:33:44:55"); err == nil || !strings.Contains(err.Error(), "not Ethernet") {
		t.Fatalf("expected non Ethernet error, got %v", err)
	}
	writeErr := errors.New("TX failed")
	errorHandle := &fakePacketHandle{writeErr: writeErr}
	mod.openCapture = func(iface string, timeout time.Duration) (packetHandle, error) {
		return errorHandle, nil
	}
	if err := s.Run("net.radio.ip.write " + hex.EncodeToString(packet) + " 02:11:22:33:44:55"); !errors.Is(err, writeErr) {
		t.Fatalf("expected write error, got %v", err)
	}
}
