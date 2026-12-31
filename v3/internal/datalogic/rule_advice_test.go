package datalogic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A task whose finishing creates a history record, which requires what the rule
// leaves out.
const finishingFile = `{
  "version": 1, "name": "Task", "table": "tasks",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "title", "name": "Title", "type": "string"},
    {"id": "done", "name": "Done", "type": "bool"}
  ],
  "rules": [{"id": "finished", "name": "Finished", "on": ["update"],
    "conditions": [{"type": "truthy", "left": "${event.done}"}],
    "actions": [{"type": "record.create", "params": {"object": "history", "values": {"note": "Finished"}}}]}]
}`

const historyFile = `{
  "version": 1, "name": "History", "table": "history",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "note", "name": "Note", "type": "string", "required": true},
    {"id": "task", "name": "Task", "type": "int", "required": true},
    {"id": "title", "name": "Title", "type": "string", "required": true},
    {"id": "on", "name": "On", "type": "time", "required": true},
    {"id": "kind", "name": "Kind", "type": "string", "required": true, "choices": ["Finished", "Reopened"]},
    {"id": "by", "name": "By", "type": "string", "required": true},
    {"id": "stamped", "name": "Stamped", "type": "time", "required": true, "default": "now"},
    {"id": "seen", "name": "Seen", "type": "bool", "required": true}
  ],
  "rules": [{"id": "seen", "on": ["create"], "actions": [{"type": "record.set", "params": {"field": "seen", "value": false}}]}]
}`

// A rule that creates a record without a field its object requires is told so, with
// a value the record it follows has: the field of the same name, the record's own ID
// for a field named after its object, the moment for a time, the first choice. A
// field nothing it reads would do is told to have a value or a default, and a field
// with a default, or one the created record's own rules set, is not mentioned.
func TestACreateLeavingOutWhatItsObjectRequiresIsAdvisedAValueItHas(t *testing.T) {
	task, history := object(t, "task", finishingFile), object(t, "history", historyFile)
	advice := datalogic.AdviseRules([]*dataobject.Object{task, history})
	got := map[string]string{}
	for _, a := range advice {
		if a.Object != "task" || a.Rule != "finished" || a.Action != 0 || a.Creates != "history" {
			t.Fatalf("advice %+v is not about the task's rule's create", a)
		}
		got[a.Field] = a.Value
	}
	want := map[string]string{"task": "${event.id}", "title": "${event.title}", "on": "${now.date}", "kind": "Finished", "by": ""}
	if len(got) != len(want) {
		t.Fatalf("advised on %v, want %v", got, want)
	}
	for field, value := range want {
		if have, ok := got[field]; !ok || have != value {
			t.Errorf("advised %s gets %q, want %q", field, have, value)
		}
	}
	for _, a := range advice {
		if a.Field == "by" && !strings.Contains(a.Message, "Give it a value, or a default in history.data.json") {
			t.Errorf("the advice on By says %q", a.Message)
		}
		if a.Field == "task" && a.Message != "Rule Finished creates a History without Task, which it requires, so every write the rule follows would be undone. Give it ${event.id}." {
			t.Errorf("the advice on Task says %q", a.Message)
		}
	}
}

// What the advice says is so: a write its rule follows is undone, and given what it
// advises, the write lands with the record it creates.
func TestTheAdviceIsWhatTheWriteNeeds(t *testing.T) {
	task := object(t, "task", finishingFile)
	history := object(t, "history", historyFile)
	memory := newMemory(t, task, history)
	stored, _, err := memory.Save("task", map[string]any{"title": "Send invites"})
	if err != nil {
		t.Fatal(err)
	}
	stored["done"] = true
	_, _, err = memory.Save("task", stored)
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) {
		t.Fatalf("finishing the task says %v, want it undone", err)
	}

	values := `{"note": "Finished", "by": "Ada"`
	for _, a := range datalogic.AdviseRules([]*dataobject.Object{task, history}) {
		if a.Value != "" {
			values += `, "` + a.Field + `": "` + a.Value + `"`
		}
	}
	values += "}"
	mended := object(t, "task", strings.Replace(finishingFile, `{"note": "Finished"}`, values, 1))
	if advice := datalogic.AdviseRules([]*dataobject.Object{mended, history}); len(advice) != 0 {
		t.Fatalf("the mended rule is still advised %+v", advice)
	}
	memory = newMemory(t, mended, history)
	stored, _, err = memory.Save("task", map[string]any{"title": "Send invites"})
	if err != nil {
		t.Fatal(err)
	}
	stored["done"] = true
	if _, _, err := memory.Save("task", stored); err != nil {
		t.Fatalf("finishing the task with the advised values says %v", err)
	}
	rows := memory.Rows("history")
	if len(rows) != 1 || rows[0]["task"] != 1.0 || rows[0]["title"] != "Send invites" || rows[0]["kind"] != "Finished" {
		t.Fatalf("the history is %v", rows)
	}
}
