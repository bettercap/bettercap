package wifi

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
	"github.com/gopacket/gopacket/pcapgo"
)

func ppiReplayBeacon() []byte {
	hd := []byte{0, 0, 9, 0, 2, 0, 0, 0, 0}
	body := make([]byte, 36)
	body[0] = 0x80
	copy(body[4:10], bytes.Repeat([]byte{0xff}, 6))
	mac := []byte{2, 0, 0, 0, 0, 1}
	copy(body[10:16], mac)
	copy(body[16:22], mac)
	body = append(body, 0, 3, 'l', 'a', 'b', 3, 1, 6)
	return append(hd, body...)
}

func TestOfflineReplayPPIPcap(t *testing.T) {
	frame := ppiReplayBeacon()
	gps := &packets.PPIGPS{
		Flags:       packets.PPIGPSFlagGPS,
		HasPosition: true,
		Latitude:    43.1234567,
		Longitude:   12.7654321,
		HasAltitude: true,
		Altitude:    42.5,
	}
	wrapped, err := packets.WrapPPI(layers.LinkTypeIEEE80211Radio, frame, gps)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "replay-ppi.pcap")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := pcapgo.NewWriter(f)
	if err := w.WriteFileHeader(65535, packets.LinkTypePPI); err != nil {
		f.Close()
		t.Fatal(err)
	}
	ci := gopacket.CaptureInfo{
		Timestamp:     time.Unix(1700000000, 0).UTC(),
		CaptureLength: len(wrapped),
		Length:        len(wrapped),
	}
	if err := w.WritePacket(ci, wrapped); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if handle, err := pcap.OpenOffline(path); err == nil {
		handle.Close()
	} else if runtime.GOOS == "windows" {
		t.Skipf("libpcap runtime unavailable: %v", err)
	}

	s := createMockSession()
	mod := NewWiFiModule(s)
	s.Env.Set("wifi.source.file", path)
	s.Env.Set("wifi.skip-broken", "false")
	s.Env.Set("wifi.handshakes.ppi", "true")
	s.GPS = session.GPS{
		Updated:    time.Now(),
		Latitude:   43.1234567,
		Longitude:  12.7654321,
		Altitude:   42.5,
		FixQuality: "1",
		HDOP:       1.2,
	}
	if err := mod.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := mod.Stop(); err != nil {
			t.Error(err)
		}
	}()
	if !mod.shakesPPI {
		t.Fatal("wifi.handshakes.ppi was not parsed")
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, found := s.WiFi.Get("02:00:00:00:00:01"); found {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("PPI-wrapped replay frame was not parsed")
		}
		time.Sleep(time.Millisecond)
	}

	reports := mod.locationReports()
	if len(reports) != 1 || !reports[0].Located ||
		reports[0].BSSID != "02:00:00:00:00:01" ||
		reports[0].Latitude != 43.1234567 || reports[0].Longitude != 12.7654321 {
		t.Fatalf("unexpected location report after replay: %+v", reports)
	}
}
