package wifi

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/fs"
	"github.com/evilsocket/islazy/tui"
)

// WiFiLocationReport is the aggregated location information for one AP.
type WiFiLocationReport struct {
	BSSID          string    `json:"bssid"`
	ESSID          string    `json:"essid"`
	Vendor         string    `json:"vendor"`
	Encryption     string    `json:"encryption"`
	Channel        int       `json:"channel"`
	Frequency      int       `json:"frequency"`
	Located        bool      `json:"located"`
	Samples        int       `json:"samples"`
	LocatedSamples int       `json:"located_samples"`
	NoFixSamples   int       `json:"nofix_samples"`
	RSSIMax        int8      `json:"rssi_max"`
	RSSIAvg        float64   `json:"rssi_avg"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	Altitude       float64   `json:"altitude"`
	AvgLatitude    float64   `json:"avg_latitude"`
	AvgLongitude   float64   `json:"avg_longitude"`
	AvgAltitude    float64   `json:"avg_altitude"`
	MinLatitude    float64   `json:"min_latitude"`
	MaxLatitude    float64   `json:"max_latitude"`
	MinLongitude   float64   `json:"min_longitude"`
	MaxLongitude   float64   `json:"max_longitude"`
	MinAltitude    float64   `json:"min_altitude"`
	MaxAltitude    float64   `json:"max_altitude"`
	BestRSSI       int8      `json:"best_rssi"`
	FixQuality     string    `json:"fix_quality"`
	HDOP           float64   `json:"hdop"`
	Satellites     int64     `json:"satellites"`
	BestSeen       time.Time `json:"best_seen"`
	LastFix        time.Time `json:"last_fix"`
	FirstSeen      time.Time `json:"first_seen"`
	LastSeen       time.Time `json:"last_seen"`
}

type wifiLocationEntry struct {
	WiFiLocationReport

	hasRSSI     bool
	rssiSum     int64
	weightSum   float64
	weightedLat float64
	weightedLon float64
	weightedAlt float64
	bestHDOP    float64
	bestFixQual string
	bestSat     int64
	minAltSet   bool
	maxAltSet   bool
}

type wifiLocationTracker struct {
	mu      sync.RWMutex
	entries map[string]*wifiLocationEntry
}

func newWiFiLocationTracker() *wifiLocationTracker {
	return &wifiLocationTracker{entries: make(map[string]*wifiLocationEntry)}
}

func locationSampleWeight(rssi int8, hdop float64) float64 {
	weight := math.Pow(10, float64(rssi)/10.0)
	if hdop > 0 {
		weight /= hdop * hdop
	}
	if weight <= 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
		return 1
	}
	return weight
}

func betterLocationFix(currentRSSI int8, currentHDOP float64, hasBest bool, rssi int8, hdop float64) bool {
	if !hasBest {
		return true
	}
	if rssi != currentRSSI {
		return rssi > currentRSSI
	}
	if hdop > 0 && currentHDOP > 0 {
		return hdop < currentHDOP
	}
	return hdop > 0 && currentHDOP <= 0
}

// observe adds one AP sighting and associates it with the current GPS fix.
func (t *wifiLocationTracker) observe(ap network.StationSnapshot, rssi int8, gps session.GPS, now time.Time) {
	bssidRaw := ap.HwAddress
	if bssidRaw == "" && len(ap.HW) > 0 {
		bssidRaw = ap.HW.String()
	}
	hw, err := net.ParseMAC(strings.TrimSpace(bssidRaw))
	if err != nil || len(hw) == 0 {
		return
	}
	bssid := network.NormalizeMac(hw.String())
	if bssid == "" {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	entry, found := t.entries[bssid]
	if !found {
		entry = &wifiLocationEntry{
			WiFiLocationReport: WiFiLocationReport{BSSID: bssid},
		}
		t.entries[bssid] = entry
	}

	if ap.Hostname != "" {
		entry.ESSID = ap.Hostname
	}
	if ap.Vendor != "" {
		entry.Vendor = ap.Vendor
	}
	if ap.Encryption != "" {
		entry.Encryption = ap.Encryption
	}
	if ap.Cipher != "" {
		if entry.Encryption == "" {
			entry.Encryption = ap.Cipher
		}
	}
	if ap.Channel > 0 {
		entry.Channel = ap.Channel
	}
	if ap.Frequency > 0 {
		entry.Frequency = ap.Frequency
	}

	if entry.FirstSeen.IsZero() || now.Before(entry.FirstSeen) {
		entry.FirstSeen = now
	}
	if entry.LastSeen.IsZero() || now.After(entry.LastSeen) {
		entry.LastSeen = now
	}

	entry.Samples++
	entry.rssiSum += int64(rssi)
	if !entry.hasRSSI || rssi > entry.RSSIMax {
		entry.RSSIMax = rssi
		entry.hasRSSI = true
	}
	entry.RSSIAvg = float64(entry.rssiSum) / float64(entry.Samples)

	if gps.Updated.IsZero() {
		entry.NoFixSamples++
		return
	}

	// Keep the latest fix metadata even when the fix is not usable for a
	// position; reports can then explain why an AP has no coordinates.
	fixQuality := strings.TrimSpace(gps.FixQuality)
	if fixQuality == "" {
		fixQuality = "manual"
	}
	entry.FixQuality = fixQuality
	entry.HDOP = gps.HDOP
	entry.Satellites = gps.NumSatellites
	entry.LastFix = gps.Updated

	fix := packets.PPIGPSFromFix(gps.Updated, gps.Latitude, gps.Longitude, gps.Altitude, gps.FixQuality)
	if fix == nil || !fix.HasPosition {
		entry.NoFixSamples++
		return
	}

	entry.Located = true
	entry.LocatedSamples++
	weight := locationSampleWeight(rssi, gps.HDOP)
	entry.weightSum += weight
	entry.weightedLat += gps.Latitude * weight
	entry.weightedLon += gps.Longitude * weight
	entry.weightedAlt += gps.Altitude * weight

	if betterLocationFix(entry.BestRSSI, entry.bestHDOP, entry.LocatedSamples > 1, rssi, gps.HDOP) {
		entry.BestRSSI = rssi
		entry.Latitude = gps.Latitude
		entry.Longitude = gps.Longitude
		entry.Altitude = gps.Altitude
		entry.BestSeen = now
		entry.bestHDOP = gps.HDOP
		entry.bestFixQual = fixQuality
		entry.bestSat = gps.NumSatellites
	}

	if entry.LocatedSamples == 1 {
		entry.MinLatitude, entry.MaxLatitude = gps.Latitude, gps.Latitude
		entry.MinLongitude, entry.MaxLongitude = gps.Longitude, gps.Longitude
		entry.MinAltitude, entry.MaxAltitude = gps.Altitude, gps.Altitude
		entry.minAltSet, entry.maxAltSet = true, true
	} else {
		if gps.Latitude < entry.MinLatitude {
			entry.MinLatitude = gps.Latitude
		}
		if gps.Latitude > entry.MaxLatitude {
			entry.MaxLatitude = gps.Latitude
		}
		if gps.Longitude < entry.MinLongitude {
			entry.MinLongitude = gps.Longitude
		}
		if gps.Longitude > entry.MaxLongitude {
			entry.MaxLongitude = gps.Longitude
		}
		if !entry.minAltSet || gps.Altitude < entry.MinAltitude {
			entry.MinAltitude = gps.Altitude
			entry.minAltSet = true
		}
		if !entry.maxAltSet || gps.Altitude > entry.MaxAltitude {
			entry.MaxAltitude = gps.Altitude
			entry.maxAltSet = true
		}
	}
}

func (t *wifiLocationTracker) snapshot() []WiFiLocationReport {
	t.mu.RLock()
	reports := make([]WiFiLocationReport, 0, len(t.entries))
	for _, entry := range t.entries {
		report := entry.WiFiLocationReport
		if entry.Located && entry.weightSum > 0 {
			report.AvgLatitude = entry.weightedLat / entry.weightSum
			report.AvgLongitude = entry.weightedLon / entry.weightSum
			report.AvgAltitude = entry.weightedAlt / entry.weightSum
		}
		if entry.Located {
			report.HDOP = entry.bestHDOP
			report.Satellites = entry.bestSat
			report.FixQuality = entry.bestFixQual
		}
		reports = append(reports, report)
	}
	t.mu.RUnlock()

	sort.Slice(reports, func(i, j int) bool {
		return reports[i].BSSID < reports[j].BSSID
	})
	return reports
}

func (t *wifiLocationTracker) clear() {
	t.mu.Lock()
	t.entries = make(map[string]*wifiLocationEntry)
	t.mu.Unlock()
}

func (t *wifiLocationTracker) count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.entries)
}

func formatLocationFloat(value float64, precision int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ""
	}
	return strconv.FormatFloat(value, 'f', precision, 64)
}

func formatLocationTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func locationCSVRow(r WiFiLocationReport) []string {
	located := func() string {
		if r.Located {
			return "true"
		}
		return "false"
	}()
	row := []string{
		r.BSSID,
		r.ESSID,
		r.Vendor,
		r.Encryption,
		strconv.Itoa(r.Channel),
		strconv.Itoa(r.Frequency),
		located,
		strconv.Itoa(r.Samples),
		strconv.Itoa(r.LocatedSamples),
		strconv.Itoa(r.NoFixSamples),
		strconv.Itoa(int(r.RSSIMax)),
		formatLocationFloat(r.RSSIAvg, 2),
		formatLocationFloat(r.Latitude, 7),
		formatLocationFloat(r.Longitude, 7),
		formatLocationFloat(r.Altitude, 4),
		formatLocationFloat(r.AvgLatitude, 7),
		formatLocationFloat(r.AvgLongitude, 7),
		formatLocationFloat(r.AvgAltitude, 4),
		formatLocationFloat(r.MinLatitude, 7),
		formatLocationFloat(r.MaxLatitude, 7),
		formatLocationFloat(r.MinLongitude, 7),
		formatLocationFloat(r.MaxLongitude, 7),
		formatLocationFloat(r.MinAltitude, 4),
		formatLocationFloat(r.MaxAltitude, 4),
		strconv.Itoa(int(r.BestRSSI)),
		r.FixQuality,
		formatLocationFloat(r.HDOP, 2),
		strconv.FormatInt(r.Satellites, 10),
		formatLocationTime(r.FirstSeen),
		formatLocationTime(r.LastSeen),
		formatLocationTime(r.BestSeen),
		formatLocationTime(r.LastFix),
	}
	if !r.Located {
		for _, i := range []int{12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24} {
			row[i] = ""
		}
	}
	return row
}

var wifiLocationCSVHeader = []string{
	"bssid", "essid", "vendor", "encryption", "channel", "frequency", "located",
	"samples", "located_samples", "nofix_samples", "rssi_max", "rssi_avg",
	"latitude", "longitude", "altitude",
	"avg_latitude", "avg_longitude", "avg_altitude",
	"min_latitude", "max_latitude", "min_longitude", "max_longitude", "min_altitude", "max_altitude",
	"best_rssi", "fix_quality", "hdop", "satellites",
	"first_seen", "last_seen", "best_seen", "last_fix",
}

func writeWiFiLocationCSV(w io.Writer, reports []WiFiLocationReport) error {
	writer := csv.NewWriter(w)
	if err := writer.Write(wifiLocationCSVHeader); err != nil {
		return err
	}
	for _, report := range reports {
		if err := writer.Write(locationCSVRow(report)); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

type kmlRoot struct {
	XMLName  xml.Name    `xml:"kml"`
	Xmlns    string      `xml:"xmlns,attr"`
	Document kmlDocument `xml:"Document"`
}

type kmlDocument struct {
	Name       string         `xml:"name"`
	Placemarks []kmlPlacemark `xml:"Placemark"`
}

type kmlPlacemark struct {
	Name         string        `xml:"name"`
	Description  string        `xml:"description,omitempty"`
	TimeStamp    *kmlTimeStamp `xml:"TimeStamp,omitempty"`
	ExtendedData kmlExtData    `xml:"ExtendedData"`
	Point        kmlPoint      `xml:"Point"`
}

type kmlTimeStamp struct {
	When string `xml:"when"`
}

type kmlExtData struct {
	Data []kmlData `xml:"Data"`
}

type kmlData struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value"`
}

