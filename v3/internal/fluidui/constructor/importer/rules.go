package importer

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A Constructor rule that follows a table's writes, the db:<table>:changed event,
// becomes a rule of that table's data object. Its conditions on ${event.action}
// say which writes it follows:
//
//	Constructor                                  data file
//	trigger event db:expenses:changed            a rule of expense.data.json
//	condition ${event.action} equals create      on: ["create"]
//	condition ${event.action} notEquals delete   on: ["create", "update"]
//	no condition on ${event.action}              on: ["create", "update", "delete"]
//	other conditions                             conditions, as they are
//	notification.send, log                       actions, as they are
//	record.set, record.refuse, record.create     actions, as they are
//
// A rule that does anything else, such as show an element or call a service, is
// one a view's events start, and stays behind whole with a note, as do rules on
// other triggers: a click, a menu, a form, a schedule or a timer.

// tableWrites is the event a Constructor table sends after each write to it.
var tableWrites = regexp.MustCompile(`^db:(.+):changed$`)

// actionWrite is a condition's side that names the write a rule follows.
const actionWrite = "${event.action}"

// projectRule is a rule as a Constructor project keeps it.
type projectRule struct {
	ID         string               `json:"id"`
	Name       string               `json:"name"`
	Enabled    *bool                `json:"enabled"`
	Trigger    viewdoc.LogicTrigger `json:"trigger"`
	Conditions []json.RawMessage    `json:"conditions"`
	Actions    []json.RawMessage    `json:"actions"`
}

// rules makes rules of the data objects of the project's rules on their writes, and
// notes the rest, its events and its timers.
func (o *Objects) rules(keys map[string]json.RawMessage) []Note {
	var notes []Note
	if raw, ok := keys["rules"]; ok {
		var rules []projectRule
		if err := json.Unmarshal(raw, &rules); err != nil {
			notes = append(notes, Note{Kind: NeedsData, Property: "rules", Reason: "the rules cannot be read: " + err.Error()})
		}
		for _, rule := range rules {
			if note := o.rule(rule); note != nil {
				notes = append(notes, *note)
			}
		}
		notes = append(notes, o.checkRules()...)
	}
	for _, key := range []string{"events", "timers"} {
		raw, ok := keys[key]
		if !ok {
			continue
		}
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			notes = append(notes, Note{Kind: NeedsData, Property: key, Reason: "they cannot be read: " + err.Error()})
			continue
		}
		for _, item := range items {
			name := cmp(text(item["name"]), text(item["id"]))
			if key == "events" {
				notes = append(notes, Note{Kind: InGo, Property: "events " + name, Reason: "a custom event is emitted and listened for in Go, with app.Event.Emit and app.Event.On"})
			} else {
				notes = append(notes, Note{Kind: NeedsData, Property: "timers " + name, Reason: "a timer has no home in data files or views yet: run it in Go with a time.Ticker, and set what it shows through a binding"})
			}
		}
	}
	return notes
}

// rule makes a project's rule a rule of a data object, or says why it stays behind.
func (o *Objects) rule(given projectRule) *Note {
	where := "rules " + cmp(given.Name, given.ID)
	note := func(kind Kind, reason string) *Note { return &Note{Kind: kind, Property: where, Reason: reason} }
	trigger := given.Trigger.Type
	if trigger == "event" {
		var name string
		_ = json.Unmarshal(given.Trigger.Params["name"], &name)
		if match := tableWrites.FindStringSubmatch(name); match != nil {
			return o.writeRule(given, match[1], note)
		}
		return note(InGo, fmt.Sprintf("it follows the event %s, which is emitted and listened for in Go: listen with app.Event.On and do what the rule does there", name))
	}
	switch trigger {
	case "schedule", "timer.tick", "timer.done", "timer.start":
		return note(NeedsData, "a rule on a schedule or a timer has no home in data files or views yet: run it in Go with a time.Ticker")
	case "app.start":
		return note(InGo, "a rule as the application starts is Go: do what it does in main.go before app.Run")
	}
	return note(InGo, fmt.Sprintf("a rule a view's %s starts is an action: name it in the view's events and register it in Go, with view.Bind", cmp(trigger, "event")))
}

