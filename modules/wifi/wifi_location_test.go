package wifi

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
)

func locationTestSnapshot(essid, bssid string, channel, frequency int, encryption, vendor string) network.StationSnapshot {
	return network.StationSnapshot{
		HwAddress:  bssid,
		Hostname:   essid,
		Encryption: encryption,
		Vendor:     vendor,
		Channel:    channel,
		Frequency:  frequency,
	}
}

func locationTestGPS(updated time.Time, lat, lon, alt float64, quality string, hdop float64, sats int64) session.GPS {
	return session.GPS{
		Updated:       updated,
		Latitude:      lat,
		Longitude:     lon,
		Altitude:      alt,
		FixQuality:    quality,
		HDOP:          hdop,
		NumSatellites: sats,
	}
}

func TestWiFiLocationTrackerAggregation(t *testing.T) {
	tracker := newWiFiLocationTracker()
	base := time.Unix(1700000000, 0).UTC()
	apA := locationTestSnapshot("Cafe, \"Guest\"\nX", "02:00:00:00:00:0a", 6, 2437, "WPA2", "TestVendor")
	apB := locationTestSnapshot("No Fix", "02:00:00:00:00:0b", 11, 2462, "WPA2", "OtherVendor")

	tracker.observe(apA, -80, locationTestGPS(base, 10, 20, 100, "1", 2, 5), base.Add(time.Second))
	tracker.observe(apA, -40, locationTestGPS(base.Add(time.Second), 11, 21, 110, "1", 1, 6), base.Add(2*time.Second))
	tracker.observe(apA, -60, locationTestGPS(base.Add(2*time.Second), 12, 22, 120, "1", 1, 7), base.Add(3*time.Second))
	// A no-fix observation must not overwrite the best located sample.
	tracker.observe(apA, -30, locationTestGPS(base.Add(3*time.Second), 99, 99, 999, "NoFix", 0, 0), base.Add(4*time.Second))
	// GPS entirely off is counted as another no-fix sample.
	tracker.observe(apA, -50, session.GPS{}, base.Add(5*time.Second))
	// An AP with no valid fix should still be represented in reports.
	tracker.observe(apB, -70, session.GPS{}, base.Add(6*time.Second))

	reports := tracker.snapshot()
	if len(reports) != 2 {
		t.Fatalf("got %d reports, want 2", len(reports))
	}
	if reports[0].BSSID != "02:00:00:00:00:0a" || reports[1].BSSID != "02:00:00:00:00:0b" {
		t.Fatalf("reports not sorted by BSSID: %+v", reports)
	}

	a := reports[0]
	if !a.Located || a.Samples != 5 || a.LocatedSamples != 3 || a.NoFixSamples != 2 {
		t.Fatalf("unexpected counts: %+v", a)
	}
	if a.ESSID != apA.Hostname || a.Vendor != "TestVendor" || a.Encryption != "WPA2" ||
		a.Channel != 6 || a.Frequency != 2437 {
		t.Fatalf("unexpected metadata: %+v", a)
	}
	if a.RSSIMax != -30 || math.Abs(a.RSSIAvg-(-52)) > 0.001 {
		t.Fatalf("unexpected RSSI stats: %+v", a)
	}
	if a.BestRSSI != -40 || a.Latitude != 11 || a.Longitude != 21 || a.Altitude != 110 ||
		a.FixQuality != "1" || a.HDOP != 1 || a.Satellites != 6 {
		t.Fatalf("unexpected best fix: %+v", a)
	}
	if !a.BestSeen.Equal(base.Add(2 * time.Second)) {
		t.Fatalf("best seen = %s, want %s", a.BestSeen, base.Add(2*time.Second))
	}
	w1 := locationSampleWeight(-80, 2)
	w2 := locationSampleWeight(-40, 1)
	w3 := locationSampleWeight(-60, 1)
	sum := w1 + w2 + w3
	if math.Abs(a.AvgLatitude-(10*w1+11*w2+12*w3)/sum) > 1e-9 ||
		math.Abs(a.AvgLongitude-(20*w1+21*w2+22*w3)/sum) > 1e-9 ||
		math.Abs(a.AvgAltitude-(100*w1+110*w2+120*w3)/sum) > 1e-9 {
		t.Fatalf("unexpected weighted average: %+v", a)
	}
	if a.MinLatitude != 10 || a.MaxLatitude != 12 ||
		a.MinLongitude != 20 || a.MaxLongitude != 22 ||
		a.MinAltitude != 100 || a.MaxAltitude != 120 {
		t.Fatalf("unexpected bounding box: %+v", a)
	}
	if !a.FirstSeen.Equal(base.Add(time.Second)) || !a.LastSeen.Equal(base.Add(5*time.Second)) {
		t.Fatalf("unexpected seen times: %s .. %s", a.FirstSeen, a.LastSeen)
	}

	b := reports[1]
	if b.Located || b.LocatedSamples != 0 || b.NoFixSamples != 1 || b.Samples != 1 {
		t.Fatalf("unexpected unlocated AP: %+v", b)
	}

	tracker.clear()
	if tracker.count() != 0 || len(tracker.snapshot()) != 0 {
		t.Fatal("clear did not reset tracker")
	}
}

