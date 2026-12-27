package datalogic_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func object(t testing.TB, file, content string) *dataobject.Object {
	t.Helper()
	parsed, err := dataobject.Parse(file, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.Validate(); err != nil {
		t.Fatal(err)
	}
	return parsed
}

// An order and the audit records its rules write: a rule may set a field before the
// write and create a record of another object after it.
const orderFile = `{
  "version": 1, "name": "Order", "table": "orders",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "customer", "name": "Customer", "type": "string"},
    {"id": "qty", "name": "Qty", "type": "int"},
    {"id": "price", "name": "Price", "type": "float64"},
    {"id": "total", "name": "Total", "type": "float64"},
    {"id": "stage", "name": "Stage", "type": "string"},
    {"id": "paid", "name": "Paid", "type": "bool"}
  ],
  "rules": [
    {"id": "new", "name": "A new order", "on": ["create"],
     "actions": [
       {"type": "record.set", "params": {"field": "stage", "value": "New"}},
       {"type": "record.set", "params": {"field": "total", "expr": "qty * price"}},
       {"type": "record.create", "params": {"object": "audit", "values": {"order": "${event.id}", "note": "Order ${event.id} for ${event.customer}"}}},
       {"type": "log", "params": {"message": "order ${event.id} is ${event.stage}"}}
     ]},
    {"id": "big", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.stage}", "right": "New"}],
     "actions": [{"type": "notification.send", "params": {"title": "Order", "body": "${event.customer} owes ${event.total}"}}]},
    {"id": "moved", "on": ["update"], "conditions": [{"type": "notEquals", "left": "${event.before.stage}", "right": "${event.stage}"}],
     "actions": [{"type": "log", "params": {"message": "moved from ${event.before.stage} to ${event.stage}"}}]},
    {"id": "closed", "on": ["update", "delete"], "conditions": [{"type": "equals", "left": "${event.before.stage}", "right": "Closed"}],
     "actions": [{"type": "record.refuse", "params": {"message": "Order ${event.id} is closed.", "field": "stage"}}]},
    {"id": "off", "on": ["update"],
     "actions": [{"type": "log", "disabled": true, "params": {"message": "never"}}]}
  ]
}`

const auditFile = `{
  "version": 1, "name": "Audit", "table": "audit",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "order", "name": "Order", "type": "int"},
    {"id": "note", "name": "Note", "type": "string"}
  ],
  "rules": [
    {"id": "noted", "on": ["create"], "actions": [{"type": "log", "params": {"message": "audit: ${event.note}"}}]}
  ]
}`

func orders(t *testing.T) *datalogic.Memory {
	t.Helper()
	memory, err := datalogic.NewMemory(object(t, "order", orderFile), object(t, "audit", auditFile))
	if err != nil {
		t.Fatal(err)
	}
	return memory
}

func logged(effects datalogic.Effects) []string {
	var lines []string
	for _, line := range effects.Logs {
		lines = append(lines, line.Message)
	}
	return lines
}

// A create runs its rules in order: the sets before the write, so the record is
// stored with them, and what follows it on the record as stored, with its ID. The
// audit record's own rules run after every action of the write that created it.
func TestARuleSetsBeforeTheWriteAndCreatesAfterIt(t *testing.T) {
	memory := orders(t)
	stored, effects, err := memory.Save("order", map[string]any{"customer": "Ada", "qty": 3.0, "price": 2.5})
	if err != nil {
		t.Fatal(err)
	}
	if stored["id"] != 1.0 || stored["stage"] != "New" || stored["total"] != 7.5 {
		t.Fatalf("the order was stored as %v", stored)
	}
	if got := memory.Rows("order"); len(got) != 1 || got[0]["stage"] != "New" {
		t.Fatalf("the orders are %v", got)
	}
	audits := memory.Rows("audit")
	if len(audits) != 1 || audits[0]["order"] != 1.0 || audits[0]["note"] != "Order 1 for Ada" {
		t.Fatalf("the audit records are %v", audits)
	}
	if want := []string{"order 1 is New", "audit: Order 1 for Ada"}; !slices.Equal(logged(effects), want) {
		t.Fatalf("the rules logged %q, want %q", logged(effects), want)
	}
	if len(effects.Notices) != 1 || effects.Notices[0].Body != "Ada owes 7.5" {
		t.Fatalf("the notices are %v: the second rule sees what the first set", effects.Notices)
	}
	if len(effects.Problems) != 0 {
		t.Fatal(effects.Problems)
	}
}

// On an update a rule reads the record as it was, and a refusal stores nothing and
// runs nothing after it.
func TestAnUpdateSeesTheRecordAsItWasAndCanBeRefused(t *testing.T) {
	memory := orders(t)
	stored, _, err := memory.Save("order", map[string]any{"customer": "Ada", "qty": 1.0, "price": 4.0})
	if err != nil {
		t.Fatal(err)
	}
	stored["stage"] = "Closed"
	_, effects, err := memory.Save("order", stored)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"moved from New to Closed"}; !slices.Equal(logged(effects), want) {
		t.Fatalf("the update logged %q, want %q", logged(effects), want)
	}
	stored["stage"] = "Open"
	_, effects, err = memory.Save("order", stored)
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Message != "Order 1 is closed." || refusal.Field != "stage" || refusal.Rule != "closed" {
		t.Fatalf("reopening a closed order gave %v (%#v)", err, refusal)
	}
	if len(effects.Logs) != 0 || memory.Rows("order")[0]["stage"] != "Closed" {
		t.Fatalf("a refused update still did something: %v, %v", effects, memory.Rows("order"))
	}
	if _, err := memory.Delete("order", 1.0); !errors.As(err, &refusal) {
		t.Fatalf("deleting a closed order gave %v", err)
	}
	if len(memory.Rows("order")) != 1 {
		t.Fatal("a refused delete removed the order")
	}
}