type kmlPoint struct {
	AltitudeMode string `xml:"altitudeMode,omitempty"`
	Coordinates  string `xml:"coordinates"`
}

func kmlCoordinates(lon, lat, alt float64) string {
	return fmt.Sprintf("%s,%s,%s",
		formatLocationFloat(lon, 7),
		formatLocationFloat(lat, 7),
		formatLocationFloat(alt, 4))
}

func writeWiFiLocationKML(w io.Writer, reports []WiFiLocationReport) (int, error) {
	doc := kmlRoot{
		Xmlns: "http://www.opengis.net/kml/2.2",
		Document: kmlDocument{
			Name: "bettercap WiFi access points",
		},
	}

	located := 0
	for _, report := range reports {
		if !report.Located {
			continue
		}
		located++
		name := report.ESSID
		if strings.TrimSpace(name) == "" {
			name = report.BSSID
		} else {
			name = fmt.Sprintf("%s (%s)", name, report.BSSID)
		}
		description := fmt.Sprintf("BSSID: %s\nChannel: %d\nEncryption: %s\nRSSI: %d dBm\nSamples: %d (%d located)\nBest: %.7f, %.7f, %.4f m\nAverage: %.7f, %.7f, %.4f m",
			report.BSSID, report.Channel, report.Encryption, report.RSSIMax,
			report.Samples, report.LocatedSamples,
			report.Latitude, report.Longitude, report.Altitude,
			report.AvgLatitude, report.AvgLongitude, report.AvgAltitude)

		data := []kmlData{
			{Name: "bssid", Value: report.BSSID},
			{Name: "essid", Value: report.ESSID},
			{Name: "vendor", Value: report.Vendor},
			{Name: "encryption", Value: report.Encryption},
			{Name: "channel", Value: strconv.Itoa(report.Channel)},
			{Name: "frequency", Value: strconv.Itoa(report.Frequency)},
			{Name: "rssi_max", Value: strconv.Itoa(int(report.RSSIMax))},
			{Name: "rssi_avg", Value: formatLocationFloat(report.RSSIAvg, 2)},
			{Name: "samples", Value: strconv.Itoa(report.Samples)},
			{Name: "located_samples", Value: strconv.Itoa(report.LocatedSamples)},
			{Name: "nofix_samples", Value: strconv.Itoa(report.NoFixSamples)},
			{Name: "latitude", Value: formatLocationFloat(report.Latitude, 7)},
			{Name: "longitude", Value: formatLocationFloat(report.Longitude, 7)},
			{Name: "altitude", Value: formatLocationFloat(report.Altitude, 4)},
			{Name: "avg_latitude", Value: formatLocationFloat(report.AvgLatitude, 7)},
			{Name: "avg_longitude", Value: formatLocationFloat(report.AvgLongitude, 7)},
			{Name: "avg_altitude", Value: formatLocationFloat(report.AvgAltitude, 4)},
			{Name: "fix_quality", Value: report.FixQuality},
			{Name: "hdop", Value: formatLocationFloat(report.HDOP, 2)},
			{Name: "satellites", Value: strconv.FormatInt(report.Satellites, 10)},
			{Name: "first_seen", Value: formatLocationTime(report.FirstSeen)},
			{Name: "last_seen", Value: formatLocationTime(report.LastSeen)},
			{Name: "best_seen", Value: formatLocationTime(report.BestSeen)},
		}
		placemark := kmlPlacemark{
			Name:         name,
			Description:  description,
			ExtendedData: kmlExtData{Data: data},
			Point: kmlPoint{
				AltitudeMode: "absolute",
				Coordinates:  kmlCoordinates(report.Longitude, report.Latitude, report.Altitude),
			},
		}
		if !report.LastSeen.IsZero() {
			placemark.TimeStamp = &kmlTimeStamp{When: formatLocationTime(report.LastSeen)}
		}
		doc.Document.Placemarks = append(doc.Document.Placemarks, placemark)
	}

	if _, err := io.WriteString(w, xml.Header); err != nil {
		return located, err
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		return located, err
	}
	return located, nil
}