func TestWiFiLocationTrackerTieBreakAndEmptyBSSID(t *testing.T) {
	tracker := newWiFiLocationTracker()
	base := time.Unix(1700000000, 0).UTC()
	ap := locationTestSnapshot("Tie", "02:00:00:00:00:0c", 1, 2412, "WPA2", "")
	tracker.observe(ap, -50, locationTestGPS(base, 1, 2, 3, "1", 5, 4), base.Add(time.Second))
	tracker.observe(ap, -50, locationTestGPS(base, 4, 5, 6, "1", 1, 4), base.Add(2*time.Second))

	reports := tracker.snapshot()
	if len(reports) != 1 || reports[0].Latitude != 4 || reports[0].Longitude != 5 {
		t.Fatalf("equal RSSI should prefer lower HDOP: %+v", reports)
	}
	tracker.observe(network.StationSnapshot{}, -50, session.GPS{}, base)
	if tracker.count() != 1 {
		t.Fatal("empty BSSID observation created an entry")
	}
}

func TestWiFiLocationCSV(t *testing.T) {
	tracker := newWiFiLocationTracker()
	base := time.Unix(1700000000, 0).UTC()
	tracker.observe(locationTestSnapshot("Cafe, \"Guest\"\nX", "02:00:00:00:00:0b", 6, 2437, "WPA2", "Vendor A"),
		-55, locationTestGPS(base, 43.1234567, 12.7654321, 42.5, "1", 1.2, 7), base.Add(time.Second))
	tracker.observe(locationTestSnapshot("No Fix", "02:00:00:00:00:0a", 11, 2462, "WPA3", "Vendor B"),
		-70, session.GPS{}, base.Add(2*time.Second))

	var buf bytes.Buffer
	if err := writeWiFiLocationCSV(&buf, tracker.snapshot()); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(buf.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d CSV rows, want 3", len(rows))
	}
	if len(rows[0]) != len(wifiLocationCSVHeader) {
		t.Fatalf("header has %d columns, want %d", len(rows[0]), len(wifiLocationCSVHeader))
	}
	if rows[1][0] != "02:00:00:00:00:0a" || rows[1][6] != "false" {
		t.Fatalf("unlocated row ordering/content: %v", rows[1])
	}
	if rows[1][12] != "" || rows[1][13] != "" || rows[1][14] != "" || rows[1][24] != "" {
		t.Fatalf("unlocated row should have blank coordinates: %v", rows[1])
	}
	if rows[2][0] != "02:00:00:00:00:0b" || rows[2][1] != "Cafe, \"Guest\"\nX" ||
		rows[2][6] != "true" || rows[2][12] != "43.1234567" || rows[2][13] != "12.7654321" ||
		rows[2][14] != "42.5000" || rows[2][24] != "-55" {
		t.Fatalf("unexpected located row: %v", rows[2])
	}
	for i := range rows {
		if len(rows[i]) != len(wifiLocationCSVHeader) {
			t.Fatalf("row %d has %d columns, want %d", i, len(rows[i]), len(wifiLocationCSVHeader))
		}
	}
}

