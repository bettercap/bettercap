//go:build freebsd || openbsd || netbsd

package packet_proxy

import (
	"errors"
	"testing"

	"github.com/bettercap/bettercap/v2/session"
)

func TestBSDPacketProxyUnsupported(t *testing.T) {
	mod := NewPacketProxy(&session.Session{})
	for _, call := range []func() error{mod.Configure, mod.Start, mod.Stop} {
		if err := call(); !errors.Is(err, session.ErrNotSupported) {
			t.Fatalf("expected unsupported operation, got %v", err)
		}
	}
}
