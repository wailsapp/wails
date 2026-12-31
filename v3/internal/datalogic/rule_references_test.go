package datalogic_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// ticketWith is a ticket whose one rule is given, written into its data file.
func ticketWith(t *testing.T, rule string) *dataobject.Object {
	t.Helper()
	return object(t, "ticket", `{
	  "version": 1, "name": "Ticket", "table": "tickets",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "title", "name": "Title", "type": "string"},
	    {"id": "stage", "name": "Stage", "type": "string"},
	    {"id": "hours", "name": "Hours", "type": "float64"}
	  ],
	  "computed": [{"id": "days", "name": "Days", "expr": "hours / 8"}],
	  "rules": [`+rule+`]
	}`)
}

// A reference that reads nothing on the writes a rule follows is found when its file
// is read, with what was most likely meant, wherever the rule reads it: in what it
// says, the values it sets or creates and its conditions. Written as it was, it would
// show nothing and the rule would never say why.
func TestARuleReferenceThatReadsNothingIsFoundWithWhatWasMeant(t *testing.T) {
	for _, c := range []struct{ name, rule, want string }{
		{"a field by its name", `{"id": "r", "on": ["create"], "actions": [{"type": "notification.send", "params": {"title": "${event.Title}"}}]}`,
			"${event.Title} reads nothing, because a rule reads a field by its ID: ${event.title}"},
		{"a wrapped value", `{"id": "r", "on": ["create"], "actions": [{"type": "log", "params": {"message": "${event.values.title}"}}]}`,
			"${event.values.title} reads nothing: did you mean ${event.title}?"},
		{"a misspelling", `{"id": "r", "on": ["update"], "actions": [{"type": "record.refuse", "params": {"message": "Was ${event.before.stgae}"}}]}`,
			"${event.before.stgae} reads nothing: did you mean ${event.before.stage}?"},
		{"before on a create", `{"id": "r", "on": ["create"], "conditions": [{"type": "equals", "left": "${event.before.stage}", "right": "Open"}], "actions": [{"type": "log", "params": {"message": "x"}}]}`,
			"${event.before.stage} reads the record as it was before an update or a delete, and the rule follows only creates"},
		{"a computed value by its name", `{"id": "r", "on": ["create"], "actions": [{"type": "record.set", "params": {"field": "stage", "value": "${event.Days} days"}}]}`,
			"${event.Days} reads nothing, because a rule reads a computed value by its ID: ${event.days}"},
		{"nothing near", `{"id": "r", "on": ["create"], "actions": [{"type": "record.create", "params": {"object": "ticket", "values": {"title": "${event.customer}"}}}]}`,
			"${event.customer} reads nothing: Ticket has no field customer. It has id, title, stage, hours"},
		{"past a value of its own", `{"id": "r", "on": ["create"], "actions": [{"type": "notification.send", "params": {"body": "${event.stage.name}"}}]}`,
			"${event.stage.name} reads nothing: Stage is a value of its own, not a reference to a record, so it has no name. Read ${event.stage}, or make Stage a reference"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := datalogic.Compile(ticketWith(t, c.rule))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Compile says %v, want %q", err, c.want)
			}
		})
	}
}

// What a rule may read compiles: its fields by ID, the record as it was on an update
// or a delete, the write and the object. What follows a field is read only through a
// reference, as TestARuleReadsThroughAReferenceByTheFieldsItPointsAt reads.
func TestWhatARuleMayReadCompiles(t *testing.T) {
	rule := `{"id": "r", "on": ["create", "update"],
	  "conditions": [{"type": "notEquals", "left": "${event.before.stage}", "right": "${event.stage}"}],
	  "actions": [
	    {"type": "notification.send", "params": {"title": "${event.title} ${event.action}", "body": "${event.object}: ${event.hours} hours, ${event.stage}"}},
	    {"type": "record.set", "params": {"field": "stage", "value": "${event.before.stage}"}}
	  ]}`
	if _, err := datalogic.Compile(ticketWith(t, rule)); err != nil {
		t.Fatal(err)
	}
}

// A condition in a shape it does not have is found when its file is read: written
// with params, as an action is, it would read nothing and its rule would never run.
func TestAConditionInTheWrongShapeSaysHowToWriteIt(t *testing.T) {
	for _, c := range []struct{ name, condition, want string }{
		{"params", `{"type": "equals", "params": {"left": "${event.stage}", "right": "Done"}}`,
			`a condition takes left and right beside type, not in params: {"type": "equals", "left": "${event.stage}", "right": "Done"}`},
		{"another key", `{"type": "equals", "left": "${event.stage}", "value": "Done"}`, "a condition has type, left and right, and not value"},
		{"a misspelt test", `{"type": "notequal", "left": "${event.stage}", "right": "Done"}`, `"notequal" is not a test a condition makes: did you mean notEquals?`},
		{"no test", `{"left": "${event.stage}", "right": "Done"}`, "say what the condition tests: equals, notEquals, contains, truthy, platform"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rule := `{"id": "r", "on": ["update"], "conditions": [` + c.condition + `], "actions": [{"type": "log", "params": {"message": "x"}}]}`
			_, err := datalogic.Compile(ticketWith(t, rule))
			if err == nil || !strings.Contains(err.Error(), "condition 1: "+c.want) {
				t.Fatalf("Compile says %v, want %q", err, c.want)
			}
		})
	}
}