// writeRule makes a rule on a table's writes a rule of its data object.
func (o *Objects) writeRule(given projectRule, tableName string, note func(Kind, string) *Note) *Note {
	t := o.tables[strings.ToLower(tableName)]
	if t == nil || t.object == nil {
		return note(NeedsData, fmt.Sprintf("it follows the writes of %s, which did not come across as a data object", tableName))
	}
	if given.Enabled != nil && !*given.Enabled {
		return note(NeedsData, "it is turned off, and a data file's rule is always on: add it to "+t.object.File+dataobject.Extension+" to turn it on")
	}
	on := slices.Clone(dataobject.RuleEvents)
	var conditions []json.RawMessage
	for _, raw := range given.Conditions {
		var condition viewdoc.LogicCondition
		if err := json.Unmarshal(raw, &condition); err != nil {
			return note(NeedsData, "a condition cannot be read: "+err.Error())
		}
		left, right := strings.TrimSpace(condition.Left), strings.TrimSpace(condition.Right)
		if right == actionWrite {
			left, right = right, left
		}
		if left != actionWrite {
			conditions = append(conditions, raw)
			continue
		}
		write := strings.ToLower(right)
		if !slices.Contains(dataobject.RuleEvents, write) {
			return note(NeedsData, fmt.Sprintf("it follows the write %q, and a write is one of %s", right, strings.Join(dataobject.RuleEvents, ", ")))
		}
		switch condition.Type {
		case "equals":
			on = slices.DeleteFunc(on, func(event string) bool { return event != write })
		case "notEquals":
			on = slices.DeleteFunc(on, func(event string) bool { return event == write })
		default:
			conditions = append(conditions, raw)
		}
	}
	if len(on) == 0 {
		return note(NeedsData, "its conditions leave no write for it to follow")
	}
	for _, raw := range given.Actions {
		var action viewdoc.LogicAction
		if err := json.Unmarshal(raw, &action); err != nil {
			return note(NeedsData, "an action cannot be read: "+err.Error())
		}
		if !slices.Contains(datalogic.Actions, action.Type) {
			return note(InGo, fmt.Sprintf("it follows the writes of %s, and %s is something a view or Go does, not a data file: "+
				"a data file's rules can use %s. Do it in Go, after the data-source saves", tableName, action.Type, strings.Join(datalogic.Actions, ", ")))
		}
	}
	rule := dataobject.Rule{ID: cmp(given.ID, fmt.Sprintf("rule-%d", len(t.object.Rules)+1)), Name: given.Name, On: on,
		Conditions: conditions, Actions: given.Actions}
	trial := *t.object
	trial.Rules = append(slices.Clone(t.object.Rules), rule)
	if err := trial.Validate(); err != nil {
		return note(NeedsData, err.Error())
	}
	if _, err := datalogic.Compile(&trial); err != nil {
		return note(NeedsData, err.Error())
	}
	t.object.Rules = trial.Rules
	return &Note{Kind: Converted, Property: "rules " + cmp(given.Name, given.ID),
		Reason: fmt.Sprintf("it is a rule of %s%s on %s", t.object.File, dataobject.Extension, strings.Join(on, ", "))}
}

// checkRules takes back the rules that create a record no object here has, which
// only the objects taken together can say.
func (o *Objects) checkRules() []Note {
	var notes []Note
	for _, t := range o.sorted() {
		var kept []dataobject.Rule
		for _, rule := range t.object.Rules {
			alone := *t.object
			alone.Rules = []dataobject.Rule{rule}
			if err := datalogic.CheckRules(append(o.objects(t), &alone)); err != nil {
				notes = append(notes, Note{Kind: NeedsData, Property: "rules " + cmp(rule.Name, rule.ID), Reason: err.Error()})
				continue
			}
			kept = append(kept, rule)
		}
		t.object.Rules = kept
	}
	return notes
}

// sorted are the tables that became objects, by file.
func (o *Objects) sorted() []*table {
	var out []*table
	for _, t := range o.tables {
		if t.object != nil && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b *table) int { return strings.Compare(a.object.File, b.object.File) })
	return out
}

// objects are the data objects of every table but except.
func (o *Objects) objects(except *table) []*dataobject.Object {
	var out []*dataobject.Object
	for _, t := range o.sorted() {
		if t != except {
			out = append(out, t.object)
		}
	}
	return out
}
