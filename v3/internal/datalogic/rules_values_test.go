package datalogic_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// A rule that sets a field to a value given as it is, which the field cannot hold, or
// which its checks would refuse on every write the rule follows, is found when its
// file is read rather than on each write. A rule with conditions may set a refused
// value on purpose, and a value that reads the event is known only when it runs.
func TestARuleSettingAValueItsFieldRefusesIsFound(t *testing.T) {
	fields := `"fields": [{"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "rating", "name": "Rating", "type": "int", "min": 1, "max": 5},
	  {"id": "share", "name": "Share", "type": "float64", "exclusiveMin": 0, "exclusiveMax": 1},
	  {"id": "stage", "name": "Stage", "type": "string", "choices": ["New", "Open", "Closed"]},
	  {"id": "code", "name": "Code", "type": "string", "maxLength": 3},
	  {"id": "due", "name": "Due", "type": "time"}]`
	conditions := `[]`
	compile := func(set string) error {
		file := `{"version": 1, "name": "Ticket", "table": "tickets", ` + fields + `,
		  "rules": [{"id": "r", "on": ["create", "update"], "conditions": ` + conditions + `, "actions": [{"type": "record.set", "params": ` + set + `}]}]}`
		_, err := datalogic.Compile(object(t, "ticket", file))
		return err
	}
	for set, want := range map[string]string{
		`{"field": "rating", "value": 9}`:          "Rating must be 5 or less",
		`{"field": "rating", "value": "0"}`:        "Rating must be 1 or more",
		`{"field": "rating", "value": 2.5}`:        "2.5 is not a whole number",
		`{"field": "share", "value": 1}`:           "Share must be less than 1",
		`{"field": "share", "value": 0}`:           "Share must be more than 0",
		`{"field": "stage", "value": "Clsoed"}`:    `did you mean "Closed"`,
		`{"field": "code", "value": "ABCD"}`:       "Code must be at most 3 characters",
		`{"field": "due", "value": "next sprint"}`: "is not a date",
	} {
		if err := compile(set); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", set, err, want)
		}
	}
	for _, set := range []string{
		`{"field": "rating", "value": 5}`,
		`{"field": "stage", "value": "Closed"}`,
		`{"field": "stage", "value": ""}`,
		`{"field": "code", "value": "ABC"}`,
		`{"field": "stage", "value": "${event.before.stage}"}`,
		`{"field": "code", "value": "${event.code}-extra"}`,
		`{"field": "rating", "expr": "rating + 10"}`,
		`{"field": "due", "value": "2026-12-27"}`,
	} {
		if err := compile(set); err != nil {
			t.Errorf("%s is refused: %v", set, err)
		}
	}

	if err := compile(`{"field": "rating", "value": 9}, "disabled": true`); err != nil {
		t.Errorf("an action that is off runs on no write, so its value refuses none: %v", err)
	}
	conditions = `[{"type": "equals", "left": "${event.stage}", "right": "Closed"}]`
	if err := compile(`{"field": "rating", "value": 9}`); err != nil {
		t.Errorf("a rule with a condition may set a refused value: %v", err)
	}
	if err := compile(`{"field": "rating", "value": "lots"}`); err == nil || !strings.Contains(err.Error(), "is not a number") {
		t.Errorf("a rule with a condition set a number to text: %v", err)
	}
}
