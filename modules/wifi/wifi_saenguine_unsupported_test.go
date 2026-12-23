//go:build !linux

package wifi

import "testing"

func TestSaenguineUnsupported(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	for _, handler := range mod.Handlers() {
		if handler.Name != "wifi.saenguine MODE|TARGET" {
			continue
		}
		for _, cmd := range []string{"wifi.saenguine", "wifi.saenguine stop"} {
			matched, args := handler.Parse(cmd)
			if !matched {
				t.Fatalf("handler did not match %q", cmd)
			}
			if err := handler.Exec(args); err != errSaenguineUnsupported {
				t.Fatalf("%q returned %v, want %v", cmd, err, errSaenguineUnsupported)
			}
		}
		return
	}
	t.Fatal("wifi.saenguine handler not found")
}
