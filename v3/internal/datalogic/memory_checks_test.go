package datalogic_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// memberWithRulesFile is the members slice's data file, with a rule that reads a default and
// one that sets a value the checks then refuse.
const memberWithRulesFile = `{"version": 1, "name": "Member", "table": "member", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "name", "name": "Name", "type": "string", "required": true, "maxLength": 40},
	{"id": "email", "name": "Email", "type": "string", "unique": true},
	{"id": "level", "name": "Level", "type": "string", "choices": ["Junior", "Adult", "Senior"], "default": "Adult"},
	{"id": "visits", "name": "Visits", "type": "int", "default": "0", "min": 0},
	{"id": "joined", "name": "Joined", "type": "time", "default": "today"},
	{"id": "seen", "name": "Seen", "type": "time", "label": "Last seen", "onUpdate": "now"},
	{"id": "note", "name": "Note", "type": "string"}
], "rules": [
	{"id": "welcome", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.level}", "right": "Adult"}],
	 "actions": [{"type": "record.set", "params": {"field": "note", "value": "New adult"}}]},
	{"id": "penalty", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.name}", "right": "Mallory"}],
	 "actions": [{"type": "record.set", "params": {"field": "visits", "value": -1}}]}
], "samples": [{"name": "Ada", "email": "ada@example.com", "level": "Senior", "visits": 12, "joined": "2024-03-01"}], "seed": true}`

// Preview's records are saved in the order an application's are: a new record takes
// its defaults, the rules read and change it, and then the fields' checks judge what
// the rules made of it, unique included. Before, Preview ran the rules alone.
func TestMemorySavesAsADataSourceDoes(t *testing.T) {
	memory, err := datalogic.NewMemory(object(t, "member", memberWithRulesFile))
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().Format(time.DateOnly)
	stored, _, err := memory.Save("member", map[string]any{"name": "Linus", "email": "linus@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if stored["level"] != "Adult" || stored["joined"] != today || stored["note"] != "New adult" {
		t.Fatalf("a new member is stored as %v: the defaults first, then the rule that reads one", stored)
	}
	if _, found := stored["seen"]; found && stored["seen"] != nil {
		t.Fatalf("a create was stamped: %v", stored["seen"])
	}

	refused := func(record map[string]any, want string) {
		t.Helper()
		before := len(memory.Rows("member"))
		_, _, err := memory.Save("member", record)
		var refusal *datalogic.Refusal
		if !errors.As(err, &refusal) || refusal.Error() != want {
			t.Fatalf("saving %v gave %v, want the refusal %q", record, err, want)
		}
		if got := len(memory.Rows("member")); got != before {
			t.Fatalf("a refused save left %d members, not %d", got, before)
		}
	}
	refused(map[string]any{"name": "Grace", "email": "ada@example.com"}, "Email must be unique; that value is already in use")
	refused(map[string]any{"name": "Grace", "visits": -2.0}, "Visits must be 0 or more")
	refused(map[string]any{"name": "Mallory"}, "Visits must be 0 or more")
	refused(map[string]any{"name": ""}, "Name is required")
	refused(map[string]any{"name": "Grace", "level": "Child"}, "Level must be one of Junior, Adult or Senior")

	// An update keeps its own unique value, and is stamped.
	stored["visits"] = 4.0
	updated, _, err := memory.Save("member", stored)
	if err != nil {
		t.Fatal(err)
	}
	if updated["visits"] != 4.0 || updated["seen"] == nil || updated["seen"] == "" {
		t.Fatalf("the update is stored as %v", updated)
	}
}
