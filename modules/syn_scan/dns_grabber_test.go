package syn_scan

import (
	"net"
	"testing"

	"github.com/miekg/dns"
)

func TestDNSGrabber(t *testing.T) {
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &dns.Server{PacketConn: conn, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg).SetReply(r)
		m.Answer = []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: r.Question[0].Name, Rrtype: dns.TypeTXT, Class: dns.ClassCHAOS},
			Txt: []string{"9.18.1"},
		}}
		_ = w.WriteMsg(m)
	})}
	go func() { _ = server.ActivateAndServe() }()
	defer func() { _ = server.Shutdown() }()

	port := conn.LocalAddr().(*net.UDPAddr).Port
	// the mapped form reaches the same server without needing IPv6 on the host
	for _, ip := range []string{"127.0.0.1", "::ffff:127.0.0.1"} {
		if got := dnsGrabber(nil, ip, port); got != "9.18.1" {
			t.Errorf("dnsGrabber(%s) = %q, want 9.18.1", ip, got)
		}
	}
}