func TestWiFiLocationKML(t *testing.T) {
	tracker := newWiFiLocationTracker()
	base := time.Unix(1700000000, 0).UTC()
	tracker.observe(locationTestSnapshot("Cafe & <Bar>", "02:00:00:00:00:01", 6, 2437, "WPA2", "Vendor"),
		-50, locationTestGPS(base, 43.1234567, 12.7654321, 42.5, "1", 1.2, 7), base.Add(time.Second))
	tracker.observe(locationTestSnapshot("Empty", "02:00:00:00:00:02", 11, 2462, "WPA3", "Vendor"),
		-60, session.GPS{}, base.Add(2*time.Second))

	var buf bytes.Buffer
	located, err := writeWiFiLocationKML(&buf, tracker.snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if located != 1 {
		t.Fatalf("located placemarks = %d, want 1", located)
	}
	if !strings.HasPrefix(buf.String(), xml.Header) {
		t.Fatalf("missing XML header: %q", buf.String()[:min(len(buf.String()), 60)])
	}

	type testPoint struct {
		AltitudeMode string `xml:"altitudeMode"`
		Coordinates  string `xml:"coordinates"`
	}
	type testData struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value"`
	}
	type testPlacemark struct {
		Name        string     `xml:"name"`
		Description string     `xml:"description"`
		Point       testPoint  `xml:"Point"`
		Data        []testData `xml:"ExtendedData>Data"`
	}
	var doc struct {
		XMLName    xml.Name        `xml:"kml"`
		Placemarks []testPlacemark `xml:"Document>Placemark"`
	}
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Placemarks) != 1 {
		t.Fatalf("decoded %d placemarks, want 1", len(doc.Placemarks))
	}
	place := doc.Placemarks[0]
	if place.Name != "Cafe & <Bar> (02:00:00:00:00:01)" {
		t.Fatalf("placemark name = %q", place.Name)
	}
	if place.Point.Coordinates != "12.7654321,43.1234567,42.5000" || place.Point.AltitudeMode != "absolute" {
		t.Fatalf("placemark point = %+v", place.Point)
	}
	values := map[string]string{}
	for _, data := range place.Data {
		values[data.Name] = data.Value
	}
	if values["bssid"] != "02:00:00:00:00:01" || values["essid"] != "Cafe & <Bar>" ||
		values["latitude"] != "43.1234567" || values["longitude"] != "12.7654321" ||
		values["avg_latitude"] == "" || values["samples"] != "1" {
		t.Fatalf("unexpected ExtendedData: %+v", values)
	}
	if strings.Contains(buf.String(), "02:00:00:00:00:02") {
		t.Fatal("unlocated AP should not have a KML placemark")
	}

	var empty bytes.Buffer
	located, err = writeWiFiLocationKML(&empty, []WiFiLocationReport{})
	if err != nil || located != 0 {
		t.Fatalf("empty KML: located=%d err=%v", located, err)
	}
	if err := xml.Unmarshal(empty.Bytes(), &doc); err != nil {
		t.Fatalf("empty KML is not valid XML: %v", err)
	}
}

