package events_stream

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/session"
)

func newRotationTest(t *testing.T, how string, when string, compress bool) (*EventsStream, string) {
	t.Helper()
	mod := newTestEventsStream(t)
	logFile := filepath.Join(tempDir(t), "events.log")
	mod.Session.Env.Set("events.stream.output", logFile)
	mod.Session.Env.Set("events.stream.output.rotate.how", how)
	mod.Session.Env.Set("events.stream.output.rotate.when", when)
	mod.Session.Env.Set("events.stream.output.rotate.compress", fmt.Sprint(compress))
	// no colons, as Windows doesn't allow them in file names, and the same
	// name for the whole test
	mod.Session.Env.Set("events.stream.output.rotate.format", "2006")
	if err := mod.Configure(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if fp := mod.outputFile.Swap(nil); fp != nil {
			fp.Close()
		}
	})
	return mod, logFile
}

func viewEvent(mod *EventsStream, data string) {
	mod.View(session.Event{Tag: "test.event", Time: time.Now(), Data: data}, false)
}

// readLogs returns what is in the output file and in every rotated log.
func readLogs(t *testing.T, logFile string) (content string, rotated int) {
	t.Helper()
	matches, err := filepath.Glob(logFile + "*")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range matches {
		if strings.HasSuffix(path, ".zip") {
			arc, err := zip.OpenReader(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range arc.File {
				r, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				data, err := io.ReadAll(r)
				if err != nil {
					t.Fatal(err)
				}
				r.Close()
				content += string(data)
			}
			arc.Close()
		} else {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			content += string(data)
		}
	}
	return content, len(matches) - 1
}

// Rotating twice with the same timestamp must not overwrite the first log.
func TestRotationKeepsLogsWithTheSameTimestamp(t *testing.T) {
	for _, compress := range []bool{false, true} {
		t.Run(fmt.Sprintf("compress=%v", compress), func(t *testing.T) {
			// about 100 bytes, so that every event is rotated
			mod, logFile := newRotationTest(t, "size", "0.0001", compress)
			for i := 0; i < 5; i++ {
				viewEvent(mod, fmt.Sprintf("event-%d %s", i, strings.Repeat("x", 100)))
			}

			content, rotated := readLogs(t, logFile)
			if rotated != 5 {
				t.Errorf("expected 5 rotated logs, got %d", rotated)
			}
			for i := 0; i < 5; i++ {
				if n := strings.Count(content, fmt.Sprintf("event-%d ", i)); n != 1 {
					t.Errorf("event %d found %d times", i, n)
				}
			}
		})
	}
}

// The log must be rotated once when a period ends, no matter how many events
// there are in that second or how late the first event is.
func TestRotationByTime(t *testing.T) {
	mod, logFile := newRotationTest(t, "time", "86400", false)

	viewEvent(mod, "first")
	mod.rotation.lastCheck = time.Now().Add(-24 * time.Hour)
	for i := 0; i < 5; i++ {
		viewEvent(mod, "next")
	}

	content, rotated := readLogs(t, logFile)
	if rotated != 1 {
		t.Errorf("expected 1 rotated log, got %d", rotated)
	}
	if n := strings.Count(content, "first") + strings.Count(content, "next"); n != 6 {
		t.Errorf("expected 6 events, got %d", n)
	}
}

func TestRotationPeriodEnded(t *testing.T) {
	at := func(seconds float64) time.Time {
		return time.Unix(0, int64(seconds*float64(time.Second)))
	}

	for _, tt := range []struct {
		period, last, now float64
		ended             bool
	}{
		{10, 1000, 1000, false},
		{10, 1000, 1000.5, false},
		{10, 1000, 1009.9, false},
		{10, 1009.9, 1010, true},
		{10, 1003, 1011, true},
		{10, 1003, 1055, true},
		{10, 1011, 1003, false}, // the clock was moved back
		{0.5, 1000, 1000.4, false},
		{0.5, 1000.4, 1000.6, true},
		{0, 1000, 2000, false},
	} {
		r := rotation{Period: tt.period, lastCheck: at(tt.last)}
		if got := r.periodEnded(at(tt.now)); got != tt.ended {
			t.Errorf("period %v from %v to %v: got %v", tt.period, tt.last, tt.now, got)
		}
	}
}
