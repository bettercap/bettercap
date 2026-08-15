//go:build linux

package wifi

import (
	"testing"
)

// bug 6: a stop (or a rolled-back start) must restore the interface the
// active monitor vif replaced — both the wifi.interface parameter and the
// resolved endpoint — otherwise the next start targets the deleted bcap-mon.
// Cleanup must also be idempotent (CAS).
func TestRogueCleanupRestoresInterface(t *testing.T) {
	sess := createMockSession()
	mod := NewWiFiModule(sess)
	sess.Env.Set("wifi.interface", "wlan1")
	origEP := mod.iface

	// simulate a start that swapped in the active monitor vif
	mod.rogue.running.Store(true)
	mod.rogue.origIfaceName = "wlan1"
	mod.rogue.origIface = origEP
	mod.activeMon = true
	sess.Env.Set("wifi.interface", activeMonName)

	mod.rogueCleanup()

	if mod.rogue.running.Load() {
		t.Fatal("module still marked running after cleanup")
	}
	if mod.activeMon {
		t.Fatal("active monitor flag not cleared")
	}
	if ok, got := sess.Env.Get("wifi.interface"); !ok || got != "wlan1" {
		t.Fatalf("wifi.interface not restored: %q", got)
	}
	if mod.iface != origEP {
		t.Fatal("mod.iface not restored to the original endpoint")
	}

	// a second cleanup (e.g. deferred rollback after a successful stop) must
	// be a complete no-op
	sess.Env.Set("wifi.interface", "something-else")
	mod.rogueCleanup()
	if ok, got := sess.Env.Get("wifi.interface"); !ok || got != "something-else" {
		t.Fatalf("second cleanup was not a no-op: %q", got)
	}
}

// bug 6: cleanup on a never-started module must not run at all.
func TestRogueCleanupNotRunning(t *testing.T) {
	sess := createMockSession()
	mod := NewWiFiModule(sess)
	sess.Env.Set("wifi.interface", "wlan1")

	mod.rogueCleanup() // CAS must refuse: nothing to clean

	if ok, got := sess.Env.Get("wifi.interface"); !ok || got != "wlan1" {
		t.Fatalf("cleanup on stopped module mutated state: %q", got)
	}
}
