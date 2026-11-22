package usr

import (
	"context"
	"net"
	"testing"

	"github.com/gopacket/gopacket/layers"
)

type fakeDriver struct {
	channels []int
	mpdu     []byte
	frames   chan Frame
	opened   bool
}

func (f *fakeDriver) Prepare(ctx context.Context, usb *USB, progress ProgressFunc) error {
	return nil
}
func (f *fakeDriver) Open(ctx context.Context) error {
	f.opened = true
	if f.frames == nil {
		f.frames = make(chan Frame)
	}
	return nil
}
func (f *fakeDriver) MAC() net.HardwareAddr {
	return net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
}
func (f *fakeDriver) Channels() []int            { return f.channels }
func (f *fakeDriver) SetChannel(int, bool) error { return nil }
func (f *fakeDriver) InjectFrame([]byte) error   { return nil }
func (f *fakeDriver) Frames() <-chan Frame       { return f.frames }
func (f *fakeDriver) Close() error               { return nil }

// The wifi module passes radio.Channels() straight to setFrequencies(), which
// expects MHz. Returning channel numbers here would make recon skip every
// channel, so lock the conversion down with a test.
func TestChannelsAreFrequencies(t *testing.T) {
	r := &radio{}
	r.drv = &fakeDriver{channels: []int{1, 6, 11, 14, 36, 100, 165}}

	freqs, err := r.Channels()
	if err != nil {
		t.Fatalf("Channels: %v", err)
	}

	want := []int{2412, 2437, 2462, 2484, 5180, 5500, 5825}
	if len(freqs) != len(want) {
		t.Fatalf("got %d frequencies, want %d (%v)", len(freqs), len(want), freqs)
	}

	for i := range want {
		if freqs[i] != want[i] {
			t.Errorf("freq[%d] = %d, want %d", i, freqs[i], want[i])
		}
	}
}

func TestRadiotapLinkType(t *testing.T) {
	if radiotapLinkType != layers.LinkTypeIEEE80211Radio {
		t.Errorf("link type = %d, want %d (RadioTap)", radiotapLinkType, layers.LinkTypeIEEE80211Radio)
	}
}

func TestDiagnosticRadioCapabilities(t *testing.T) {
	r := &radio{info: Info{ProbeRequestsOnly: true, ActiveMonitor: ActiveMonitorNone}}
	caps := r.Caps()
	if caps.Inject || caps.SpoofMAC || !caps.Hop {
		t.Fatalf("incorrect diagnostic-only capabilities: %+v", caps)
	}
	if err := r.SendDiagnosticProbe(); err == nil {
		t.Fatal("sent probe without opening radio")
	}
	if !(new(radio)).Caps().Inject {
		t.Fatal("existing drivers lost injection capability")
	}
}
