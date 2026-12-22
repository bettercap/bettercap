package wpa

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net"
	"testing"
)

func TestBuildRSNIECaps(t *testing.T) {
	ie := BuildRSNIECaps([]byte{AKMPSK, AKMSAE}, PmfRequired)
	if ie[0] != 0x30 || int(ie[1]) != len(ie)-2 {
		t.Fatalf("bad RSN IE header: %x", ie)
	}
	if len(ie) < 2 || ie[len(ie)-2] != 0xc0 || ie[len(ie)-1] != 0x00 {
		t.Fatalf("missing MFPR capability: %x", ie)
	}
}

func TestARPPayloadRoundTrip(t *testing.T) {
	sta := []byte{0x02, 0, 0, 0, 0, 1}
	sender := []byte{192, 168, 1, 50}
	target := []byte{192, 168, 1, 1}
	plain := append([]byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x06}, ARPPayload(sta, sender, target)...)
	arp, ok := ParseARP(plain)
	if !ok || arp.Op != 1 || !bytes.Equal(arp.SPA, sender) || !bytes.Equal(arp.TPA, target) {
		t.Fatalf("parse ARP failed: %+v ok=%v", arp, ok)
	}
	routerMac := []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	reply := append([]byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x06}, ARPReplyPayload(routerMac, target, sta, sender)...)
	if !ValidARPReply(reply, sender, target) {
		t.Fatal("valid ARP reply rejected")
	}
	if ValidARPReply(reply, target, sender) {
		t.Fatal("swapped ARP reply accepted")
	}
}

func TestICMPRoundTrip(t *testing.T) {
	src := []byte{192, 168, 1, 50}
	dst := []byte{192, 168, 1, 1}
	plain := append([]byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}, BuildICMPPacket(src, dst, 0x1234, 7, []byte(MTKPingPayload), false)...)
	icmp, ok := ParseICMP(plain)
	if !ok || icmp.Type != 8 || icmp.Ident != 0x1234 || icmp.Seq != 7 || string(icmp.Payload) != MTKPingPayload {
		t.Fatalf("parse ICMP failed: %+v ok=%v", icmp, ok)
	}
	replyPlain := append([]byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}, BuildICMPPacket(dst, src, 0x1234, 7, []byte(MTKPingPayload), true)...)
	if !ValidPingReply(replyPlain, src, dst, 0x1234, 7) {
		t.Fatal("valid ping reply rejected")
	}
	if ValidPingReply(replyPlain, src, dst, 0x1234, 8) {
		t.Fatal("wrong sequence accepted")
	}
	if InetChecksum(append([]byte{0x12, 0x34}, []byte{0x56, 0x78}...)) == 0 {
		t.Fatal("unexpected zero checksum")
	}
}

func TestDHCPPacketRoundTrip(t *testing.T) {
	sta := []byte{0x02, 0, 0, 0, 0, 1}
	server := []byte{192, 168, 1, 1}
	lease := []byte{192, 168, 1, 200}
	bootp := BuildDHCPPacket(sta, 0x11223344, 2, lease, server, []byte("host"))
	bootp[0] = 2
	copy(bootp[16:20], lease)
	ip := BuildIPv4UDPPacket(server, []byte{255, 255, 255, 255}, 67, 68, bootp, 0x1122)
	plain := append([]byte{0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x08, 0x00}, ip...)
	dhcp, ok := ParseDHCP(plain)
	if !ok {
		t.Fatal("parse DHCP failed")
	}
	if dhcp.XID != 0x11223344 || dhcp.Type != 2 || !bytes.Equal(dhcp.Yiaddr, lease) || !bytes.Equal(dhcp.Server, server) || !bytes.Equal(dhcp.Chaddr, sta) {
		t.Fatalf("unexpected DHCP: %+v", dhcp)
	}
}

