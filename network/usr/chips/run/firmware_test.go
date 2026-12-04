package run

import (
	"bytes"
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

// Both halves of the blob carry their own checksum, and the driver uploads
// only one of them depending on the chip: damage to either must be caught.
func TestFirmwareChecksum(t *testing.T) {
	if err := checkFirmware(embeddedFirmware); err != nil {
		t.Fatalf("embedded firmware: %v", err)
	}
	for _, offset := range []int{100, firmwareImageSize - 1, firmwareImageSize + 100, len(embeddedFirmware) - 2} {
		damaged := bytes.Clone(embeddedFirmware)
		damaged[offset] ^= 0x01
		if err := checkFirmware(damaged); err == nil {
			t.Errorf("a flipped bit at offset %d was accepted", offset)
		}
	}
	if err := checkFirmware(embeddedFirmware[:firmwareImageSize]); err == nil {
		t.Error("a truncated blob was accepted")
	}
	if err := checkFirmware(make([]byte, 2*firmwareImageSize)); err == nil {
		t.Error("a blank blob was accepted")
	}
}
