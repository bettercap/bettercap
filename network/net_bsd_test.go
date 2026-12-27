//go:build freebsd || openbsd || netbsd

package network

import (
	"errors"
	"net"
	"runtime"
	"testing"
)

func TestBSDARP(t *testing.T) {
	row := "? (192.0.2.1) at 00:11:22:33:44:55 on em0 expires in 900 seconds [ethernet]"
	if runtime.GOOS == "openbsd" {
		row = "192.0.2.1     00:11:22:33:44:55    em0    19m58s"
	}
	m := ArpTableParser.FindStringSubmatch(row)
	if len(m) != ArpTableTokens {
		t.Fatalf("unrecognized ARP entry %q", row)
	}
	for i, want := range []string{"192.0.2.1", "00:11:22:33:44:55", "em0"} {
		if got := m[ArpTableTokenIndex[i]]; got != want {
			t.Errorf("field %d = %q, want %q", i, got, want)
		}
	}
	for _, invalid := range []string{"Host Ethernet Address Netif Expire Flags", "? (192.0.2.1) at (incomplete) on em0", "192.0.2.1 (incomplete) em0"} {
		if ArpTableParser.MatchString(invalid) {
			t.Errorf("accepted %q", invalid)
		}
	}
}

func TestBSDInterface(t *testing.T) {
	if name := getInterfaceName(net.Interface{Name: "vio0"}); name != "vio0" {
		t.Fatalf("unexpected interface name %q", name)
	}
	if err := ForceMonitorMode("test0"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("ForceMonitorMode returned %v", err)
	}
	if err := SetInterfaceChannel("test0", 1); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("SetInterfaceChannel returned %v", err)
	}
	if freqs, err := GetSupportedFrequencies("test0"); len(freqs) != 0 || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("GetSupportedFrequencies returned %v, %v", freqs, err)
	}
}
