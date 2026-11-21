package run

import (
	"encoding/binary"
	"os"
	"testing"
)

// The embedded blob must stay the unmodified Ralink firmware: the driver
// branches on the chip revision and writes halves of it, so a wrong or
// truncated file fails at runtime in a confusing way.
func TestEmbeddedFirmware(t *testing.T) {
	if len(embeddedFirmware) != 8192 {
		t.Fatalf("embedded firmware is %d bytes, want 8192", len(embeddedFirmware))
	}

	// First 8 bytes are the signature the reference driver checks:
	// be64toh(0xffffff0210280210), i.e. ff ff ff 02 10 28 02 10.
	want := []byte{0xff, 0xff, 0xff, 0x02, 0x10, 0x28, 0x02, 0x10}
	if binary.BigEndian.Uint64(embeddedFirmware[:8]) != binary.BigEndian.Uint64(want) {
		t.Errorf("embedded firmware signature = % x, want % x", embeddedFirmware[:8], want)
	}

	// The license has to ship with the binary: Ralink's redistribution
	// terms require the notice and disclaimer alongside it.
	if _, err := os.Stat("firmware/LICENSE"); err != nil {
		t.Errorf("firmware/LICENSE is missing: %v", err)
	}
}

func TestFindFirmwareFallsBackToEmbedded(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	// Run from a directory without rt2870.bin so only the embedded copy can
	// satisfy the lookup.
	dir := t.TempDir()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)

	data, path, err := findFirmware()
	if err != nil {
		t.Fatalf("findFirmware: %v", err)
	}
	if path != "embedded" {
		t.Errorf("path = %q, want embedded", path)
	}
	if len(data) != 8192 {
		t.Errorf("firmware size = %d, want 8192", len(data))
	}
}
