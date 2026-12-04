package wifi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
	"github.com/gopacket/gopacket/pcapgo"
)

func writeReplayFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "replay.pcap")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := pcapgo.NewWriter(f)
	if err := w.WriteFileHeader(65535, layers.LinkTypeIEEE80211Radio); err != nil {
		t.Fatal(err)
	}
	// Both beacons omit FCS. Only the first capture has the hardware bad-FCS flag.
	for i, flags := range []byte{0x40, 0} {
		hd := []byte{0, 0, 9, 0, 2, 0, 0, 0, flags}
		body := make([]byte, 36)
		body[0] = 0x80
		copy(body[4:10], bytes.Repeat([]byte{0xff}, 6))
		mac := []byte{2, 0, 0, 0, 0, byte(i + 1)}
		copy(body[10:16], mac)
		copy(body[16:22], mac)
		body = append(body, 0, 3, 'l', 'a', 'b', 3, 1, 6)
		packet := append(hd, body...)
		ci := gopacket.CaptureInfo{Timestamp: time.Now(), Length: len(packet), CaptureLength: len(packet)}
		if err := w.WritePacket(ci, packet); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestOfflineReplayAccountingAndBadFCS(t *testing.T) {
	path := writeReplayFixture(t)
	// Replaying a capture needs the libpcap runtime, which Windows only has
	// once Npcap is installed. The build needs just the SDK.
	if handle, err := pcap.OpenOffline(path); err == nil {
		handle.Close()
	} else if runtime.GOOS == "windows" {
		t.Skipf("libpcap runtime unavailable: %v", err)
	}
	for _, skip := range []bool{false, true} {
		t.Run(strconv.FormatBool(skip), func(t *testing.T) {
			s := createMockSession()
			mod := NewWiFiModule(s)
			s.Env.Set("wifi.source.file", path)
			s.Env.Set("wifi.skip-broken", strconv.FormatBool(skip))
			if err := mod.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := mod.Stop(); err != nil {
					t.Error(err)
				}
			}()
			deadline := time.Now().Add(3 * time.Second)
			for {
				if _, found := s.WiFi.Get("02:00:00:00:00:02"); found {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("last replay frame was not processed")
				}
				time.Sleep(time.Millisecond)
			}
			if _, found := s.WiFi.Get("02:00:00:00:00:01"); found == skip {
				t.Fatalf("hardware bad FCS: seen=%t with skip-broken=%t", found, skip)
			}
			if mod.iface != s.Interface || s.Queue.Stats.PktReceived != 2 || s.Queue.Stats.Received == 0 {
				t.Fatalf("offline accounting: %+v", s.Queue.Stats)
			}
			if err := mod.startProbing(nil, ""); !errors.Is(err, errors.ErrUnsupported) {
				t.Fatalf("offline probe: %v", err)
			}
			if err := mod.startAssoc("02:00:00:00:00:02"); !errors.Is(err, errors.ErrUnsupported) {
				t.Fatalf("offline channel-dependent command: %v", err)
			}
		})
	}
}

type eofRadio struct {
	testMonitor
	closed chan struct{}
}

func (r *eofRadio) Close() error { close(r.closed); return nil }

type eofHandle struct {
	eof, closed chan struct{}
}

func (h *eofHandle) ReadPacketData() ([]byte, gopacket.CaptureInfo, error) {
	<-h.eof
	return nil, gopacket.CaptureInfo{}, io.EOF
}
func (*eofHandle) NextFrame(context.Context) (usr.Frame, error) { return usr.Frame{}, io.EOF }
func (*eofHandle) LinkType() layers.LinkType                    { return layers.LinkTypeIEEE80211Radio }
func (*eofHandle) WritePacketData([]byte) error                 { panic("read-only handle") }
func (h *eofHandle) Close()                                     { close(h.closed) }

func TestLiveUSBStreamEndReleasesCurrentSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mod := NewWiFiModule(createMockSession())
		start := func() (*eofHandle, *eofRadio, context.Context) {
			mod.lifecycle.Lock()
			defer mod.lifecycle.Unlock()
			h := &eofHandle{make(chan struct{}), make(chan struct{})}
			r := &eofRadio{closed: make(chan struct{})}
			mod.handle, mod.radio = h, r
			if err := mod.startCaptureLocked(); err != nil {
				t.Fatal(err)
			}
			return h, r, mod.usbMonitor.ctx
		}
		h, r, first := start()
		if err := mod.startProbing(nil, ""); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatal("probe accepted on receive-only radio")
		}
		close(h.eof)
		<-r.closed
		if mod.Running() {
			t.Fatal("USB EOF left recon running")
		}
		select {
		case <-h.closed:
		default:
			t.Fatal("USB EOF left handle open")
		}
		h, r, _ = start()
		mod.stopCaptureSession(first)
		if !mod.Running() {
			t.Fatal("late EOF stopped the reopened session")
		}
		close(h.eof)
		<-r.closed
	})
}

func TestStoppedCommandsLeaveUSBUnclaimed(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	mod.Session.Env.Set("wifi.interface", "usb:0000:1234")
	for _, call := range []func() error{
		func() error { return mod.startProbing(nil, "") },
		func() error { return mod.startCSA(nil, 1) },
		func() error { return mod.startFakeAuth(nil, nil) },
		func() error { return mod.startAssoc("all") },
		func() error { return mod.startDeauth("all") },
	} {
		if err := call(); !errors.Is(err, errNoRecon) || mod.handle != nil || mod.radio != nil {
			t.Fatalf("stopped command: %v", err)
		}
	}
}

func TestFailedOfflineOpenReleasesPreviousCapture(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	r := &eofRadio{closed: make(chan struct{})}
	h := &eofHandle{make(chan struct{}), make(chan struct{})}
	mod.radio, mod.handle = r, h
	mod.Session.Env.Set("wifi.source.file", filepath.Join(t.TempDir(), "missing.pcap"))
	if err := mod.Configure(); err == nil || mod.radio != nil || mod.handle != nil {
		t.Fatalf("failed replay setup left a capture: %v", err)
	}
	select {
	case <-r.closed:
	default:
		t.Fatal("radio still open")
	}
	select {
	case <-h.closed:
	default:
		t.Fatal("handle still open")
	}
}
