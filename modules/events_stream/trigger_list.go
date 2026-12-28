package events_stream

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/bettercap/bettercap/v2/session"

	"github.com/antchfx/jsonquery"
	"github.com/evilsocket/islazy/str"
	"github.com/evilsocket/islazy/tui"
)

var reQueryCapture = regexp.MustCompile(`{{([^}]+)}}`)

type Trigger struct {
	ID     string
	For    string
	Action string
}

// TriggerResult holds the commands to run for a trigger, or the error met while
// resolving their {{EXPR}} placeholders.
type TriggerResult struct {
	ID       string
	Commands string
	Err      error
}

type TriggerList struct {
	sync.Mutex
	// in the order they were added
	triggers []Trigger
}

func NewTriggerList() *TriggerList {
	return &TriggerList{}
}

func (l *TriggerList) Add(tag string, command string) (error, string) {
	l.Lock()
	defer l.Unlock()

	idNum := 0
	command = str.Trim(command)

	for _, t := range l.triggers {
		if t.For == tag {
			if t.Action == command {
				return fmt.Errorf("duplicate: trigger '%s' found for action '%s'", tui.Bold(t.ID), command), ""
			}
			idNum++
		}
	}

	// a deleted trigger leaves a gap, so the count alone can match an ID in use
	id := fmt.Sprintf("%s-%d", tag, idNum)
	for l.indexOf(id) != -1 {
		idNum++
		id = fmt.Sprintf("%s-%d", tag, idNum)
	}

	l.triggers = append(l.triggers, Trigger{
		ID:     id,
		For:    tag,
		Action: command,
	})

	return nil, id
}

func (l *TriggerList) indexOf(id string) int {
	return slices.IndexFunc(l.triggers, func(t Trigger) bool { return t.ID == id })
}

func (l *TriggerList) Clear() {
	l.Lock()
	defer l.Unlock()
	l.triggers = nil
}

func (l *TriggerList) Del(id string) (err error) {
	l.Lock()
	defer l.Unlock()
	if i := l.indexOf(id); i != -1 {
		l.triggers = slices.Delete(l.triggers, i, i+1)
	} else {
		err = fmt.Errorf("trigger '%s' not found", tui.Bold(id))
	}
	return err
}

func (l *TriggerList) Each(cb func(id string, t Trigger)) {
	l.Lock()
	defer l.Unlock()
	for _, t := range l.triggers {
		cb(t.ID, t)
	}
}

func (l *TriggerList) Completer(prefix string) []string {
	ids := []string{}
	l.Each(func(id string, t Trigger) {
		if prefix == "" || strings.HasPrefix(id, prefix) {
			ids = append(ids, id)
		}
	})
	return ids
}

// Dispatch resolves every trigger registered for the event, in the order they
// were added.
func (l *TriggerList) Dispatch(e session.Event) (results []TriggerResult) {
	l.Lock()
	defer l.Unlock()

	for _, t := range l.triggers {
		if e.Tag == t.For {
			cmds, err := t.resolve(e)
			results = append(results, TriggerResult{ID: t.ID, Commands: cmds, Err: err})
		}
	}

	return
}

func (t Trigger) resolve(e session.Event) (cmd string, err error) {
	// this is ugly but it's also the only way to allow
	// the user to do this easily - since each event Data
	// field is an interface and type casting is not possible
	// via golang default text/template system, we transform
	// the field to JSON, parse it again and then allow the
	// user to access it in the command via JSON-Query, example:
	//
	// events.on wifi.client.new "wifi.deauth {{Client/mac}}"
	cmd = t.Action
	buf := ([]byte)(nil)
	doc := (*jsonquery.Node)(nil)
	// parse each {EXPR}
	for _, m := range reQueryCapture.FindAllString(t.Action, -1) {
		// parse the event Data field as a JSON objects once
		if doc == nil {
			if buf, err = json.Marshal(e.Data); err != nil {
				err = fmt.Errorf("error while encoding event for trigger %s: %v", tui.Bold(t.ID), err)
				return
			} else if doc, err = jsonquery.Parse(strings.NewReader(string(buf))); err != nil {
				err = fmt.Errorf("error while parsing event for trigger %s: %v", tui.Bold(t.ID), err)
				return
			}
		}
		// {EXPR} -> EXPR
		expr := strings.ReplaceAll(strings.Trim(m, "{}"), `\`, "/")
		if !strings.HasPrefix(expr, "/") {
			expr = "/" + expr
		}
		// use EXPR as a JSON query
		if node, queryErr := jsonquery.Query(doc, expr); queryErr != nil {
			err = fmt.Errorf("error while parsing expression for trigger %s: %v", tui.Bold(t.ID), queryErr)
			return
		} else if node != nil {
			cmd = strings.Replace(cmd, m, node.InnerText(), -1)
		} else {
			err = fmt.Errorf(
				"error while parsing expression for trigger %s: '%s' doesn't resolve any object",
				tui.Bold(t.ID),
				expr,
			)
			return
		}
	}

	return
}