func (mod *WiFiModule) locationReports() []WiFiLocationReport {
	if mod.location == nil {
		return nil
	}
	return mod.location.snapshot()
}

func (mod *WiFiModule) showLocations() error {
	reports := mod.locationReports()
	rows := make([][]string, 0, len(reports))
	for _, report := range reports {
		lat, lon, alt, avg := "-", "-", "-", "-"
		if report.Located {
			lat = formatLocationFloat(report.Latitude, 6)
			lon = formatLocationFloat(report.Longitude, 6)
			alt = formatLocationFloat(report.Altitude, 1)
			avg = fmt.Sprintf("%s,%s", formatLocationFloat(report.AvgLatitude, 6), formatLocationFloat(report.AvgLongitude, 6))
		}
		fix := report.FixQuality
		if fix == "" && report.Samples > 0 && report.LocatedSamples == 0 {
			fix = "nofix"
		}
		rows = append(rows, []string{
			report.BSSID,
			report.ESSID,
			strconv.Itoa(int(report.RSSIMax)),
			strconv.Itoa(report.Channel),
			report.Encryption,
			lat,
			lon,
			alt,
			avg,
			fmt.Sprintf("%d/%d", report.LocatedSamples, report.Samples),
			fix,
		})
	}
	if len(rows) > 0 {
		tui.Table(mod.Session.Events.Stdout, []string{"BSSID", "ESSID", "RSSI", "Ch", "Encryption", "Lat", "Lon", "Alt", "AvgLat,Lon", "Located", "Fix"}, rows)
	}
	return nil
}

