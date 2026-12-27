package datasource_test

import (
	"fmt"
	"strings"
	"testing"
)

// A ticket form and two tables. Saving a closed ticket writes two movements through
// its rule: the first always passes, and the second has the ticket's title for its
// note, which the movement object refuses when it is "blocked".
const togetherView = `{"version": 1, "windows": [{"id": "main", "width": 600, "height": 560, "root": {"id": "root", "type": "page", "props": {"gap": "8px"}, "children": [
	{"id": "tickets", "type": "data-source", "props": {"object": "ticket", "name": "tickets", "order": "title"}},
	{"id": "movements", "type": "data-source", "props": {"object": "movement", "name": "movements", "order": "code"}},
	{"id": "tickets_table", "type": "table", "props": {"columns": ["Title", "Status"]}, "bindings": {"rows": {"source": "tickets.rows", "mode": "oneWay"}}},
	{"id": "form", "type": "form", "events": {"submit": "tickets.save"}, "children": [
		{"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "tickets.current.title", "mode": "twoWay"}}},
		{"id": "status", "type": "input", "props": {"label": "Status"}, "bindings": {"value": {"source": "tickets.current.status", "mode": "twoWay"}}},
		{"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}}
	]},
	{"id": "new", "type": "button", "props": {"label": "New ticket"}, "events": {"click": "tickets.new"}},
	{"id": "movements_table", "type": "table", "props": {"columns": ["Code", "Note", "Kind"]}, "bindings": {"rows": {"source": "movements.rows", "mode": "oneWay"}}},
	{"id": "toasts", "type": "toaster"}
]}}]}`

const togetherTicket = `{"version": 1, "name": "Ticket", "table": "ticket", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "title", "name": "Title", "type": "string"},
	{"id": "status", "name": "Status", "type": "string"}
], "rules": [{"id": "closing", "name": "Closing writes movements", "on": ["create", "update"],
	"conditions": [{"type": "equals", "left": "${event.status}", "right": "closed"}],
	"actions": [
		{"type": "notification.send", "params": {"title": "Closed ${event.title}"}},
		{"type": "record.create", "params": {"object": "movement", "values": {"code": "${event.title}-1", "note": "closed"}}},
		{"type": "record.create", "params": {"object": "movement", "values": {"code": "${event.title}-2", "note": "${event.title}"}}}
	]}]}`

const togetherMovement = `{"version": 1, "name": "Movement", "table": "movement", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "code", "name": "Code", "type": "string", "unique": true},
	{"id": "note", "name": "Note", "type": "string"},
	{"id": "kind", "name": "Kind", "type": "string", "default": "move"}
], "rules": [{"id": "no-blocked", "name": "No blocked notes", "on": ["create"],
	"conditions": [{"type": "equals", "left": "${event.note}", "right": "blocked"}],
	"actions": [{"type": "record.refuse", "params": {"message": "a blocked ticket cannot move"}}]}]}`

func togetherWindow(t *testing.T) *window {
	t.Helper()
	return tableInApp(t, viewFiles(togetherView, map[string]string{"ticket": togetherTicket, "movement": togetherMovement}), "app.view.json")
}

// A save and the records its rules create land together: a ticket saved closed shows
// with both its movements, each with its object's default, and the rule's toast.
func TestASaveAndTheRecordsItsRulesCreateLandTogether(t *testing.T) {
	w := togetherWindow(t)
	w.typeInto("title", "Printer")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the movements", func() bool { return len(w.cells("movements_table", 3)) == 2 })
	if got := fmt.Sprint(w.cells("movements_table", 3)); got != "[[Printer-1 closed move] [Printer-2 Printer move]]" {
		t.Fatalf("the movements are %s", got)
	}
	if got := fmt.Sprint(w.cells("tickets_table", 2)); got != "[[Printer closed]]" {
		t.Fatalf("the tickets are %s", got)
	}
	w.until("the toast", func() bool { return len(w.toasts()) == 1 })
}

// When the second record a save's rules create is refused, nothing lands: not the
// ticket, not the first movement, and not the rule's toast. The form says why.
func TestARefusedSecondRecordKeepsTheSaveAndTheFirstRecordOut(t *testing.T) {
	w := togetherWindow(t)
	w.typeInto("title", "blocked")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the action's error", func() bool { return len(w.actionErrors()) > 0 })
	errors := w.actionErrors()
	if len(errors) != 1 || !strings.Contains(errors[0], "Nothing was saved, because rule Closing writes movements could not create a record of movement: a blocked ticket cannot move") {
		t.Fatalf("the action's errors say %q", errors)
	}
	for range 20 {
		w.settle()
	}
	if got := w.cells("tickets_table", 2); len(got) != 0 {
		t.Errorf("the ticket was saved though a record its rules create was refused: %v", got)
	}
	if got := w.cells("movements_table", 3); len(got) != 0 {
		t.Errorf("the first movement was kept: %v", got)
	}
	if got := w.toasts(); len(got) != 0 {
		t.Errorf("a save that did not land told the person %q", got)
	}

	// The same form, fixed, saves, with both movements.
	w.retype("title", "Scanner")
	w.press("save")
	w.until("the movements", func() bool { return len(w.cells("movements_table", 3)) == 2 })
	if got := fmt.Sprint(w.cells("tickets_table", 2)); got != "[[Scanner closed]]" {
		t.Fatalf("the tickets are %s", got)
	}
}

// A unique value a rule's record would take from one already there stops the save
// too, inside the transaction, as the store keeps it unique.
func TestATakenValueInARuleCreatedRecordKeepsTheSaveOut(t *testing.T) {
	w := togetherWindow(t)
	w.typeInto("title", "Printer")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the movements", func() bool { return len(w.cells("movements_table", 3)) == 2 })

	// A second ticket called Printer would write Printer-1 again.
	w.press("new")
	w.typeInto("title", "Printer")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the action's error", func() bool { return len(w.actionErrors()) > 0 })
	if got := w.actionErrors(); len(got) != 1 || !strings.Contains(got[0], "Nothing was saved") || !strings.Contains(got[0], "unique") {
		t.Fatalf("the action's errors say %q", got)
	}
	for range 20 {
		w.settle()
	}
	if got := w.cells("tickets_table", 2); len(got) != 1 {
		t.Errorf("tickets = %v, want the first alone", got)
	}
	if got := w.cells("movements_table", 3); len(got) != 2 {
		t.Errorf("movements = %v, want the first ticket's two", got)
	}
}