// Rules that create records of their own object stop MaxRuleDepth deep, and say so.
// The write and every record of the chain land together, so a chain that had to stop
// stores nothing.
func TestRulesCreatingRecordsStopDeepAndStoreNothing(t *testing.T) {
	counter := object(t, "counter", `{
	  "version": 1, "name": "Counter", "table": "counter",
	  "fields": [{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "n", "name": "N", "type": "int"}],
	  "rules": [{"id": "again", "on": ["create"], "actions": [{"type": "record.create", "params": {"object": "counter", "values": {"n": "${event.id}"}}}]}]
	}`)
	memory, err := datalogic.NewMemory(counter)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = memory.Save("counter", map[string]any{"n": 0.0})
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) {
		t.Fatalf("a chain without end gave %v, want it unlanded", err)
	}
	if len(unlanded.Problems) != 1 || !strings.Contains(unlanded.Problems[0].Error(), "8 deep") {
		t.Fatalf("the stopped chain said %v", unlanded.Problems)
	}
	if got := len(memory.Rows("counter")); got != 0 {
		t.Fatalf("the stopped chain left %d records, want none", got)
	}
}

// What a rule cannot do is found when its file is read, all of it together.
func TestABadRuleIsFoundWhenItsFileIsRead(t *testing.T) {
	rules := map[string]string{
		`{"type": "window.open"}`: `"window.open" cannot run on a write`,
		`{"type": "record.set", "params": {"field": "id", "value": 1}}`:               "is the key",
		`{"type": "record.set", "params": {"field": "nope", "value": 1}}`:             `"nope" is not a field`,
		`{"type": "record.set", "params": {"field": "qty"}}`:                          "either a value or an expr",
		`{"type": "record.set", "params": {"field": "qty", "value": 1, "expr": "2"}}`: "either a value or an expr",
		`{"type": "record.set", "params": {"field": "qty", "expr": "colour * 2"}}`:    "reads the record's fields and computed values by ID",
		`{"type": "record.refuse", "params": {}}`:                                     "needs the message",
		`{"type": "record.create", "params": {}}`:                                     "which object",
		`{"type": "log"}`: "the message to log",
		`{"type": "notification.send", "params": {}}`:                            "a title or a body",
		`{"type": "log", "params": {"message": "x"}, "then": [{"type": "log"}]}`: "does not branch",
	}
	for action, want := range rules {
		file := `{"version": 1, "name": "Thing", "table": "thing",
		  "fields": [{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "qty", "name": "Qty", "type": "int"}],
		  "rules": [{"id": "r", "on": ["update"], "actions": [` + action + `]}]}`
		_, err := datalogic.Compile(object(t, "thing", file))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", action, err, want)
		}
	}
	onDelete := `{"version": 1, "name": "Thing", "table": "thing",
	  "fields": [{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "qty", "name": "Qty", "type": "int"}],
	  "rules": [{"id": "r", "on": ["delete"], "actions": [{"type": "record.set", "params": {"field": "qty", "value": 1}}]}]}`
	if _, err := datalogic.Compile(object(t, "thing", onDelete)); err == nil || !strings.Contains(err.Error(), "a delete has no record") {
		t.Errorf("a set on a delete gave %v", err)
	}
}

// A record created of an object that is not there, or with a field it does not have,
// is found with the project's files together.
func TestARuleCreatingWhatIsNotThereIsFound(t *testing.T) {
	order := object(t, "order", orderFile)
	if err := datalogic.CheckRules([]*dataobject.Object{order}); err == nil || !strings.Contains(err.Error(), "no data file audit.data.json") {
		t.Fatalf("a missing object gave %v", err)
	}
	wrong := object(t, "audit", strings.Replace(auditFile, `"id": "note", "name": "Note"`, `"id": "remark", "name": "Remark"`, 1))
	if err := datalogic.CheckRules([]*dataobject.Object{order, wrong}); err == nil || !strings.Contains(err.Error(), `"note" is not a field of Audit`) {
		t.Fatalf("a missing field gave %v", err)
	}
	if err := datalogic.CheckRules([]*dataobject.Object{order, object(t, "audit", auditFile)}); err != nil {
		t.Fatal(err)
	}
}

// A rule's value becomes what its field holds, or says why it cannot.
func TestAValueIsConvertedToItsField(t *testing.T) {
	cases := []struct {
		kind  string
		value any
		want  any
		fails string
	}{
		{"int", "12", 12.0, ""},
		{"int", 2.5, nil, "not a whole number"},
		{"float64", "x", nil, "not a number"},
		{"float64", "", nil, ""},
		{"bool", "Yes", true, ""},
		{"bool", "maybe", nil, "not yes or no"},
		{"string", 30.5, "30.5", ""},
		{"time", "2026-12-27", "2026-12-27", ""},
		{"time", "soon", nil, "not a date"},
		{"[]string", "a, b", []any{"a", "b"}, ""},
	}
	for _, c := range cases {
		got, err := datalogic.Convert(dataobject.Field{ID: "f", Name: "F", Type: c.kind}, c.value)
		if c.fails != "" {
			if err == nil || !strings.Contains(err.Error(), c.fails) {
				t.Errorf("%s %v: got %v, %v, want %q", c.kind, c.value, got, err, c.fails)
			}
			continue
		}
		if err != nil || !equal(got, c.want) {
			t.Errorf("%s %v: got %#v, %v, want %#v", c.kind, c.value, got, err, c.want)
		}
	}
}

func equal(a, b any) bool {
	if list, ok := a.([]any); ok {
		other, _ := b.([]any)
		return slices.Equal(list, other)
	}
	return a == b
}
