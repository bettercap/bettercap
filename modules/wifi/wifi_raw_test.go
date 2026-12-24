package wifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	rawTestAP     = netMAC("de:ad:be:ef:de:ad")
	rawTestClient = netMAC("de:ad:be:ef:00:01")
)

func netMAC(address string) []byte {
	mac, err := net.ParseMAC(address)
	if err != nil {
		panic(err)
	}
	return mac
}

// rawTestHeader builds the 24 byte header of a management or data frame that
// goes from source to destination, with the BSSID as the third address.
func rawTestHeader(control byte, destination, source, bssid []byte, sequence uint16) []byte {
	header := []byte{control, 0x00, 0x2a, 0x00}
	for _, address := range [][]byte{destination, source, bssid} {
		header = append(header, address...)
	}
	// Sequence control: fragment number in the low bits, sequence number above.
	return append(header, byte(sequence&0x0f)<<4, byte(sequence>>4))
}

func rawTestBeacon(ssid string) []byte {
	beacon := append(rawTestHeader(0x80, bytes.Repeat([]byte{0xff}, 6), rawTestAP, rawTestAP, 0x10), make([]byte, 8)...)
	beacon = append(beacon, 0x64, 0x00) // beacon interval: 100 TU
	beacon = append(beacon, 0x11, 0x00) // capability
	beacon = append(beacon, 0x00, byte(len(ssid)))
	beacon = append(beacon, ssid...)
	return append(beacon, 0x01, 0x01, 0x82) // supported rates
}

// rawTestEAPOL builds a data frame carrying an EAPOL-Key message with the
// given key info and a recognizable nonce.
func rawTestEAPOL(keyInfo uint16) []byte {
	frame := rawTestHeader(0x08, rawTestAP, rawTestClient, rawTestAP, 0x20)
	frame = append(frame, 0xaa, 0xaa, 0x03, 0x00, 0x00, 0x00, 0x88, 0x8e) // LLC/SNAP, EAPOL
	key := []byte{0x02}                                                   // descriptor type: 802.11 (RSN)
	key = append(key, byte(keyInfo>>8), byte(keyInfo))
	key = append(key, 0x01, 0x00)                                        // key length: 256 bits
	key = append(key, 0, 0, 0, 0, 0, 0, 0, 1)                            // replay counter: 1
	key = append(key, bytes.Repeat([]byte{0xab}, 32)...)                 // nonce
	key = append(key, make([]byte, 16)...)                               // IV
	key = append(key, make([]byte, 8)...)                                // RSC
	key = append(key, make([]byte, 8)...)                                // ID
	key = append(key, make([]byte, 16)...)                               // MIC
	key = append(key, 0x00, 0x00)                                        // key data length
	frame = append(frame, 0x02, 0x03, byte(len(key)>>8), byte(len(key))) // EAPOL version 2, type key, length
	return append(frame, key...)
}

// rawTestPacket wraps a frame in a radiotap header on channel 6 and decodes
// it the way the capture loop does.
func rawTestPacket(mpdu []byte, badFCS bool) gopacket.Packet {
	flags := layers.RadioTapFlags(0)
	if badFCS {
		flags = layers.RadioTapFlagsBadFCS
	}
	radiotap := &layers.RadioTap{
		Present: []layers.RadioTapPresent{
			layers.RadioTapPresentChannel | layers.RadioTapPresentDBMAntennaSignal |
				layers.RadioTapPresentDBMAntennaNoise | layers.RadioTapPresentRate | layers.RadioTapPresentFlags,
		},
		RadioTapValues: []layers.RadioTapNamespace{{
			ChannelFrequency: 2437,
			DBMAntennaSignal: -51,
			DBMAntennaNoise:  -95,
			Rate:             24,
			Flags:            flags,
		}},
	}
	buffer := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buffer, gopacket.SerializeOptions{FixLengths: true}, radiotap, gopacket.Payload(mpdu)); err != nil {
		panic(err)
	}
	return gopacket.NewPacket(buffer.Bytes(), layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
}

