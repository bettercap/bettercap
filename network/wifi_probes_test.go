package network

import (
	"fmt"
	"testing"
	"time"

	"github.com/evilsocket/islazy/data"
)

func TestWiFiAddProbe(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	w.AddProbe("AA:BB:CC:DD:EE:FF", "CoffeeShop")
	w.AddProbe("aa:bb:cc:dd:ee:ff", "HomeNet")
	w.AddProbe("aa:bb:cc:dd:ee:ff", "HomeNet") // duplicate
	w.AddProbe("11:22:33:44:55:66", "HomeNet") // same SSID, other client

	got := w.ProbedSSIDsFor("AA:BB:CC:DD:EE:FF")
	if len(got) != 2 || got[0] != "CoffeeShop" || got[1] != "HomeNet" {
		t.Fatalf("unexpected probes for client: %v", got)
	}

	got = w.ProbedSSIDs()
	if len(got) != 2 || got[0] != "CoffeeShop" || got[1] != "HomeNet" {
		t.Fatalf("unexpected aggregated probes: %v", got)
	}
}

func TestWiFiAddProbeRejectsGarbage(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	w.AddProbe("aa:bb:cc:dd:ee:ff", "")
	w.AddProbe("aa:bb:cc:dd:ee:ff", "bad\x00ssid")
	w.AddProbe("not-a-mac", "HomeNet")

	if got := w.ProbedSSIDs(); len(got) != 0 {
		t.Fatalf("expected empty history, got %v", got)
	}
}

func TestWiFiAddProbePerClientCap(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	for i := 0; i < maxProbeHistorySSIDs+10; i++ {
		w.AddProbe("aa:bb:cc:dd:ee:ff", fmt.Sprintf("SSID-%02d", i))
		time.Sleep(time.Millisecond)
	}

	got := w.ProbedSSIDsFor("aa:bb:cc:dd:ee:ff")
	if len(got) != maxProbeHistorySSIDs {
		t.Fatalf("expected %d SSIDs, got %d", maxProbeHistorySSIDs, len(got))
	}
	// the least recently probed went first
	for _, ssid := range got {
		if ssid == "SSID-00" {
			t.Fatalf("oldest SSID was not evicted: %v", got)
		}
	}
	if newest := fmt.Sprintf("SSID-%02d", maxProbeHistorySSIDs+9); got[len(got)-1] != newest {
		t.Fatalf("newest SSID %s missing: %v", newest, got)
	}
}

func TestWiFiAddProbeRefreshProtectsFromEviction(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	w.AddProbe("aa:bb:cc:dd:ee:ff", "old-but-refreshed")
	time.Sleep(2 * time.Millisecond)
	for i := 0; i < maxProbeHistorySSIDs-1; i++ {
		w.AddProbe("aa:bb:cc:dd:ee:ff", fmt.Sprintf("SSID-%02d", i))
		time.Sleep(time.Millisecond)
	}
	// refresh the first SSID: it must survive the next eviction
	w.AddProbe("aa:bb:cc:dd:ee:ff", "old-but-refreshed")
	time.Sleep(2 * time.Millisecond)
	w.AddProbe("aa:bb:cc:dd:ee:ff", "trigger-eviction")

	got := w.ProbedSSIDsFor("aa:bb:cc:dd:ee:ff")
	if len(got) != maxProbeHistorySSIDs {
		t.Fatalf("expected %d SSIDs, got %d", maxProbeHistorySSIDs, len(got))
	}
	for _, ssid := range got {
		if ssid == "old-but-refreshed" {
			return
		}
	}
	t.Fatalf("refreshed SSID was evicted: %v", got)
}

func TestWiFiAddProbeClientCap(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	w.AddProbe("00:00:00:00:00:01", "first")
	time.Sleep(2 * time.Millisecond) // strictly the oldest prober
	for i := 2; i <= maxProbeHistoryClients; i++ {
		w.AddProbe(fmt.Sprintf("00:00:00:00:%02x:%02x", (i>>8)&0xff, i&0xff), fmt.Sprintf("ssid-%d", i))
	}
	w.AddProbe("00:00:00:00:ff:ff", "last")

	if got := w.ProbedSSIDs(); len(got) != maxProbeHistoryClients {
		t.Fatalf("expected %d probed SSIDs, got %d", maxProbeHistoryClients, len(got))
	}
	if got := w.ProbedSSIDsFor("00:00:00:00:00:01"); len(got) != 0 {
		t.Fatalf("oldest client was not evicted: %v", got)
	}
	if got := w.ProbedSSIDsFor("00:00:00:00:ff:ff"); len(got) != 1 || got[0] != "last" {
		t.Fatalf("newest client missing: %v", got)
	}
}

func TestWiFiClearResetsProbes(t *testing.T) {
	w := NewWiFi(nil, &data.UnsortedKV{}, nil, nil)

	w.AddProbe("aa:bb:cc:dd:ee:ff", "HomeNet")
	w.Clear()

	if got := w.ProbedSSIDs(); len(got) != 0 {
		t.Fatalf("expected empty history after clear, got %v", got)
	}
}
