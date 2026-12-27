//go:build freebsd || openbsd || netbsd

package firewall

import (
	"errors"
	"testing"
)

func TestBSDUnsupportedFirewall(t *testing.T) {
	f := Make(nil)
	if f.IsForwardingEnabled() {
		t.Fatal("unsupported firewall reported forwarding enabled")
	}
	for _, enable := range []bool{false, true} {
		if err := f.EnableForwarding(enable); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("EnableForwarding(%v) returned %v", enable, err)
		}
		if err := f.EnableRedirection(&Redirection{}, enable); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("EnableRedirection(%v) returned %v", enable, err)
		}
	}
	f.Restore()
}