func expandLocationPath(path string) (string, error) {
	// Only a leading "~" is a home directory abbreviation. Passing paths with
	// a tilde elsewhere to fs.Expand would replace that literal tilde with the
	// home directory, corrupting valid paths such as Windows 8.3 short names.
	if path == "~" || (len(path) > 1 && path[0] == '~' && os.IsPathSeparator(path[1])) {
		return fs.Expand(path)
	}
	return filepath.Abs(path)
}

func (mod *WiFiModule) exportLocations(format, path string) error {
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "csv" && format != "kml" {
		return fmt.Errorf("unsupported location export format %q (expected csv or kml)", format)
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("location export path cannot be empty")
	}
	path, err := expandLocationPath(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	reports := mod.locationReports()

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch format {
	case "csv":
		if err := writeWiFiLocationCSV(f, reports); err != nil {
			return err
		}
		located := 0
		for _, report := range reports {
			if report.Located {
				located++
			}
		}
		mod.Info("exported %d access points (%d located) to %s", len(reports), located, path)
	case "kml":
		located, err := writeWiFiLocationKML(f, reports)
		if err != nil {
			return err
		}
		mod.Info("exported %d located access points to %s", located, path)
	}
	return nil
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000.0
	rad := func(deg float64) float64 { return deg * math.Pi / 180.0 }
	dLat := rad(lat2 - lat1)
	dLon := rad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadius * math.Asin(math.Sqrt(a))
}

func (mod *WiFiModule) locationsWithin(lat, lon, radius float64) error {
	if math.IsNaN(lat) || lat < -90 || lat > 90 {
		return fmt.Errorf("invalid latitude %v", lat)
	}
	if math.IsNaN(lon) || lon < -180 || lon > 180 {
		return fmt.Errorf("invalid longitude %v", lon)
	}
	if math.IsNaN(radius) || radius <= 0 {
		return fmt.Errorf("radius must be greater than 0")
	}
	type result struct {
		report   WiFiLocationReport
		distance float64
	}
	results := make([]result, 0)
	for _, report := range mod.locationReports() {
		if !report.Located {
			continue
		}
		distance := haversineMeters(lat, lon, report.Latitude, report.Longitude)
		if distance <= radius {
			results = append(results, result{report: report, distance: distance})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].distance != results[j].distance {
			return results[i].distance < results[j].distance
		}
		return results[i].report.BSSID < results[j].report.BSSID
	})
	rows := make([][]string, 0, len(results))
	for _, item := range results {
		report := item.report
		rows = append(rows, []string{
			report.BSSID,
			report.ESSID,
			strconv.Itoa(int(report.BestRSSI)),
			strconv.Itoa(report.Channel),
			report.Encryption,
			formatLocationFloat(report.Latitude, 6),
			formatLocationFloat(report.Longitude, 6),
			formatLocationFloat(item.distance, 1),
		})
	}
	if len(rows) > 0 {
		tui.Table(mod.Session.Events.Stdout, []string{"BSSID", "ESSID", "RSSI", "Ch", "Encryption", "Lat", "Lon", "Distance(m)"}, rows)
	}
	return nil
}

