package events_stream

import (
	"testing"
	"time"
)

func startTestEventsStream(t *testing.T) *EventsStream {
	t.Helper()
	mod := newTestEventsStream(t)
	mod.Session.EventsIgnoreList.Add("sys.")
	mod.Session.EventsIgnoreList.Add("test.")
	if err := mod.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mod.Stop() })
	return mod
}

func TestWaitForEvent(t *testing.T) {
	mod := startTestEventsStream(t)

	time.AfterFunc(100*time.Millisecond, func() { mod.Session.Events.Add("test.event", nil) })
	if err := mod.startWaitingFor("test.event", 5); err != nil {
		t.Fatal(err)
	}
}

func TestWaitForEventTimeout(t *testing.T) {
	mod := startTestEventsStream(t)

	if err := mod.startWaitingFor("test.event", 1); err == nil {
		t.Fatal("expected a timeout")
	}

	// the event of the wait that timed out must not block the stream
	mod.Session.Events.Add("test.event", nil)
	time.AfterFunc(100*time.Millisecond, func() { mod.Session.Events.Add("test.other", nil) })
	if err := mod.startWaitingFor("test.other", 5); err != nil {
		t.Fatal(err)
	}
}

// The timeout of a wait that got its event must not end the next one.
func TestWaitForEventAfterEarlierTimeout(t *testing.T) {
	mod := startTestEventsStream(t)

	time.AfterFunc(100*time.Millisecond, func() { mod.Session.Events.Add("test.first", nil) })
	if err := mod.startWaitingFor("test.first", 1); err != nil {
		t.Fatal(err)
	}

	time.AfterFunc(1500*time.Millisecond, func() { mod.Session.Events.Add("test.second", nil) })
	if err := mod.startWaitingFor("test.second", 0); err != nil {
		t.Fatal(err)
	}
}
