package wifi

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcapgo"
)

func TestSaveHandshakesPPI(t *testing.T) {
	for _, withGPS := range []bool{true, false} {
		name := "gps=false"
		if withGPS {
			name = "gps=true"
		}
		t.Run(name, func(t *testing.T) {
			s := createMockSession()
			if withGPS {
				s.GPS = session.GPS{
					Updated:    time.Now(),
					Latitude:   43.1234567,
					Longitude:  12.7654321,
					Altitude:   42.5,
					FixQuality: "1",
				}
			}

			mod := NewWiFiModule(s)
			mod.shakesPPI = true
			ap, _ := s.WiFi.AddIfNew("test", "02:00:00:00:00:01", 2412, 0)
			station, _ := ap.AddClientIfNew("02:00:00:00:00:02", 2412, 0)
			frame := []byte{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
			pkt := gopacket.NewPacket(frame, layers.LayerTypeEthernet, gopacket.Default)
			pkt.Metadata().CaptureInfo = gopacket.CaptureInfo{
				Timestamp:     time.Unix(1700000000, 0).UTC(),
				CaptureLength: len(frame),
				Length:        len(frame),
			}
			station.Handshake().AddFrame(0, pkt)
			station.Handshake().AddFrame(1, pkt)

			path := filepath.Join(t.TempDir(), "handshakes.pcap")
			if err := mod.saveHandshakes(path, layers.LinkTypeIEEE80211Radio); err != nil {
				t.Fatal(err)
			}

			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			reader, err := pcapgo.NewNgReader(f, pcapgo.DefaultNgReaderOptions)
			if err != nil {
				t.Fatal(err)
			}
			if reader.LinkType() != packets.LinkTypePPI {
				t.Fatalf("handshake output link type = %v, want PPI", reader.LinkType())
			}
			count := 0
			for {
				data, _, err := reader.ReadPacketData()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				count++
				ppi, err := packets.ParsePPI(data)
				if err != nil {
					t.Fatalf("invalid PPI: %v", err)
				}
				if ppi.DLT != layers.LinkTypeIEEE80211Radio {
					t.Fatalf("inner DLT = %v", ppi.DLT)
				}
				gps, err := ppi.GPS()
				if err != nil {
					t.Fatal(err)
				}
				if withGPS {
					if gps == nil || gps.Flags != packets.PPIGPSFlagGPS ||
						math.Abs(gps.Latitude-43.1234567) > 0.0000001 ||
						math.Abs(gps.Longitude-12.7654321) > 0.0000001 ||
						gps.Altitude != 42.5 {
						t.Fatalf("unexpected GPS field: %+v", gps)
					}
				} else if gps != nil {
					t.Fatalf("unexpected GPS field: %+v", gps)
				}
				if string(ppi.LayerPayload()) != string(frame) {
					t.Fatalf("payload = %x, want %x", ppi.LayerPayload(), frame)
				}
			}
			if count != 2 {
				t.Fatalf("wrote %d packets, want 2", count)
			}
		})
	}
}

func TestSaveHandshakesLegacyFormatUnchanged(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	ap, _ := s.WiFi.AddIfNew("test", "02:00:00:00:00:01", 2412, 0)
	station, _ := ap.AddClientIfNew("02:00:00:00:00:02", 2412, 0)
	frame := []byte{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	pkt := gopacket.NewPacket(frame, layers.LayerTypeEthernet, gopacket.Default)
	pkt.Metadata().CaptureInfo = gopacket.CaptureInfo{
		Timestamp:     time.Unix(1700000000, 0).UTC(),
		CaptureLength: len(frame),
		Length:        len(frame),
	}
	station.Handshake().AddFrame(0, pkt)
	station.Handshake().AddFrame(1, pkt)

	path := filepath.Join(t.TempDir(), "handshakes.pcap")
	if err := mod.saveHandshakes(path, layers.LinkTypeEthernet); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader, err := pcapgo.NewNgReader(f, pcapgo.DefaultNgReaderOptions)
	if err != nil {
		t.Fatal(err)
	}
	if reader.LinkType() != layers.LinkTypeEthernet {
		t.Fatalf("legacy handshake output link type = %v", reader.LinkType())
	}
	data, _, err := reader.ReadPacketData()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(frame) {
		t.Fatalf("legacy payload = %x, want %x", data, frame)
	}
}
