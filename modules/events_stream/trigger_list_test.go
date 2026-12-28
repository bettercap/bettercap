package events_stream

import (
	"testing"

	"github.com/bettercap/bettercap/v2/session"
)

func TestTriggerListAddAfterDelete(t *testing.T) {
	l := NewTriggerList()
	for _, cmd := range []string{"first", "second"} {
		if err, _ := l.Add("endpoint.new", cmd); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Del("endpoint.new-0"); err != nil {
		t.Fatal(err)
	}
	err, id := l.Add("endpoint.new", "third")
	if err != nil {
		t.Fatal(err)
	}

	actions := map[string]string{}
	l.Each(func(id string, trigger Trigger) {
		actions[id] = trigger.Action
	})
	if len(actions) != 2 || actions["endpoint.new-1"] != "second" || actions[id] != "third" {
		t.Fatalf("expected the second and third triggers, got %v", actions)
	}
}

func TestTriggerListDispatchesAllInOrder(t *testing.T) {
	l := NewTriggerList()
	for _, cmd := range []string{"first {{name}}", "broken {{missing}}", "third"} {
		if err, _ := l.Add("endpoint.new", cmd); err != nil {
			t.Fatal(err)
		}
	}
	if err, _ := l.Add("endpoint.lost", "other"); err != nil {
		t.Fatal(err)
	}

	results := l.Dispatch(session.NewEvent("endpoint.new", map[string]string{"name": "printer"}))
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3: %v", len(results), results)
	}
	if results[0].Err != nil || results[0].Commands != "first printer" {
		t.Errorf("unexpected first result: %v", results[0])
	}
	if results[1].Err == nil {
		t.Error("expected an error for the unresolved expression")
	}
	if results[2].Err != nil || results[2].Commands != "third" {
		t.Errorf("unexpected third result: %v", results[2])
	}
}

func TestTriggerListClear(t *testing.T) {
	l := NewTriggerList()
	if err, _ := l.Add("endpoint.new", "first"); err != nil {
		t.Fatal(err)
	}
	if err, _ := l.Add("endpoint.lost", "second"); err != nil {
		t.Fatal(err)
	}
	l.Clear()
	if results := l.Dispatch(session.NewEvent("endpoint.new", nil)); len(results) != 0 {
		t.Fatalf("expected no triggers after Clear, got %v", results)
	}
	err, id := l.Add("endpoint.new", "third")
	if err != nil {
		t.Fatal(err)
	}
	if id != "endpoint.new-0" {
		t.Fatalf("expected ID endpoint.new-0 after Clear, got %q", id)
	}
}

func TestEventsStreamClearTriggersCommand(t *testing.T) {
	mod := newTestEventsStream(t)
	if err, _ := mod.triggerList.Add("endpoint.new", "first"); err != nil {
		t.Fatal(err)
	}
	if err := mod.clearTrigger(""); err != nil {
		t.Fatal(err)
	}
	count := 0
	mod.triggerList.Each(func(string, Trigger) { count++ })
	if count != 0 {
		t.Fatalf("clearTrigger(\"\") left %d triggers", count)
	}
}