// decodedOf returns the decoded section of a read report under key.
func decodedOf(t *testing.T, report map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := report[key].(map[string]any)
	if !ok {
		t.Fatalf("no %q object in %v", key, report)
	}
	return value
}

func TestRawFrameReportDecodesFrames(t *testing.T) {
	beacon := rawTestFrameReport(t, rawTestPacket(rawTestBeacon("TestNet"), false))
	if beacon["hex"] == "" || beacon["length"] != float64(len(rawTestBeacon("TestNet"))) || beacon["channel"] != float64(6) ||
		beacon["frequency_mhz"] != float64(2437) || beacon["rssi_dbm"] != float64(-51) || beacon["noise_dbm"] != float64(-95) ||
		beacon["rate_mbps"] != float64(12) || beacon["bad_fcs"] != false {
		t.Fatalf("beacon report: %v", beacon)
	}
	decoded := decodedOf(t, beacon, "decoded")
	if decoded["type"] != "management" || decoded["subtype"] != "beacon" || decoded["type_subtype"] != float64(0x80) ||
		decoded["addr1"] != "ff:ff:ff:ff:ff:ff" || decoded["addr2"] != "de:ad:be:ef:de:ad" ||
		decoded["addr4"] != nil || decoded["sequence"] != float64(1) {
		t.Fatalf("beacon decoded: %v", decoded)
	}
	if flags := decodedOf(t, decoded, "flags"); flags["to_ds"] != false || flags["protected"] != false {
		t.Fatalf("beacon flags: %v", flags)
	}
	info := decodedOf(t, decoded, "info")
	if info["ssid"] != "TestNet" || info["beacon_interval_tu"] != float64(100) {
		t.Fatalf("beacon info: %v", info)
	}
	elements, ok := info["information_elements"].([]any)
	if !ok || len(elements) != 2 {
		t.Fatalf("information elements: %v", info["information_elements"])
	}

	// A frame with a bad checksum is reported as such, not dropped.
	broken := rawTestFrameReport(t, rawTestPacket(rawTestBeacon("TestNet"), true))
	if broken["bad_fcs"] != true {
		t.Fatalf("bad FCS report: %v", broken)
	}

	authentication := append(rawTestHeader(0xb0, rawTestAP, rawTestClient, rawTestAP, 0x30), 0x03, 0x00, 0x01, 0x00, 0x00, 0x00)
	decoded = decodedOf(t, rawTestFrameReport(t, rawTestPacket(authentication, false)), "decoded")
	if decoded["subtype"] != "authentication" || decoded["addr1"] != "de:ad:be:ef:de:ad" {
		t.Fatalf("authentication decoded: %v", decoded)
	}
	auth := decodedOf(t, decodedOf(t, decoded, "info"), "authentication")
	if auth["algorithm"] != "sae" || auth["transaction"] != float64(1) || auth["status"] != float64(0) || auth["status_string"] != "success" {
		t.Fatalf("authentication info: %v", auth)
	}

	deauth := append(rawTestHeader(0xc0, rawTestClient, rawTestAP, rawTestAP, 0x40), 0x07, 0x00)
	decoded = decodedOf(t, rawTestFrameReport(t, rawTestPacket(deauth, false)), "decoded")
	info = decodedOf(t, decoded, "info")
	if decoded["subtype"] != "deauthentication" || info["reason"] != float64(7) || info["reason_string"] == "" {
		t.Fatalf("deauthentication: %v %v", decoded["subtype"], info)
	}

	// Capability info, status 0, and AID 0x4001 whose low 14 bits are 1.
	response := append(rawTestHeader(0x10, rawTestClient, rawTestAP, rawTestAP, 0x50), 0x01, 0x00, 0x00, 0x00, 0x01, 0x40)
	decoded = decodedOf(t, rawTestFrameReport(t, rawTestPacket(response, false)), "decoded")
	info = decodedOf(t, decoded, "info")
	if decoded["subtype"] != "association-response" || info["status_string"] != "success" || info["aid"] != float64(1) || info["status"] != float64(0) {
		t.Fatalf("association response: %v %v", decoded["subtype"], info)
	}

	// Key info: version 2 and pairwise (0x8) plus the bits of each message:
	// M1 ACK, M2 MIC, M3 ACK+Install+MIC+Secure, M4 MIC+Secure.
	for keyInfo, message := range map[uint16]float64{0x008a: 1, 0x010a: 2, 0x03ca: 3, 0x030a: 4} {
		decoded = decodedOf(t, rawTestFrameReport(t, rawTestPacket(rawTestEAPOL(keyInfo), false)), "decoded")
		info = decodedOf(t, decoded, "info")
		eapol := decodedOf(t, info, "eapol")
		if decoded["type"] != "data" || info["ethertype"] != "0x888e" || eapol["message"] != message ||
			eapol["key_type"] != "pairwise" || eapol["replay_counter"] != float64(1) ||
			eapol["nonce"] != strings.Repeat("ab", 32) {
			t.Fatalf("EAPOL key info %#x: %v %v", keyInfo, info, eapol)
		}
	}

	// Whatever gopacket cannot decode is still returned, with its bytes.
	short := rawTestFrameReport(t, rawTestPacket([]byte{0x80, 0x00, 0xab}, false))
	if short["hex"] != "8000ab" || decodedOf(t, short, "decoded")["error"] == nil {
		t.Fatalf("short frame: %v", short)
	}
}

