//go:build linux

package wifi

import (
	"encoding/binary"
	"net"
	"testing"
)

func buildDNSQuery(t *testing.T, host string, qType uint16) []byte {
	t.Helper()
	out := []byte{0x12, 0x34, 0x01, 0x00}
	var hdr [8]byte
	binary.BigEndian.PutUint16(hdr[0:2], 1) // qd
	out = append(out, hdr[:]...)
	for _, label := range splitLabels(host) {
		out = append(out, byte(len(label)))
		out = append(out, label...)
	}
	out = append(out, 0)
	var q [4]byte
	binary.BigEndian.PutUint16(q[0:2], qType)
	binary.BigEndian.PutUint16(q[2:4], 1)
	return append(out, q[:]...)
}

func splitLabels(host string) []string {
	var out []string
	cur := ""
	for _, c := range host {
		if c == '.' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(c)
		}
	}
	return append(out, cur)
}

func TestKeeperDNS(t *testing.T) {
	k := &rogueKeeper{gw: net.ParseIP("10.0.0.1").To4()}

	// probe domain gets the gateway
	reply := k.answerDNS(buildDNSQuery(t, "captive.apple.com", 1))
	if reply == nil {
		t.Fatal("no reply for probe domain")
	}
	if flags := binary.BigEndian.Uint16(reply[2:4]); flags != 0x8180 {
		t.Fatalf("bad flags %x", flags)
	}
	if an := binary.BigEndian.Uint16(reply[6:8]); an != 1 {
		t.Fatalf("expected one answer, got %d", an)
	}
	if got := net.IP(reply[len(reply)-4:]); !got.Equal(k.gw) {
		t.Fatalf("bad answer %s", got)
	}

	// the Windows NCSI name gets its fixed address
	reply = k.answerDNS(buildDNSQuery(t, "dns.msftncsi.com", 1))
	if reply == nil || !net.IP(reply[len(reply)-4:]).Equal(keeperNCSIAddr) {
		t.Fatalf("bad NCSI reply %v", reply)
	}

	// unknown names get NXDOMAIN
	reply = k.answerDNS(buildDNSQuery(t, "example.org", 1))
	if reply == nil {
		t.Fatal("no reply for unknown domain")
	}
	if flags := binary.BigEndian.Uint16(reply[2:4]); flags != 0x8183 {
		t.Fatalf("expected NXDOMAIN, got flags %x", flags)
	}

	// AAAA for a probe domain: NOERROR with no answers
	reply = k.answerDNS(buildDNSQuery(t, "captive.apple.com", 28))
	if reply == nil {
		t.Fatal("no reply for AAAA")
	}
	if flags := binary.BigEndian.Uint16(reply[2:4]); flags != 0x8180 {
		t.Fatalf("bad AAAA flags %x", flags)
	}
	if an := binary.BigEndian.Uint16(reply[6:8]); an != 0 {
		t.Fatalf("expected no answers for AAAA, got %d", an)
	}
}
