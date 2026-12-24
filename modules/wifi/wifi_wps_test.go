package wifi

import (
	"strings"
	"testing"
)

func TestWiFiWPSCommandValidation(t *testing.T) {
	sess := createMockSession()
	mod := NewWiFiModule(sess)

	if err := mod.handleWPSCommand(""); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("empty command: %v", err)
	}
	if err := mod.handleWPSCommand("unknown-target"); err == nil || !strings.Contains(err.Error(), "known access point") {
		t.Fatalf("unknown target: %v", err)
	}
	if err := mod.handleWPSCommand("unknown-target 1234"); err == nil || !strings.Contains(err.Error(), "expected 8 digits") {
		t.Fatalf("bad pin: %v", err)
	}
	if err := mod.handleWPSCommand("unknown-target 1234567a"); err == nil || !strings.Contains(err.Error(), "expected 8 digits") {
		t.Fatalf("bad pin letters: %v", err)
	}
	if err := mod.handleWPSCommand("a b c"); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("too many args: %v", err)
	}
	if err := mod.handleWPSCommand("unknown-target brute"); err == nil || !strings.Contains(err.Error(), "known access point") {
		t.Fatalf("unknown target brute: %v", err)
	}
	if err := mod.handleWPSCommand("unknown-target bruteforce"); err == nil || !strings.Contains(err.Error(), "known access point") {
		t.Fatalf("unknown target bruteforce: %v", err)
	}
	if err := mod.handleWPSCommand("stop"); err != nil {
		t.Fatalf("stop with nothing running: %v", err)
	}
}