func (mod *WiFiModule) registerLocationHandlers() {
	mod.AddHandler(session.NewModuleHandler("wifi.location.show", "",
		"Show access points with aggregated GPS location data.",
		func(args []string) error {
			return mod.showLocations()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.location.export FORMAT FILE",
		`(?i)^wifi\.location\.export\s+(csv|kml)\s+(.+)$`,
		"Export located access points to a CSV or KML file.",
		func(args []string) error {
			return mod.exportLocations(args[0], args[1])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.location.within LAT LON RADIUS",
		`(?i)^wifi\.location\.within\s+(-?[0-9]+(?:\.[0-9]+)?)\s+(-?[0-9]+(?:\.[0-9]+)?)\s+([0-9]+(?:\.[0-9]+)?)$`,
		"Show located access points within RADIUS meters of LAT LON, sorted by distance.",
		func(args []string) error {
			lat, err := strconv.ParseFloat(args[0], 64)
			if err != nil {
				return err
			}
			lon, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				return err
			}
			radius, err := strconv.ParseFloat(args[2], 64)
			if err != nil {
				return err
			}
			return mod.locationsWithin(lat, lon, radius)
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.location.clear", "",
		"Clear all collected WiFi location observations.",
		func(args []string) error {
			if mod.location != nil {
				mod.location.clear()
			}
			return nil
		}))
}
