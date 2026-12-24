package net_sniff

import (
	"bytes"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
	"github.com/gopacket/gopacket/pcapgo"
)

func ppiTestSession(t *testing.T) *session.Session {
	t.Helper()
	env, err := session.NewEnvironment("")
	if err != nil {
		t.Fatal(err)
	}
	iface := &network.Endpoint{
		IpAddress: "192.168.1.100",
		HwAddress: "aa:bb:cc:dd:ee:ff",
		Hostname:  "test0",
	}
	iface.SetIP("192.168.1.100")
	iface.SetBits(24)
	iface.IP = net.ParseIP("192.168.1.100")
	iface.HW, _ = net.ParseMAC("aa:bb:cc:dd:ee:ff")
	return &session.Session{
		Interface: iface,
		Env:       env,
		Events:    session.NewEventPool(false, false),
		StartedAt: time.Now(),
		Active:    true,
		Modules:   make(session.ModuleList, 0),
	}
}

func ppiTestRadiotapBeacon() []byte {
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

func writePPITestPcap(t *testing.T, path string, linkType layers.LinkType, frames [][]byte) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := pcapgo.NewWriter(f)
	if err := w.WriteFileHeader(65535, linkType); err != nil {
		f.Close()
		t.Fatal(err)
	}
	for i, frame := range frames {
		ci := gopacket.CaptureInfo{
			Timestamp:     time.Unix(1700000000+int64(i), 0).UTC(),
			CaptureLength: len(frame),
			Length:        len(frame),
		}
		if err := w.WritePacket(ci, frame); err != nil {
			f.Close()
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func skipIfOfflinePcapUnavailable(t *testing.T, path string) {
	t.Helper()
	handle, err := pcap.OpenOffline(path)
	if err == nil {
		handle.Close()
		return
	}
	if runtime.GOOS == "windows" {
		t.Skipf("libpcap runtime unavailable: %v", err)
	}
	t.Fatalf("cannot open capture %s: %v", path, err)
}

func TestPPIOutputThroughSniffer(t *testing.T) {
	frameA := ppiTestRadiotapBeacon()
	frameB := append([]byte(nil), frameA...)
	frameB[len(frameB)-6] = 'o'
	frameB[len(frameB)-5] = 't'
	frameB[len(frameB)-4] = 'h'

	input := filepath.Join(t.TempDir(), "input.pcap")
	writePPITestPcap(t, input, layers.LinkTypeIEEE80211Radio, [][]byte{frameA, frameB})
	skipIfOfflinePcapUnavailable(t, input)

	for _, withGPS := range []bool{true, false} {
		t.Run("gps="+strconv.FormatBool(withGPS), func(t *testing.T) {
			sess := ppiTestSession(t)
			if withGPS {
				sess.GPS = session.GPS{
					Updated:    time.Now(),
					Latitude:   43.1234567,
					Longitude:  12.7654321,
					Altitude:   42.5,
					FixQuality: "1",
				}
			}
			output := filepath.Join(t.TempDir(), "output.pcap")
			mod := NewSniffer(sess)
			sess.Env.Set("net.sniff.source", input)
			sess.Env.Set("net.sniff.output", output)
			sess.Env.Set("net.sniff.ppi", "true")
			sess.Env.Set("net.sniff.filter", "")
			sess.Env.Set("net.sniff.local", "true")

			if err := mod.Start(); err != nil {
				t.Fatal(err)
			}
			select {
			case <-mod.done:
			case <-time.After(3 * time.Second):
				t.Fatal("sniffer did not finish offline replay")
			}
			if err := mod.Stop(); err != nil {
				t.Fatal(err)
			}

			f, err := os.Open(output)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			reader, err := pcapgo.NewNgReader(f, pcapgo.DefaultNgReaderOptions)
			if err != nil {
				t.Fatal(err)
			}
			if reader.LinkType() != packets.LinkTypePPI {
				t.Fatalf("output link type = %v, want PPI", reader.LinkType())
			}

			var gotFrames [][]byte
			for {
				data, _, err := reader.ReadPacketData()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				ppi, err := packets.ParsePPI(data)
				if err != nil {
					t.Fatalf("invalid PPI packet: %v", err)
				}
				if ppi.DLT != layers.LinkTypeIEEE80211Radio {
					t.Fatalf("inner DLT = %v", ppi.DLT)
				}
				gps, err := ppi.GPS()
				if err != nil {
					t.Fatalf("invalid PPI GPS: %v", err)
				}
				if withGPS {
					if gps == nil || gps.Flags != packets.PPIGPSFlagGPS || !gps.HasPosition ||
						math.Abs(gps.Latitude-43.1234567) > 0.0000001 ||
						math.Abs(gps.Longitude-12.7654321) > 0.0000001 ||
						gps.Altitude != 42.5 {
						t.Fatalf("unexpected GPS field: %+v", gps)
					}
				} else if gps != nil {
					t.Fatalf("unexpected GPS field without GPS: %+v", gps)
				}
				gotFrames = append(gotFrames, append([]byte(nil), ppi.LayerPayload()...))
			}
			if len(gotFrames) != 2 || !bytes.Equal(gotFrames[0], frameA) || !bytes.Equal(gotFrames[1], frameB) {
				t.Fatalf("captured frames = %x, want %x and %x", gotFrames, frameA, frameB)
			}

			// Verify that our custom PPI link type is also replayable through gopacket.
			pkt := gopacket.NewPacket(append([]byte(nil), mustWrapPPI(t, frameA, withGPS)...), packets.LinkTypePPI, gopacket.Default)
			if pkt.ErrorLayer() != nil {
				t.Fatalf("gopacket decode failed: %v", pkt.ErrorLayer().Error())
			}
			if pkt.Layer(packets.LayerTypePPI) == nil || pkt.Layer(layers.LayerTypeRadioTap) == nil || pkt.Layer(layers.LayerTypeDot11) == nil {
				t.Fatalf("missing layers in decoded packet: %v", pkt.Layers())
			}

			// Optional Wireshark validation when tshark is installed.
			if bin, err := exec.LookPath("tshark"); err == nil {
				args := []string{"-r", output, "-T", "fields", "-e", "ppi.version", "-e", "ppi.dlt", "-e", "frame.protocols"}
				if withGPS {
					args = append(args, "-e", "ppi_gps.lat", "-e", "ppi_gps.lon", "-e", "ppi_gps.alt")
				}
				out, err := exec.Command(bin, args...).CombinedOutput()
				if err != nil {
					t.Fatalf("tshark failed: %v\n%s", err, out)
				}
				lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r\n", "\n"), "\n")
				if len(lines) != 2 {
					t.Fatalf("unexpected tshark output: %q", out)
				}
				fields := strings.Split(lines[0], "\t")
				if len(fields) < 3 || fields[0] != "0" || fields[1] != "127" ||
					!strings.HasPrefix(fields[2], "ppi:") ||
					!strings.Contains(fields[2], "radiotap:wlan_radio:wlan") {
					t.Fatalf("unexpected tshark PPI decode: %q", lines[0])
				}
				if withGPS {
					if len(fields) < 6 || fields[3] != "43.1234567" ||
						fields[4] != "12.7654321" || fields[5] != "42.5" {
						t.Fatalf("tshark did not decode PPI GPS: %q", lines[0])
					}
				}
			}
		})
	}
}

func mustWrapPPI(t *testing.T, frame []byte, withGPS bool) []byte {
	t.Helper()
	var gps *packets.PPIGPS
	if withGPS {
		gps = &packets.PPIGPS{
			Flags:       packets.PPIGPSFlagGPS,
			HasPosition: true,
			Latitude:    43.1234567,
			Longitude:   12.7654321,
			HasAltitude: true,
			Altitude:    42.5,
		}
	}
	out, err := packets.WrapPPI(layers.LinkTypeIEEE80211Radio, frame, gps)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPPIOutputDoesNotDoubleWrapPPISource(t *testing.T) {
	frame := ppiTestRadiotapBeacon()
	wrapped := mustWrapPPI(t, frame, true)
	input := filepath.Join(t.TempDir(), "input-ppi.pcap")
	writePPITestPcap(t, input, packets.LinkTypePPI, [][]byte{wrapped})
	skipIfOfflinePcapUnavailable(t, input)
	output := filepath.Join(t.TempDir(), "output-ppi.pcap")

	sess := ppiTestSession(t)
	mod := NewSniffer(sess)
	sess.Env.Set("net.sniff.source", input)
	sess.Env.Set("net.sniff.output", output)
	sess.Env.Set("net.sniff.ppi", "true")
	sess.Env.Set("net.sniff.filter", "")
	sess.Env.Set("net.sniff.local", "true")

	if err := mod.Start(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-mod.done:
	case <-time.After(3 * time.Second):
		t.Fatal("sniffer did not finish offline replay")
	}
	if err := mod.Stop(); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader, err := pcapgo.NewNgReader(f, pcapgo.DefaultNgReaderOptions)
	if err != nil {
		t.Fatal(err)
	}
	if reader.LinkType() != packets.LinkTypePPI {
		t.Fatalf("output link type = %v", reader.LinkType())
	}
	data, _, err := reader.ReadPacketData()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, wrapped) {
		t.Fatalf("PPI source packet was re-wrapped: got %x, want %x", data, wrapped)
	}
}