func TestEAPOLM2M4Raw(t *testing.T) {
	bssid := []byte{0, 0x11, 0x22, 0x33, 0x44, 0x55}
	sta := []byte{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}
	zeroPMK := make([]byte, 32)
	zeroAddr := make([]byte, 6)
	snonce := make([]byte, 32)
	for i := range snonce {
		snonce[i] = byte(i)
	}
	anonce := make([]byte, 32)
	for i := range anonce {
		anonce[i] = byte(0xff - i)
	}
	rsn := BuildRSNIECaps([]byte{AKMSAE}, PmfRequired)
	ptk := DerivePTKSHA256(zeroPMK, net.HardwareAddr(zeroAddr), net.HardwareAddr(zeroAddr), anonce, snonce, 16)

	m2, err := BuildEAPOLM2Raw(3, snonce, rsn, ptk.KCK[:])
	if err != nil {
		t.Fatal(err)
	}
	frame2 := BuildDataToAP(bssid, sta, bssid, 0x888e, m2, 1)
	key2, ok := ParseEAPOLKeyFromFrame(frame2)
	if !ok || key2.Info != 0x0108 || key2.Replay != 3 || !bytes.Equal(key2.Nonce[:], snonce) || key2.KeyDataLen != len(rsn) {
		t.Fatalf("parsed M2 mismatch: %+v ok=%v", key2, ok)
	}
	zeroed := append([]byte(nil), key2.Raw...)
	for i := 81; i < 97; i++ {
		zeroed[i] = 0
	}
	var kck [16]byte
	copy(kck[:], ptk.KCK[:])
	mic, err := EAPOLMIC(MICVersionAKMDefined, kck, zeroed)
	if err != nil || !bytes.Equal(mic[:16], key2.MIC[:]) {
		t.Fatalf("M2 MIC did not verify: err=%v", err)
	}

	m4, err := BuildEAPOLM4Raw(4, ptk.KCK[:])
	if err != nil {
		t.Fatal(err)
	}
	frame4 := BuildDataToAP(bssid, sta, bssid, 0x888e, m4, 2)
	key4, ok := ParseEAPOLKeyFromFrame(frame4)
	if !ok || key4.Info != 0x0308 || key4.Replay != 4 || key4.KeyDataLen != 0 {
		t.Fatalf("parsed M4 mismatch: %+v ok=%v", key4, ok)
	}
}

func TestFourAddressFrameBuilders(t *testing.T) {
	bssid := []byte{0, 0x11, 0x22, 0x33, 0x44, 0x55}
	sta := []byte{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}
	victim := []byte{0x02, 0, 0, 0, 0, 9}
	keyless := BuildFourAddressKeyless(bssid, sta, victim, 1)
	if len(keyless) < 30 || keyless[0] != 0x88 || keyless[1] != 0x03 {
		t.Fatalf("bad keyless 4-address header: %x", keyless[:4])
	}
	if !bytes.Equal(keyless[24:30], victim) {
		t.Fatalf("keyless Address 4 mismatch: %x", keyless[24:30])
	}
	tk := make([]byte, 16)
	protected, err := BuildFourAddressProtected(bssid, sta, victim, 1, tk, 1)
	if err != nil {
		t.Fatal(err)
	}
	if protected[0] != 0x88 || protected[1] != 0x43 || !bytes.Equal(protected[24:30], victim) {
		t.Fatalf("bad protected 4-address frame: %x", protected[:32])
	}
	var raw [2]byte
	binary.LittleEndian.PutUint16(raw[:], 0x1234)
	_ = raw
}

func TestMTKFrameConstants(t *testing.T) {
	cases := []struct {
		name string
		got  []byte
		want string
	}{
		{"rates", MTKRates(), "010882848b960c12182432043048606c"},
		{"tail", MTKTail(), "2d1aef0917ffff00000000000000000000000000000000000000000000007f080400080000000040dd070050f202000100"},
		{"wsc_short", MTKWSCShort(), "dd0e0050f204104a000110103a000101"},
		{"wsc_long", MTKWSCLong(), "dd1d0050f204104a000110103a0001001008000231481047001000000000000000000000000000000000"},
	}
	for _, tc := range cases {
		if got, want := hex.EncodeToString(tc.got), tc.want; got != want {
			t.Fatalf("%s mismatch:\ngot  %s\nwant %s", tc.name, got, want)
		}
	}
}
