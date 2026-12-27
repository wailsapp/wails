package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// -simulate says what a write would do on the samples, by the rules the app runs:
// finishing a task of the Preview tasks project sets it Done, notes it in the
// history and says so, and a done task cannot be undone.
func TestSimulateSaysWhatAWriteDoes(t *testing.T) {
	folder := filepath.Join("..", "..", "constructor", "testdata", "preview_tasks", "views")
	var out bytes.Buffer
	if err := runSimulate(folder, "task", "update", `{"id": 1, "done": true}`, "", &out); err != nil {
		t.Fatal(err)
	}
	var sim datalogic.Simulation
	if err := json.Unmarshal(out.Bytes(), &sim); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if sim.Record["stage"] != "Done" || sim.Before["stage"] != "To do" || sim.Set["stage"] != "Done" || len(sim.Created) != 1 || sim.Created[0].Record["note"] != "Book the venue is done" {
		t.Fatalf("sim = %+v", sim)
	}
	if len(sim.Notices) != 1 || sim.Notices[0].Title != "Task done" {
		t.Fatalf("notices = %+v", sim.Notices)
	}
	out.Reset()
	if err := runSimulate(folder, "task", "create", `{"title": "Plan", "hours": 80}`, "", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"field": "hours"`) {
		t.Fatalf("a refused write: %s", out.String())
	}
	if err := runSimulate(folder, "task", "create", `[1]`, "", &out); err == nil {
		t.Fatal("values that are not an object were accepted")
	}
	if err := runSimulate(folder, "nothing", "create", `{}`, "", &out); err == nil || !strings.Contains(err.Error(), "nothing") {
		t.Fatalf("an object that is not there: %v", err)
	}
}

// -simulate -now runs the write on another day: the record takes that day's defaults,
// and the answer says when it ran. A time that is not one is refused.
func TestSimulateRunsAtTheTimeItIsGiven(t *testing.T) {
	folder := filepath.Join("..", "..", "constructor", "testdata", "preview_tasks", "views")
	var out bytes.Buffer
	if err := runSimulate(folder, "task", "create", `{"title": "Plan"}`, "2027-01-15 09:30", &out); err != nil {
		t.Fatal(err)
	}
	var sim datalogic.Simulation
	if err := json.Unmarshal(out.Bytes(), &sim); err != nil || sim.Now != "2027-01-15 09:30" {
		t.Fatalf("a simulation at 09:30 on the 15th: %v %s", err, out.String())
	}
	if err := runSimulate(folder, "task", "create", `{"title": "Plan"}`, "soon", &out); err == nil || !strings.Contains(err.Error(), "is not a time") {
		t.Fatalf("a time that is not one: %v", err)
	}
}