func rawTestFrameReport(t *testing.T, packet gopacket.Packet) map[string]any {
	t.Helper()
	report := newRawFrameReport("wlan0", rawFrameFromPacket(packet))
	if report.Radio != "wlan0" {
		t.Fatalf("radio %q", report.Radio)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var generic map[string]any
	if err := json.Unmarshal(encoded, &generic); err != nil {
		t.Fatal(err)
	}
	return generic
}

// waitForRawReader reports whether a wifi.radio.read registered on the module
// within a few seconds.
func waitForRawReader(mod *WiFiModule) bool {
	for i := 0; i < 500; i++ {
		if mod.rawTap.waiting() {
			return true
		}
		time.Sleep(2 * time.Millisecond)
	}
	return false
}

type testKernelRadio struct {
	testMonitor
}

func (*testKernelRadio) Name() string                  { return "wlan0" }
func (*testKernelRadio) Prepare() error                { return nil }
func (*testKernelRadio) SetTxPower(int) error          { return nil }
func (*testKernelRadio) SetTxPowerAuto() error         { return nil }
func (*testKernelRadio) SetRegion(string) error        { return nil }
func (*testKernelRadio) Open() (network.Handle, error) { return nil, nil }

type testCaptureHandle struct {
	network.Handle
	written [][]byte
	err     error
}

func (h *testCaptureHandle) WritePacketData(data []byte) error {
	if h.err != nil {
		return h.err
	}
	h.written = append(h.written, bytes.Clone(data))
	return nil
}

func (*testCaptureHandle) LinkType() layers.LinkType {
	return layers.LinkTypeIEEE80211Radio
}
func (*testCaptureHandle) Close() {}

func TestRawFramesOnKernelInterface(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	s.Modules = append(s.Modules, mod)
	var stdout bytes.Buffer
	s.Events.OnPrint(func(format string, a ...interface{}) { fmt.Fprintf(&stdout, format, a...) })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	radio := &testKernelRadio{}
	handle := &testCaptureHandle{}
	mod.radio, mod.handle, mod.captureCtx, mod.stopCapture = radio, handle, ctx, cancel

	if err := s.Run("wifi.radio.info"); err != nil {
		t.Fatal(err)
	}
	var info map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil || info["radio"] != "wlan0" || info["driver"] != "kernel" ||
		info["raw_tx"] != false || len(info["channels"].([]any)) != 3 {
		t.Fatalf("kernel info: %s (%v)", stdout.String(), err)
	}

	const ackHex = "D4000000AABBCCDDEEFF"
	if err := s.Run("wifi.radio.write " + ackHex); err == nil || !strings.Contains(err.Error(), "cannot inject") {
		t.Fatalf("write without injection: %v", err)
	}
	radio.inject = true
	for frame, expected := range map[string]string{
		"8000ab": "frame too short",
		"abc":    "odd length",
	} {
		if err := s.Run("wifi.radio.write " + frame); err == nil || !strings.Contains(err.Error(), expected) {
			t.Fatalf("write %s: %v", frame, err)
		}
	}
	if len(handle.written) != 0 {
		t.Fatalf("refused frames were written: %x", handle.written)
	}

	stdout.Reset()
	if err := s.Run("wifi.radio.write " + ackHex); err != nil {
		t.Fatal(err)
	}
	var report map[string]any
	ack := []byte{0xd4, 0, 0, 0, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || report["radio"] != "wlan0" || report["written"] != float64(len(ack)) {
		t.Fatalf("write report: %s (%v)", stdout.String(), err)
	}
	if want := append([]byte{0, 0, 8, 0, 0, 0, 0, 0}, ack...); len(handle.written) != 1 || !bytes.Equal(handle.written[0], want) {
		t.Fatalf("written packet %x, want %x", handle.written, want)
	}
	handle.err = errors.New("TX queue full")
	if err := s.Run("wifi.radio.write " + ackHex); err == nil || !errors.Is(err, handle.err) {
		t.Fatalf("write error: %v", err)
	}

	// A reader is served the first frame that contains its filter.
	readDone := make(chan error, 1)
	stdout.Reset()
	go func() { readDone <- s.Run("wifi.radio.read 5 546573744e6574") }() // the SSID "TestNet" in hexadecimal
	if !waitForRawReader(mod) {
		t.Fatal("reader did not register")
	}
	mod.rawTap.offer(rawFrameFromPacket(rawTestPacket(rawTestBeacon("OtherNet"), false)))
	select {
	case err := <-readDone:
		t.Fatalf("a frame that does not match the filter was delivered: %v", err)
	default:
	}
	if !mod.rawTap.waiting() {
		t.Fatal("the reader stopped waiting on a frame that does not match the filter")
	}
	beacon := rawTestBeacon("TestNet")
	if !bytes.Contains(beacon, rawTestAP) {
		t.Fatal("the beacon does not contain the filter")
	}
	mod.rawTap.offer(rawFrameFromPacket(rawTestPacket(beacon, false)))
	select {
	case err := <-readDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the matching frame was not delivered")
	}
	var frame map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &frame); err != nil || frame["radio"] != "wlan0" || frame["hex"] == "" ||
		decodedOf(t, frame, "decoded")["subtype"] != "beacon" ||
		decodedOf(t, decodedOf(t, frame, "decoded"), "info")["ssid"] != "TestNet" {
		t.Fatalf("kernel read: %s (%v)", stdout.String(), err)
	}

	if err := s.Run("wifi.radio.read 0.1"); err == nil || !strings.Contains(err.Error(), "waiting for a frame") {
		t.Fatalf("read without frames: %v", err)
	}

	// Stopping recon wakes a reader instead of letting it wait for its timeout.
	readDone = make(chan error, 1)
	go func() { readDone <- s.Run("wifi.radio.read 60") }()
	if !waitForRawReader(mod) {
		t.Fatal("reader did not register")
	}
	cancel()
	select {
	case err := <-readDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("read after stop: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the reader was not woken by the stopped capture")
	}
	if mod.rawTap.waiting() {
		t.Fatal("a timed out or cancelled reader is still registered")
	}

	mod.captureCtx = nil
	if err := s.Run("wifi.radio.read"); err == nil || !errors.Is(err, errNoCapture) {
		t.Fatalf("read without capture: %v", err)
	}
	if _, err := mod.writeRadioFrame(ackHex); err == nil || !errors.Is(err, errNoCapture) {
		t.Fatalf("write without capture: %v", err)
	}
}