func TestWiFiLocationCommandsAndOutput(t *testing.T) {
	s := createMockSession()
	mod := NewWiFiModule(s)
	s.Modules = append(s.Modules, mod)
	var output bytes.Buffer
	s.Events.OnPrint(func(format string, args ...interface{}) {
		fmt.Fprintf(&output, format, args...)
	})

	base := time.Unix(1700000000, 0).UTC()
	mod.location.observe(locationTestSnapshot("Near", "02:00:00:00:00:01", 6, 2437, "WPA2", "Vendor"),
		-45, locationTestGPS(base, 43.1234567, 12.7654321, 42.5, "1", 1.0, 7), base)
	mod.location.observe(locationTestSnapshot("Far", "02:00:00:00:00:02", 11, 2462, "WPA2", "Vendor"),
		-70, locationTestGPS(base, 45.0, 14.0, 100, "1", 1.0, 7), base)
	mod.location.observe(locationTestSnapshot("NoFix", "02:00:00:00:00:03", 1, 2412, "WPA2", "Vendor"),
		-60, session.GPS{}, base)

	if err := s.Run("wifi.location.show"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "02:00:00:00:00:01") || !strings.Contains(output.String(), "43.1234") {
		t.Fatalf("wifi.location.show output = %q", output.String())
	}

	output.Reset()
	if err := s.Run("wifi.location.within 43.1234567 12.7654321 1000"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Near") || strings.Contains(output.String(), "Far") {
		t.Fatalf("wifi.location.within output = %q", output.String())
	}
	if err := s.Run("wifi.location.within 91 0 100"); err == nil {
		t.Fatal("invalid latitude should fail")
	}
	if err := s.Run("wifi.location.within 0 0 0"); err == nil {
		t.Fatal("invalid radius should fail")
	}

	csvPath := filepath.Join(t.TempDir(), "RUNNER~1", "aps.csv")
	if err := s.Run("wifi.location.export csv " + csvPath); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "bssid,essid") || !strings.Contains(string(data), "02:00:00:00:00:01") {
		t.Fatalf("unexpected CSV export: %q", string(data))
	}

	kmlPath := filepath.Join(t.TempDir(), "RUNNER~1", "sub", "aps.kml")
	if err := s.Run("wifi.location.export kml " + kmlPath); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(kmlPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<kml") || !strings.Contains(string(data), "12.7654321,43.1234567,42.5000") {
		t.Fatalf("unexpected KML export: %q", string(data))
	}
	if err := s.Run("wifi.location.export json " + csvPath); err == nil {
		t.Fatal("unsupported format should fail")
	}

	mod.location.observe(locationTestSnapshot("Again", "02:00:00:00:00:04", 1, 2412, "WPA2", ""),
		-50, locationTestGPS(base, 1, 2, 3, "1", 1, 1), base)
	if err := s.Run("wifi.location.clear"); err != nil {
		t.Fatal(err)
	}
	if mod.location.count() != 0 {
		t.Fatal("wifi.location.clear did not clear tracker")
	}

	mod.location.observe(locationTestSnapshot("Again", "02:00:00:00:00:04", 1, 2412, "WPA2", ""),
		-50, locationTestGPS(base, 1, 2, 3, "1", 1, 1), base)
	if err := s.Run("wifi.clear"); err != nil {
		t.Fatal(err)
	}
	if mod.location.count() != 0 {
		t.Fatal("wifi.clear did not clear location tracker")
	}
}

func TestExpandLocationPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	literal := filepath.Join(t.TempDir(), "RUNNER~1", "aps.csv")
	got, err := expandLocationPath(literal)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs(literal)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("literal tilde path expanded to %q, want %q", got, want)
	}

	got, err = expandLocationPath(filepath.Join("~", "reports", "aps.csv"))
	if err != nil {
		t.Fatal(err)
	}
	want = filepath.Join(home, "reports", "aps.csv")
	if got != want {
		t.Fatalf("home path expanded to %q, want %q", got, want)
	}
}

func TestHaversineMeters(t *testing.T) {
	if got := haversineMeters(0, 0, 0, 0); got != 0 {
		t.Fatalf("zero distance = %v", got)
	}
	// One degree of latitude is about 111.2 km.
	if got := haversineMeters(0, 0, 1, 0); math.Abs(got-111195) > 100 {
		t.Fatalf("one degree latitude = %v", got)
	}
}
