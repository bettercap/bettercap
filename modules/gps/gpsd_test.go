package gps

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/bettercap/bettercap/v2/session"
)

func TestGPSDSatelliteCount(t *testing.T) {
	for _, tc := range []struct {
		name, sky string
		want      int64
	}{
		{"summary", `"nSat":78,"uSat":34`, 34},
		{"no fix", `"nSat":78,"uSat":0,"satellites":[{"used":true}]`, 0},
		{"used flags", `"satellites":[{"used":true},{"used":false}]`, 1},
		{"none used", `"satellites":[{"used":false}]`, 0},
		{"visible count", `"nSat":9`, 9},
		{"legacy list", `"satellites":[{"PRN":1},{"PRN":2}]`, 2},
		{"empty list", `"satellites":[]`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &session.Session{Events: session.NewEventPool(false, false)}
			s.GPS.NumSatellites = 99
			mod := &GPS{SessionModule: session.NewSessionModule("gps", s)}
			stream := `{"class":"VERSION"}
invalid
{"class":"SKY","hdop":1.25,` + tc.sky + `}
{"class":"TPV","mode":7}
{"class":"TPV","mode":3,"time":"2026-01-01T00:00:00Z","lat":43,"lon":12,"alt":42}
`
			var request bytes.Buffer
			conn := struct {
				io.Reader
				io.Writer
			}{strings.NewReader(stream), &request}
			if err := mod.runFromGPSD(conn); err != nil {
				t.Fatal(err)
			}
			if request.String() != "?WATCH={\"enable\":true,\"json\":true};\n" {
				t.Fatalf("unexpected watch request %q", request.String())
			}
			g := s.GPS
			events := s.Events.Sorted()
			if len(events) != 1 || events[0].Tag != "gps.new" || events[0].Data != g {
				t.Fatalf("unexpected events: %+v", events)
			}
			if g.NumSatellites != tc.want || g.HDOP != 1.25 || g.Latitude != 43 || g.Longitude != 12 || g.Altitude != 42 || g.FixQuality != "Mode3D" || g.Updated.IsZero() {
				t.Fatalf("got %+v, want 3D fix and %d satellites", g, tc.want)
			}
		})
	}
}
