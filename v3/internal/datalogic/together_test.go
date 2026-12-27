package datalogic_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A ticket whose closing writes two movements: one that always lands, and one the
// movement object refuses for a ticket marked blocked. Movements keep their code
// unique, need a note, and default their kind.
func ticketObjects(t *testing.T) []*dataobject.Object {
	t.Helper()
	ticket := object(t, "ticket", `{
	  "version": 1, "name": "Ticket", "table": "ticket",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "title", "name": "Title", "type": "string"},
	    {"id": "status", "name": "Status", "type": "string"},
	    {"id": "code", "name": "Code", "type": "string"}
	  ],
	  "rules": [{"id": "closing", "name": "Closing writes movements", "on": ["update", "delete"],
	    "conditions": [{"left": "${event.status}", "type": "equals", "right": "closed"}],
	    "actions": [
	      {"type": "notification.send", "params": {"title": "Closed ${event.title}"}},
	      {"type": "record.create", "params": {"object": "movement", "values": {"ticket": "${event.id}", "code": "${event.code}-1", "note": "closed"}}},
	      {"type": "record.create", "params": {"object": "movement", "values": {"ticket": "${event.id}", "code": "${event.code}-2", "note": "${event.title}"}}}
	    ]}]
	}`)
	movement := object(t, "movement", `{
	  "version": 1, "name": "Movement", "table": "movement",
	  "fields": [
	    {"id": "id", "name": "ID", "type": "int", "key": true},
	    {"id": "ticket", "name": "Ticket", "type": "int"},
	    {"id": "code", "name": "Code", "type": "string", "unique": true},
	    {"id": "note", "name": "Note", "type": "string", "required": true},
	    {"id": "kind", "name": "Kind", "type": "string", "default": "move"}
	  ],
	  "rules": [{"id": "no-blocked", "name": "No blocked notes", "on": ["create"],
	    "conditions": [{"left": "${event.note}", "type": "equals", "right": "blocked"}],
	    "actions": [{"type": "record.refuse", "params": {"message": "a blocked ticket cannot move"}}]}]
	}`)
	return []*dataobject.Object{ticket, movement}
}

func ticketMemory(t *testing.T) *datalogic.Memory {
	t.Helper()
	memory, err := datalogic.NewMemory(ticketObjects(t)...)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := memory.Save("ticket", map[string]any{"title": "Printer", "status": "open", "code": "T1"}); err != nil {
		t.Fatal(err)
	}
	return memory
}

func TestAWriteAndTheRecordsItsRulesCreateLandTogether(t *testing.T) {
	memory := ticketMemory(t)
	_, effects, err := memory.Save("ticket", map[string]any{"id": 1.0, "title": "Printer", "status": "closed", "code": "T1"})
	if err != nil {
		t.Fatal(err)
	}
	movements := memory.Rows("movement")
	if len(movements) != 2 || len(effects.Created) != 2 || len(effects.Notices) != 1 {
		t.Fatalf("closing made %d movements, told of %d and said %v", len(movements), len(effects.Created), effects.Notices)
	}
	// A created record takes its object's defaults.
	if movements[0]["kind"] != "move" {
		t.Errorf("a created movement's kind = %v, want its default", movements[0]["kind"])
	}
}

func TestARefusedSecondRecordKeepsTheWriteAndTheFirstRecordOut(t *testing.T) {
	memory := ticketMemory(t)
	// The second movement's note is the title, which the movement's rule refuses.
	_, effects, err := memory.Save("ticket", map[string]any{"id": 1.0, "title": "blocked", "status": "closed", "code": "T1"})
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) {
		t.Fatalf("Save = %v, want it unlanded", err)
	}
	if !strings.Contains(err.Error(), "Nothing was saved") || !strings.Contains(err.Error(), "a blocked ticket cannot move") {
		t.Errorf("the write said %q", err)
	}
	if len(effects.Notices) != 0 {
		t.Errorf("a write that did not land told the person %v", effects.Notices)
	}
	if got := memory.Rows("movement"); len(got) != 0 {
		t.Errorf("the first movement was kept: %v", got)
	}
	if got := memory.Find("ticket", 1.0); got["status"] != "open" || got["title"] != "Printer" {
		t.Errorf("the ticket was changed though its write did not land: %v", got)
	}
}

