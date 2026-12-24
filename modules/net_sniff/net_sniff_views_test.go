package net_sniff

import (
	"net"
	"testing"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/data"
	"github.com/evilsocket/islazy/tui"
)

func TestVIPFor(t *testing.T) {
	aliases, err := data.NewMemUnsortedKV()
	if err != nil {
		t.Fatal(err)
	}
	aliases.Set("10:20:30:40:50:60", "Plex Server")

	iface := network.NewEndpointNoResolve("192.168.1.100", "aa:bb:cc:dd:ee:ff", "eth0", 24)
	gateway := network.NewEndpointNoResolve("192.168.1.1", "11:22:33:44:55:66", "gateway", 24)
	lan := network.NewLAN(iface, gateway, aliases, func(*network.Endpoint) {}, func(*network.Endpoint) {})

	lan.AddIfNew("192.168.1.102", "10:20:30:40:50:60")
	if host := lan.GetByIp("192.168.1.102"); host == nil {
		t.Fatal("aliased host was not added")
	} else {
		host.Hostname = "plex-host"
	}

	lan.AddIfNew("192.168.1.103", "10:20:30:40:50:61")
	if host := lan.GetByIp("192.168.1.103"); host == nil {
		t.Fatal("hostname host was not added")
	} else {
		host.Hostname = "printer.local"
	}

	sess := &session.Session{
		Interface: iface,
		Gateway:   gateway,
		Lan:       lan,
	}

	tests := []struct {
		name string
		ip   string
		want string
	}{
		{"local", "192.168.1.100", tui.Dim("local")},
		{"gateway", "192.168.1.1", "gateway"},
		{"alias takes precedence over hostname", "192.168.1.102", "192.168.1.102 (Plex Server)"},
		{"hostname fallback", "192.168.1.103", "printer.local"},
		{"unknown address", "192.168.1.200", "192.168.1.200"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := vIPFor(sess, net.ParseIP(test.ip)); got != test.want {
				t.Fatalf("vIPFor(%s) = %q, want %q", test.ip, got, test.want)
			}
		})
	}
}
