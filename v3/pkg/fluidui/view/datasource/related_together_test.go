package datasource_test

import (
	"fmt"
	"strings"
	"testing"
)

// A ticket counts the movements that reference it, and each save of a ticket that is
// no longer open writes two movements through its rule. The movement object refuses
// a note of "blocked", so a ticket saved blocked has its second movement refused.
const relatedTogetherView = `{"version": 1, "windows": [{"id": "main", "width": 600, "height": 560, "root": {"id": "root", "type": "page", "props": {"gap": "8px"}, "children": [
	{"id": "tickets", "type": "data-source", "props": {"object": "ticket", "name": "tickets", "order": "title"}},
	{"id": "tickets_table", "type": "table", "props": {"columns": ["Title", "Status", "Moves"]}, "bindings": {"rows": {"source": "tickets.rows", "mode": "oneWay"}}},
	{"id": "form", "type": "form", "events": {"submit": "tickets.save"}, "children": [
		{"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "tickets.current.title", "mode": "twoWay"}}},
		{"id": "status", "type": "input", "props": {"label": "Status"}, "bindings": {"value": {"source": "tickets.current.status", "mode": "twoWay"}}},
		{"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}}
	]},
	{"id": "toasts", "type": "toaster"}
]}}]}`

const relatedTogetherTicket = `{"version": 1, "name": "Ticket", "table": "ticket", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "title", "name": "Title", "type": "string"},
	{"id": "status", "name": "Status", "type": "string"}
], "computed": [{"id": "moves", "name": "Moves", "expr": "count(movements)"}],
"rules": [{"id": "moving", "name": "Moving writes movements", "on": ["create", "update"],
	"conditions": [{"type": "notEquals", "left": "${event.status}", "right": "open"}],
	"actions": [
		{"type": "record.create", "params": {"object": "movement", "values": {"ticket": "${event.id}", "code": "${event.title}-${event.status}-1", "note": "moved"}}},
		{"type": "record.create", "params": {"object": "movement", "values": {"ticket": "${event.id}", "code": "${event.title}-${event.status}-2", "note": "${event.status}"}}}
	]}]}`

const relatedTogetherMovement = `{"version": 1, "name": "Movement", "table": "movement", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "ticket", "name": "Ticket", "type": "string", "references": "ticket", "display": "title"},
	{"id": "code", "name": "Code", "type": "string", "unique": true},
	{"id": "note", "name": "Note", "type": "string"}
], "rules": [{"id": "no-blocked", "name": "No blocked notes", "on": ["create"],
	"conditions": [{"type": "equals", "left": "${event.note}", "right": "blocked"}],
	"actions": [{"type": "record.refuse", "params": {"message": "a blocked ticket cannot move"}}]}]}`

// A total over the records that reference a row counts what a save's rules created
// once the save has landed, and never what a save that did not land would have: the
// first movement of a refused save is gone with the rest, so the count stays.
func TestATotalCountsWhatASavesRulesCreatedOnlyOnceItLands(t *testing.T) {
	w := tableInApp(t, viewFiles(relatedTogetherView, map[string]string{"ticket": relatedTogetherTicket, "movement": relatedTogetherMovement}), "app.view.json")
	w.typeInto("title", "Printer")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the ticket and its two movements", func() bool { return fmt.Sprint(w.cells("tickets_table", 3)) == "[[Printer closed 2]]" })

	// Saved blocked, the rule's second movement is refused, so neither lands and the
	// ticket keeps its status and its count.
	w.retype("status", "blocked")
	w.press("save")
	w.until("the refusal", func() bool { return len(w.actionErrors()) > 0 })
	for range 20 {
		w.settle()
	}
	if got := fmt.Sprint(w.cells("tickets_table", 3)); got != "[[Printer closed 2]]" {
		t.Fatalf("after a save that did not land the tickets show %s, want [[Printer closed 2]]", got)
	}

	// Saved done, both movements land, and the count follows them.
	w.retype("status", "done")
	w.press("save")
	w.until("the ticket with four movements", func() bool { return fmt.Sprint(w.cells("tickets_table", 3)) == "[[Printer done 4]]" })
}

// A data-source ordered by a total orders by the records the total adds up, and orders
// again as they change: the open ticket, with no movements, comes before the closed
// one, with two, though its title comes after.
func TestASourceOrderedByATotalOrdersByTheRecordsItAddsUp(t *testing.T) {
	view := strings.Replace(relatedTogetherView, `"order": "title"`, `"order": "moves, title"`, 1)
	view = strings.Replace(view, `{"id": "form", "type": "form",`, `{"id": "form", "type": "form", "props": {"reset": true},`, 1)
	w := tableInApp(t, viewFiles(view, map[string]string{"ticket": relatedTogetherTicket, "movement": relatedTogetherMovement}), "app.view.json")
	w.typeInto("title", "Alpha")
	w.typeInto("status", "closed")
	w.press("save")
	w.until("the closed ticket", func() bool { return fmt.Sprint(w.cells("tickets_table", 3)) == "[[Alpha closed 2]]" })
	w.retype("title", "Beta")
	w.retype("status", "open")
	w.press("save")
	w.until("the open ticket first", func() bool {
		return fmt.Sprint(w.cells("tickets_table", 3)) == "[[Beta open 0] [Alpha closed 2]]"
	})
}
