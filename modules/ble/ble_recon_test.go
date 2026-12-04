//go:build !windows && !freebsd && !openbsd && !netbsd
// +build !windows,!freebsd,!openbsd,!netbsd

package ble

import (
	"sync"
	"testing"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
)

var (
	testSession *session.Session
	sessionOnce sync.Once
)

func createMockSession(t *testing.T) *session.Session {
	sessionOnce.Do(func() {
		var err error
		testSession, err = session.New()
		if err != nil {
			t.Fatalf("Failed to create session: %v", err)
		}
		testSession.BLE = network.NewBLE(testSession.Aliases, nil, nil)
	})
	return testSession
}

func TestNewBLERecon(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	if mod == nil {
		t.Fatal("NewBLERecon returned nil")
	}

	if mod.Name() != "ble.recon" {
		t.Errorf("Expected name 'ble.recon', got '%s'", mod.Name())
	}

	if mod.Author() != "Simone Margaritelli <evilsocket@gmail.com>" {
		t.Errorf("Unexpected author: %s", mod.Author())
	}

	if mod.Description() == "" {
		t.Error("Empty description")
	}

	// Check initial values
	if mod.current == nil {
		t.Fatal("Current device state should not be nil")
	}

	if mod.connTimeout != 15 {
		t.Errorf("Expected connection timeout 15, got %d", mod.connTimeout)
	}

	if mod.devTTL != 30 {
		t.Errorf("Expected device TTL 30, got %d", mod.devTTL)
	}

	// Check channels
	if mod.quit == nil {
		t.Error("Quit channel should not be nil")
	}

	if mod.done == nil {
		t.Error("Done channel should not be nil")
	}

	// Check handlers
	handlers := mod.Handlers()
	expectedHandlers := []string{
		"ble.recon on",
		"ble.recon off",
		"ble.clear",
		"ble.show",
		"ble.enum MAC",
	}

	if len(handlers) != len(expectedHandlers) {
		t.Errorf("Expected %d handlers, got %d", len(expectedHandlers), len(handlers))
	}

	handlerNames := make(map[string]bool)
	for _, h := range handlers {
		handlerNames[h.Name] = true
	}

	for _, expected := range expectedHandlers {
		if !handlerNames[expected] {
			t.Errorf("Handler '%s' not found", expected)
		}
	}
}

func TestIsEnumerating(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	// Initially should not be enumerating
	if mod.current.IsEnumerating() {
		t.Error("Should not be enumerating initially")
	}
}

func TestRunningState(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	// Initially should not be running
	if mod.Running() {
		t.Error("Module should not be running initially")
	}

	// Note: Cannot test actual Start/Stop without BLE hardware
}

func TestBLEPrompt(t *testing.T) {
	expected := "{blb}{fw}BLE {fb}{reset} {bold}» {reset}"
	if blePrompt != expected {
		t.Errorf("Expected prompt '%s', got '%s'", expected, blePrompt)
	}
}

func TestNormalizeAddress(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	if got := mod.normalizeAddress("AA:BB:CC:DD:EE:FF"); got != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("Expected MAC to be lowercased, got %q", got)
	}

	// macOS identifies peripherals by UUID, which must not be mangled as a MAC
	uuid := "1A2B3C4D-5E6F-7089-90AB-CDEF01234567"
	if got := mod.normalizeAddress(uuid); got != uuid {
		t.Errorf("Expected UUID to be preserved, got %q", got)
	}
}

func TestViewSelector(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	// Check that view selector is initialized
	if mod.selector == nil {
		t.Error("View selector should not be nil")
	}
}

func TestColNames(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	// Test without name
	cols := mod.colNames(false)
	expectedCols := []string{"RSSI", "MAC", "Vendor", "Seen"}
	if len(cols) != len(expectedCols) {
		t.Errorf("Expected %d columns, got %d", len(expectedCols), len(cols))
	}

	// Test with name
	colsWithName := mod.colNames(true)
	expectedColsWithName := []string{"RSSI", "MAC", "Name", "Vendor", "Seen"}
	if len(colsWithName) != len(expectedColsWithName) {
		t.Errorf("Expected %d columns with name, got %d", len(expectedColsWithName), len(colsWithName))
	}
}

func TestDoFilter(t *testing.T) {
	s := createMockSession(t)
	mod := NewBLERecon(s)

	// Without expression, should always return true
	result := mod.doFilter(nil)
	if !result {
		t.Error("doFilter should return true when no expression is set")
	}
}

// Benchmark tests - using singleton session to avoid flag redefinition
func BenchmarkNewBLERecon(b *testing.B) {
	// Use a test instance to get singleton session
	s := createMockSession(&testing.T{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewBLERecon(s)
	}
}

func BenchmarkDoFilter(b *testing.B) {
	s := createMockSession(&testing.T{})
	mod := NewBLERecon(s)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mod.doFilter(nil)
	}
}
