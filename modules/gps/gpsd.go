package gps

import (
	"bufio"
	"encoding/json"
	"io"
	"time"
)

// GPSD may report satellite counts without a detailed sky view.
type gpsdReport struct {
	Class         string
	Mode          int
	Time          time.Time
	Lat, Lon, Alt float64
	HDOP          float64
	Used          *int64 `json:"uSat"`
	Seen          *int64 `json:"nSat"`
	Satellites    []struct {
		Used *bool
	}
}

func (r gpsdReport) satelliteCount() int64 {
	if r.Used != nil {
		return *r.Used
	}
	var used int64
	hasUsage := false
	for _, sat := range r.Satellites {
		if sat.Used != nil {
			hasUsage = true
			if *sat.Used {
				used++
			}
		}
	}
	if hasUsage {
		return used
	}
	// Older receivers may only provide visibility information.
	if r.Seen != nil {
		return *r.Seen
	}
	return int64(len(r.Satellites))
}

func (mod *GPS) runFromGPSD(conn io.ReadWriter) error {
	if _, err := io.WriteString(conn, "?WATCH={\"enable\":true,\"json\":true};\n"); err != nil {
		return err
	}
	lines := bufio.NewScanner(conn)
	for lines.Scan() {
		var report gpsdReport
		if err := json.Unmarshal(lines.Bytes(), &report); err != nil {
			mod.Debug("ignoring malformed GPSD report: %s", err)
			continue
		}
		gps := &mod.Session.GPS
		switch report.Class {
		case "SKY":
			gps.NumSatellites = report.satelliteCount()
			gps.HDOP = report.HDOP
		case "TPV":
			if report.Mode < 0 || report.Mode >= len(ModeInfo) {
				continue
			}
			gps.Updated = report.Time
			gps.Latitude = report.Lat
			gps.Longitude = report.Lon
			gps.FixQuality = ModeInfo[report.Mode]
			gps.Altitude = report.Alt
			mod.Session.Events.Add("gps.new", *gps)
		}
	}
	return lines.Err()
}