func TestACreatedRecordIsJudgedByItsObjectsChecks(t *testing.T) {
	memory := ticketMemory(t)
	// An empty title gives the second movement no note, which it requires.
	_, _, err := memory.Save("ticket", map[string]any{"id": 1.0, "title": "", "status": "closed", "code": "T1"})
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) || !strings.Contains(err.Error(), "Note is required") {
		t.Fatalf("Save = %v, want the required note to stop it", err)
	}
	// A code already in use is refused too, by the first movement here.
	if _, err := memory.Create("movement", map[string]any{"ticket": 9.0, "code": "T1-1", "note": "x"}); err != nil {
		t.Fatal(err)
	}
	_, _, err = memory.Save("ticket", map[string]any{"id": 1.0, "title": "Printer", "status": "closed", "code": "T1"})
	if !errors.As(err, &unlanded) || !strings.Contains(err.Error(), "must be unique") {
		t.Fatalf("Save = %v, want the taken code to stop it", err)
	}
	if got := len(memory.Rows("movement")); got != 1 {
		t.Errorf("movements = %d, want only the one made by hand", got)
	}
}

func TestADeleteWhoseRulesCannotFinishKeepsTheRecord(t *testing.T) {
	memory, err := datalogic.NewMemory(ticketObjects(t)...)
	if err != nil {
		t.Fatal(err)
	}
	// Stored as it is, without a write's rules: a closed ticket whose movements the
	// movement object refuses.
	if _, err := memory.Create("ticket", map[string]any{"title": "blocked", "status": "closed", "code": "T1"}); err != nil {
		t.Fatal(err)
	}
	_, err = memory.Delete("ticket", 1.0)
	var unlanded *datalogic.Unlanded
	if !errors.As(err, &unlanded) || !strings.Contains(err.Error(), "Nothing was deleted") {
		t.Fatalf("Delete = %v, want it unlanded", err)
	}
	if memory.Find("ticket", 1.0) == nil {
		t.Error("the ticket was deleted though its rules could not finish")
	}
	if got := memory.Rows("movement"); len(got) != 0 {
		t.Errorf("movements = %v, want none", got)
	}
}

// rawList is JSON values, as a data file holds a rule's conditions and actions.
func rawList(t *testing.T, items ...string) []json.RawMessage {
	t.Helper()
	list := make([]json.RawMessage, len(items))
	for i, item := range items {
		if !json.Valid([]byte(item)) {
			t.Fatalf("not JSON: %s", item)
		}
		list[i] = json.RawMessage(item)
	}
	return list
}

func TestTheSimulatorSaysAWriteIsUndoneByTheRecordItsRulesCouldNotCreate(t *testing.T) {
	objects := ticketObjects(t)
	objects[0].Samples = []map[string]any{{"id": 1.0, "title": "blocked", "status": "open", "code": "T1"}}
	objects[0].Seed = true
	sim, err := datalogic.Simulate(objects, "ticket", "update", map[string]any{"id": 1.0, "status": "closed"})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Refused == nil || sim.Refused.Rule != "movement: no-blocked" || !strings.Contains(sim.Refused.Message, "Nothing was saved") {
		t.Fatalf("the simulator said %+v", sim.Refused)
	}
	if len(sim.Problems) != 1 || len(sim.Created) != 0 || len(sim.Notices) != 0 {
		t.Errorf("the simulator showed created %v, notices %v and problems %v", sim.Created, sim.Notices, sim.Problems)
	}
}

func TestTheSimulatorNamesTheRuleThatRefusesADelete(t *testing.T) {
	objects := ticketObjects(t)
	objects[0].Rules = append(objects[0].Rules, dataobject.Rule{ID: "keep-open", Name: "Keep open tickets", On: []string{"delete"},
		Conditions: rawList(t, `{"left": "${event.status}", "type": "equals", "right": "open"}`),
		Actions:    rawList(t, `{"type": "record.refuse", "params": {"message": "close it first"}}`)})
	objects[0].Samples = []map[string]any{{"id": 1.0, "title": "Printer", "status": "open", "code": "T1"}}
	sim, err := datalogic.Simulate(objects, "ticket", "delete", map[string]any{"id": 1.0})
	if err != nil {
		t.Fatal(err)
	}
	if sim.Refused == nil || sim.Refused.Rule != "keep-open" || sim.Refused.Message != "close it first" {
		t.Fatalf("the simulator said %+v", sim.Refused)
	}
}

func TestLogicSaysWhichObjectsItsRulesCreate(t *testing.T) {
	logic, err := datalogic.Compile(ticketObjects(t)[0])
	if err != nil {
		t.Fatal(err)
	}
	if got := logic.Creates(); len(got) != 1 || got[0] != "movement" {
		t.Errorf("Creates = %v", got)
	}
}
