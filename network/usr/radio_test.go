package usr

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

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
func (f *fakeDriver) Channels() []int               { return f.channels }
func (f *fakeDriver) SetChannel(int, bool) error    { return nil }
func (f *fakeDriver) InjectFrame(data []byte) error { f.mpdu = data; return nil }
func (f *fakeDriver) Frames() <-chan Frame          { return f.frames }
func (f *fakeDriver) Close() error                  { return nil }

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

func TestNextFrameSharesReconCapture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		driver := &fakeDriver{frames: make(chan Frame, 1)}
		h := newHandle(driver)
		driver.frames <- Frame{MPDU: []byte{0x01}}
		if _, _, err := h.ReadPacketData(); err != nil {
			t.Fatal(err)
		}

		got := make(chan Frame, 1)
		go func() {
			f, err := h.NextFrame(t.Context())
			if err != nil {
				t.Error(err)
			}
			got <- f
		}()
		synctest.Wait()
		f := Frame{MPDU: testBeacon(), Freq: 2437, RSSI: -51}
		driver.frames <- f
		data, ci, err := h.ReadPacketData()
		if err != nil || !bytes.Equal(data[rtHdrLen:], f.MPDU) {
			t.Fatalf("recon capture %x: %v", data, err)
		}
		sample := <-got
		if !bytes.Equal(sample.MPDU, f.MPDU) || sample.Freq != f.Freq || sample.RSSI != f.RSSI || !sample.Timestamp.Equal(ci.Timestamp) {
			t.Fatalf("unexpected sample %+v", sample)
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if _, err := h.NextFrame(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("quiet radio: %v", err)
		}
		close(driver.frames)
		if _, _, err := h.ReadPacketData(); !errors.Is(err, io.EOF) {
			t.Fatalf("disconnect: %v", err)
		}
		if _, err := h.NextFrame(t.Context()); !errors.Is(err, io.EOF) {
			t.Fatalf("observer after disconnect: %v", err)
		}
	})
}

func TestDiagnosticProbeUsesFactoryAddress(t *testing.T) {
	driver := &fakeDriver{}
	r := &radio{drv: driver, opened: true, channel: 6}
	if err := r.SendDiagnosticProbe(); err != nil {
		t.Fatal(err)
	}
	mpdu := driver.mpdu
	broadcast := bytes.Repeat([]byte{0xff}, 6)
	if len(mpdu) < 24 || mpdu[0] != 0x40 || !bytes.Equal(mpdu[4:10], broadcast) ||
		!bytes.Equal(mpdu[10:16], driver.MAC()) || !bytes.Equal(mpdu[16:22], broadcast) ||
		!bytes.Contains(mpdu[24:], []byte("bettercap-tx-test")) {
		t.Fatalf("unexpected diagnostic probe %x", mpdu)
	}
}
