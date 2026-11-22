package usr

import (
	"errors"
	"testing"
)

func TestReceiveOnlyRadioCapabilities(t *testing.T) {
	r := &radio{info: Info{ReceiveOnly: true, ActiveMonitor: ActiveMonitorNone}, opened: true}
	caps := r.Caps()
	if caps.Inject || caps.SpoofMAC || !caps.Hop {
		t.Fatalf("receive-only capabilities %+v", caps)
	}
	if err := r.SendDiagnosticProbe(); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("receive-only probe: %v", err)
	}
}
