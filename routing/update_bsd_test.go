//go:build freebsd || openbsd

package routing

import (
	"slices"
	"testing"
)

func TestBSDRoutes(t *testing.T) {
	const input = `Routing tables

Internet:
Destination        Gateway            Flags     Netif Expire
default            192.0.2.1          UGS         em0
192.0.2.0/24       link#1             U           em0
203.0.113.1        192.0.2.2          UGHS        em1     10
incomplete         line

Internet6:
Destination Gateway          Flags  Refs  Use Mtu  Prio Iface
::/0        fe80::1%vio0     UGS    0     2   -    8    vio0
default     ::1              UGR    0     0   -    8    lo0

MPLS:
Destination Gateway Flags Netif
100         link#1  U     em0
`
	want := []Route{
		{Type: IPv4, Destination: "default", Gateway: "192.0.2.1", Flags: "UGS", Device: "em0", Default: true},
		{Type: IPv4, Destination: "192.0.2.0/24", Gateway: "link#1", Flags: "U", Device: "em0"},
		{Type: IPv4, Destination: "203.0.113.1", Gateway: "192.0.2.2", Flags: "UGHS", Device: "em1"},
		{Type: IPv6, Destination: "::/0", Gateway: "fe80::1%vio0", Flags: "UGS", Device: "vio0", Default: true},
		{Type: IPv6, Destination: "default", Gateway: "::1", Flags: "UGR", Device: "lo0"},
	}
	if got := parseBSDRoutes(input); !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// Exercise the installed netstat as well as the fixed-format examples above.
func TestBSDSystemRoutes(t *testing.T) {
	routes, err := Update()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range routes {
		if r.Device == "lo0" {
			return
		}
	}
	t.Fatalf("no loopback route in netstat output: %+v", routes)
}
