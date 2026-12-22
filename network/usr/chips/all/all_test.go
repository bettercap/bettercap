package all_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/all"
)

// Check the production import set and the chipset behind each upstream USB ID.
// Shared IDs must have a profile for each of their possible chips.
func TestUpstreamUSBRegistrations(t *testing.T) {
	data, err := os.ReadFile("testdata/wifit3-usb.txt")
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string][]string)
	for _, d := range usr.Devices() {
		id := fmt.Sprintf("%04x:%04x", d.VID, d.PID)
		names[id] = append(names[id], d.Info.Name)
	}
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(strings.TrimSpace(line), " | ")
		if len(fields) != 3 {
			t.Fatalf("invalid upstream fixture line %q", line)
		}
		for _, id := range strings.Fields(fields[2]) {
			match := false
			for _, name := range names[id] {
				if strings.Contains(name, fields[1]) {
					match = true
					break
				}
			}
			if !match {
				t.Errorf("%s %s requires %s, found %v", fields[0], id, fields[1], names[id])
			}
		}
	}
}
