package packets

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func testRadiotapBeacon() []byte {
	// Radiotap header (version 0, one flags field) + 802.11 beacon.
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

func TestPPIGPSGoldenEncoding(t *testing.T) {
	gps := &PPIGPS{
		Flags:       PPIGPSFlagGPS,
		HasPosition: true,
		Latitude:    -45,
		Longitude:   90,
		HasAltitude: true,
		Altitude:    -10.25,
	}
	data, err := gps.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	wantGPS, _ := hex.DecodeString("010018000f00000002000000805d775000bbeea09c41486b")
	if !bytes.Equal(data, wantGPS) {
		t.Fatalf("GPS field = %x, want %x", data, wantGPS)
	}

	payload := []byte{0xde, 0xad, 0xbe, 0xef}
	wrapped, err := WrapPPI(layers.LinkTypeIEEE80211Radio, payload, gps)
	if err != nil {
		t.Fatal(err)
	}
	wantHeader, _ := hex.DecodeString("000024007f00000032751800" + hex.EncodeToString(wantGPS))
	if !bytes.Equal(wrapped, append(wantHeader, payload...)) {
		t.Fatalf("PPI packet = %x, want %x", wrapped, append(wantHeader, payload...))
	}

	parsed, err := ParsePPI(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Version != 0 || parsed.Flags != 0 || parsed.DLT != layers.LinkTypeIEEE80211Radio ||
		int(parsed.Length) != len(wantHeader) || len(parsed.Fields) != 1 {
		t.Fatalf("unexpected PPI header: %+v", parsed)
	}
	if parsed.Fields[0].Type != PPIFieldTypeGPS || len(parsed.Fields[0].Data) != 24 {
		t.Fatalf("unexpected PPI field: %+v", parsed.Fields[0])
	}
	if !bytes.Equal(parsed.LayerPayload(), payload) {
		t.Fatalf("PPI payload = %x, want %x", parsed.LayerPayload(), payload)
	}
	decoded, err := parsed.GPS()
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Flags != PPIGPSFlagGPS || !decoded.HasPosition || !decoded.HasAltitude ||
		decoded.Latitude != -45 || decoded.Longitude != 90 || decoded.Altitude != -10.25 {
		t.Fatalf("decoded GPS = %+v", decoded)
	}
}

func TestPPIGPSFixedPointRoundTrip(t *testing.T) {
	coordinates := []float64{-180, -90, -45.1234567, 0, 12.7654321, 90, 180}
	for _, value := range coordinates {
		raw, err := encodeFixed3_7(value)
		if err != nil {
			t.Fatalf("encodeFixed3_7(%v): %v", value, err)
		}
		got := decodeFixed3_7(raw)
		if math.Abs(got-value) > 0.0000001 {
			t.Fatalf("fixed3.7 roundtrip %v -> %v", value, got)
		}
	}
	altitudes := []float64{-180000, -1000.25, 0, 42.5, 8848.86, 180000}
	for _, value := range altitudes {
		raw, err := encodeFixed6_4(value)
		if err != nil {
			t.Fatalf("encodeFixed6_4(%v): %v", value, err)
		}
		got := decodeFixed6_4(raw)
		if math.Abs(got-value) > 0.0001 {
			t.Fatalf("fixed6.4 roundtrip %v -> %v", value, got)
		}
	}
	for _, value := range []float64{-180.00001, 180.00001, math.NaN()} {
		if _, err := encodeFixed3_7(value); err == nil {
			t.Fatalf("encodeFixed3_7(%v) should fail", value)
		}
	}
	for _, value := range []float64{-180000.1, 180000.1, math.Inf(1)} {
		if _, err := encodeFixed6_4(value); err == nil {
			t.Fatalf("encodeFixed6_4(%v) should fail", value)
		}
	}
}

func TestPPIWithoutGPSAndNoFix(t *testing.T) {
	payload := []byte("payload")
	wrapped, err := WrapPPI(layers.LinkTypeEthernet, payload, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped) != ppiHeaderLen+len(payload) {
		t.Fatalf("unexpected no-GPS PPI length %d", len(wrapped))
	}
	parsed, err := ParsePPI(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.DLT != layers.LinkTypeEthernet || len(parsed.Fields) != 0 {
		t.Fatalf("unexpected no-GPS PPI: %+v", parsed)
	}
	if gps, err := parsed.GPS(); err != nil || gps != nil {
		t.Fatalf("expected no GPS field, got %+v err %v", gps, err)
	}

	gps := &PPIGPS{Flags: PPIGPSFlagNoFix}
	wrapped, err = WrapPPI(layers.LinkTypeEthernet, payload, gps)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = ParsePPI(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := parsed.GPS()
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Flags != PPIGPSFlagNoFix || decoded.HasPosition || decoded.HasAltitude {
		t.Fatalf("unexpected no-fix GPS: %+v", decoded)
	}
}

func TestPPISerializableLayerAndGopacketDecode(t *testing.T) {
	frame := testRadiotapBeacon()
	gps := &PPIGPS{
		Flags:       PPIGPSFlagGPS,
		HasPosition: true,
		Latitude:    43.1234567,
		Longitude:   12.7654321,
		HasAltitude: true,
		Altitude:    42.5,
	}
	ppi := &PPI{Version: 0, DLT: layers.LinkTypeIEEE80211Radio}
	gpsField, err := gps.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	ppi.Fields = append(ppi.Fields, PPIField{Type: PPIFieldTypeGPS, Data: gpsField})

	if err, encoded := Serialize(ppi, gopacket.Payload(frame)); err != nil {
		t.Fatal(err)
	} else if wrapped, err := WrapPPI(layers.LinkTypeIEEE80211Radio, frame, gps); err != nil {
		t.Fatal(err)
	} else if !bytes.Equal(encoded, wrapped) {
		t.Fatalf("Serialize() = %x, WrapPPI() = %x", encoded, wrapped)
	}

	wrapped, err := WrapPPI(layers.LinkTypeIEEE80211Radio, frame, gps)
	if err != nil {
		t.Fatal(err)
	}
	if got := layers.LinkType(LinkTypePPI).String(); got != "PPI" {
		t.Fatalf("PPI link type name = %q", got)
	}

	packet := gopacket.NewPacket(wrapped, LinkTypePPI, gopacket.Default)
	if layer := packet.ErrorLayer(); layer != nil {
		t.Fatalf("decode failed: %v", layer.Error())
	}
	ppiLayer, ok := packet.Layer(LayerTypePPI).(*PPI)
	if !ok || ppiLayer == nil {
		t.Fatalf("missing PPI layer: %v", packet.Layers())
	}
	if packet.Layer(layers.LayerTypeRadioTap) == nil {
		t.Fatal("missing inner radiotap layer")
	}
	if packet.Layer(layers.LayerTypeDot11) == nil {
		t.Fatal("missing inner 802.11 layer")
	}
	if !bytes.Equal(ppiLayer.LayerPayload(), frame) {
		t.Fatal("decoded PPI payload differs from original frame")
	}
	decoded, err := ppiLayer.GPS()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(decoded.Latitude-gps.Latitude) > 0.0000001 ||
		math.Abs(decoded.Longitude-gps.Longitude) > 0.0000001 ||
		decoded.Altitude != gps.Altitude {
		t.Fatalf("decoded GPS = %+v, want %+v", decoded, gps)
	}
}

func TestPPIAlignmentPadding(t *testing.T) {
	ppi := &PPI{
		Version: 0,
		Flags:   ppiFlagAligned,
		DLT:     layers.LinkTypeEthernet,
		Fields:  []PPIField{{Type: 30000, Data: []byte{0xaa}}},
	}
	header, err := ppi.Header()
	if err != nil {
		t.Fatal(err)
	}
	// 8 byte base + 4 byte field header + 1 byte data + 3 bytes padding.
	if len(header) != 16 {
		t.Fatalf("aligned header length = %d, want 16", len(header))
	}
	if got := binary.LittleEndian.Uint16(header[2:4]); int(got) != len(header) {
		t.Fatalf("header length field = %d, want %d", got, len(header))
	}
	if !bytes.Equal(header[13:16], []byte{0, 0, 0}) {
		t.Fatalf("missing alignment padding: %x", header)
	}
	parsed, err := ParsePPI(append(header, 0x42))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Fields) != 1 || !bytes.Equal(parsed.Fields[0].Data, []byte{0xaa}) ||
		!bytes.Equal(parsed.LayerPayload(), []byte{0x42}) {
		t.Fatalf("unexpected aligned PPI parse: %+v payload=%x", parsed, parsed.LayerPayload())
	}
}

func TestPPIMalformedInputs(t *testing.T) {
	valid, err := WrapPPI(layers.LinkTypeEthernet, []byte{1, 2, 3}, &PPIGPS{
		Flags:       PPIGPSFlagGPS,
		HasPosition: true,
		Latitude:    1,
		Longitude:   2,
		HasAltitude: true,
		Altitude:    3,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ParsePPI(nil); err == nil {
		t.Fatal("empty PPI should fail")
	}
	badVersion := append([]byte(nil), valid...)
	badVersion[0] = 1
	if _, err := ParsePPI(badVersion); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("bad version error = %v", err)
	}
	badLen := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint16(badLen[2:4], 4)
	if _, err := ParsePPI(badLen); err == nil {
		t.Fatal("short PPI header length should fail")
	}
	tooLong := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint16(tooLong[2:4], uint16(len(tooLong)+1))
	if _, err := ParsePPI(tooLong); err == nil {
		t.Fatal("PPI length beyond packet should fail")
	}
	truncatedField := append([]byte(nil), valid[:10]...)
	binary.LittleEndian.PutUint16(truncatedField[2:4], uint16(len(truncatedField)))
	if _, err := ParsePPI(truncatedField); err == nil {
		t.Fatal("truncated field header should fail")
	}
	fieldOverflow := append([]byte(nil), valid[:12]...)
	binary.LittleEndian.PutUint16(fieldOverflow[2:4], uint16(len(fieldOverflow)))
	if _, err := ParsePPI(fieldOverflow); err == nil {
		t.Fatal("field longer than PPI header should fail")
	}
	badDLT := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint32(badDLT[4:8], 70000)
	if _, err := ParsePPI(badDLT); err == nil {
		t.Fatal("out-of-range DLT should fail")
	}
	if _, err := (&PPI{Version: 1}).Header(); err == nil {
		t.Fatal("unsupported encode version should fail")
	}
	if _, err := (&PPI{Fields: []PPIField{{Type: 1, Data: make([]byte, 70000)}}}).Header(); err == nil {
		t.Fatal("oversized field should fail")
	}
}

func TestPPIGPSMalformed(t *testing.T) {
	valid, err := (&PPIGPS{
		Flags:       PPIGPSFlagGPS,
		HasPosition: true,
		Latitude:    1,
		Longitude:   2,
		HasAltitude: true,
		Altitude:    3,
	}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	var gps PPIGPS
	for _, test := range []struct {
		name string
		data []byte
		want string
	}{
		{"too short", valid[:7], "too short"},
		{"bad version", func() []byte { b := append([]byte(nil), valid...); b[0] = 9; return b }(), "version"},
		{"bad length", func() []byte { b := append([]byte(nil), valid...); binary.LittleEndian.PutUint16(b[2:4], 7); return b }(), "length"},
		{"length beyond data", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint16(b[2:4], uint16(len(b)+1))
			return b
		}(), "length"},
		{"missing flags", func() []byte {
			// GPSFlags is optional: a GPS tag with position fields and no
			// flags is valid.
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint16(b[2:4], 16)
			binary.LittleEndian.PutUint32(b[4:8], PPIGPSPresentLatitude|PPIGPSPresentLongitude)
			out := append([]byte(nil), b[:8]...)
			out = append(out, b[12:20]...)
			return out
		}(), ""},
		{"truncated latitude", func() []byte {
			b := append([]byte(nil), valid[:16]...)
			binary.LittleEndian.PutUint16(b[2:4], 12)
			binary.LittleEndian.PutUint32(b[4:8], PPIGPSPresentFlags|PPIGPSPresentLatitude)
			return b
		}(), "latitude field is truncated"},
		{"truncated altitude", func() []byte {
			b := append([]byte(nil), valid[:16]...)
			binary.LittleEndian.PutUint16(b[2:4], 12)
			binary.LittleEndian.PutUint32(b[4:8], PPIGPSPresentFlags|PPIGPSPresentAltitude)
			return b
		}(), "altitude field is truncated"},
		{"unknown present bit", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(b[4:8], PPIGPSPresentFlags|(1<<10))
			return b
		}(), "unknown PPI GPS present bit"},
		{"extension unsupported", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(b[4:8], PPIGPSPresentFlags|(1<<31))
			return b
		}(), "extension fields"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := gps.UnmarshalBinary(test.data)
			if test.want == "" {
				if err != nil {
					t.Fatalf("UnmarshalBinary() unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("UnmarshalBinary() error = %v, want containing %q", err, test.want)
			}
		})
	}

	for _, g := range []*PPIGPS{
		{HasPosition: true, Latitude: 91, Longitude: 0},
		{HasPosition: true, Latitude: 0, Longitude: -181},
		{HasAltitude: true, Altitude: 180001},
		{HasAltitude: true, Altitude: math.NaN()},
	} {
		if _, err := g.MarshalBinary(); err == nil {
			t.Fatalf("MarshalBinary(%+v) should fail", g)
		}
	}
}

func TestPPIGPSPresentBitVariants(t *testing.T) {
	// A GPS field with only flags must encode as 12 bytes.
	flagsOnly := &PPIGPS{Flags: PPIGPSFlagNoFix}
	data, err := flagsOnly.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 12 || binary.LittleEndian.Uint32(data[4:8]) != PPIGPSPresentFlags {
		t.Fatalf("flags-only GPS = %x", data)
	}
	var decoded PPIGPS
	if err := decoded.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	if decoded.Flags != PPIGPSFlagNoFix || decoded.HasPosition || decoded.HasAltitude {
		t.Fatalf("decoded flags-only = %+v", decoded)
	}

	// Altitude without a position is valid in the PPI format.
	altOnly := &PPIGPS{Flags: PPIGPSFlagManual, HasAltitude: true, Altitude: 123.5}
	data, err = altOnly.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := decoded.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	if decoded.HasPosition || !decoded.HasAltitude || decoded.Altitude != 123.5 {
		t.Fatalf("decoded alt-only = %+v", decoded)
	}
}

func TestPPIGPSFromFix(t *testing.T) {
	now := time.Now()
	if gps := PPIGPSFromFix(time.Time{}, 1, 2, 3, "1"); gps != nil {
		t.Fatalf("zero update should return nil, got %+v", gps)
	}
	if gps := PPIGPSFromFix(now, 1, 2, 3, ""); gps == nil ||
		gps.Flags != PPIGPSFlagManual || !gps.HasPosition || !gps.HasAltitude {
		t.Fatalf("manual fix = %+v", gps)
	}
	for quality, want := range map[string]uint32{
		"0":           PPIGPSFlagNoFix,
		"invalid":     PPIGPSFlagNoFix,
		"NoFix":       PPIGPSFlagNoFix,
		"NoValueSeen": PPIGPSFlagNoFix,
		"1":           PPIGPSFlagGPS,
		"GPS":         PPIGPSFlagGPS,
		"Mode3D":      PPIGPSFlagGPS,
		"2":           PPIGPSFlagDGPS,
		"3":           PPIGPSFlagPPS,
		"4":           PPIGPSFlagRTK,
		"5":           PPIGPSFlagFloatRTK,
		"6":           PPIGPSFlagDeadReckoning,
		"manual":      PPIGPSFlagManual,
		"sim":         PPIGPSFlagSimulation,
	} {
		gps := PPIGPSFromFix(now, 10, 20, 30, quality)
		if gps == nil || gps.Flags != want {
			t.Fatalf("fix quality %q: %+v, want flags %#x", quality, gps, want)
		}
		if want == PPIGPSFlagNoFix {
			if gps.HasPosition || gps.HasAltitude {
				t.Fatalf("nofix quality %q has position: %+v", quality, gps)
			}
		} else if !gps.HasPosition || gps.Latitude != 10 || gps.Longitude != 20 || gps.Altitude != 30 {
			t.Fatalf("valid quality %q: %+v", quality, gps)
		}
	}
	for _, coords := range [][3]float64{
		{91, 0, 0},
		{0, 181, 0},
		{0, 0, -180001},
		{math.NaN(), 0, 0},
	} {
		gps := PPIGPSFromFix(now, coords[0], coords[1], coords[2], "1")
		if gps == nil || gps.Flags != PPIGPSFlagNoFix || gps.HasPosition || gps.HasAltitude {
			t.Fatalf("invalid coordinates %v: %+v", coords, gps)
		}
	}
}
