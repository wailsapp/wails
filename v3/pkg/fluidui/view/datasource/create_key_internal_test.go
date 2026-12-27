package datasource

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A note's rule creates a student with the key the note names, which may be one a
// student already has.
var studentNoteFiles = map[string]string{
	"student": `{"version": 1, "name": "Student", "table": "student", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}
	], "seed": true, "samples": [{"id": 1, "name": "Ada"}, {"id": 2, "name": "Grace"}]}`,
	"note": `{"version": 1, "name": "Note", "table": "note", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "text", "name": "Text", "type": "string"},
	  {"id": "student", "name": "Student", "type": "int"}
	], "rules": [{"id": "enrol", "name": "A note enrols its student", "on": ["create"],
	  "actions": [{"type": "record.create", "params": {"object": "student", "values": {"id": "${event.student}", "name": "${event.text}"}}}]}]}`,
}

// allOf are an object's records in project's database, each its fields as text by ID,
// sorted.
func allOf(t *testing.T, project *Project, file string) []string {
	t.Helper()
	found, err := (&records{p: project}).All(file)
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, record := range found {
		var fields []string
		for _, id := range slices.Sorted(maps.Keys(record)) {
			fields = append(fields, id+"="+datalogic.Text(record[id]))
		}
		rows = append(rows, strings.Join(fields, " "))
	}
	slices.Sort(rows)
	return rows
}

// A record a rule creates with a key a record already has is refused in the app as in
// Preview's memory: it replaces nothing, and the write whose rule made it does not
// land. One with a key no one has lands with it.
func TestARuleCreatingAKeyAlreadyHeldIsRefusedAlike(t *testing.T) {
	project := projectOf(t, studentNoteFiles)
	notes := sourceOf(t, project, "note")
	if said := saved(t, notes, map[string]any{"text": "Lin", "student": 1.0}); said == "" {
		t.Fatalf("a note that remakes student 1 landed: the students are %v", allOf(t, project, "student"))
	}
	if got, want := allOf(t, project, "student"), []string{"id=1 name=Ada", "id=2 name=Grace"}; !slices.Equal(got, want) {
		t.Fatalf("the students are %v, want %v", got, want)
	}
	if got := allOf(t, project, "note"); len(got) != 0 {
		t.Fatalf("the notes are %v, want none", got)
	}
	if said := saved(t, notes, map[string]any{"text": "Lin", "student": 3.0}); said != "" {
		t.Fatalf("a note that makes student 3 was refused: %s", said)
	}

	var objects []*dataobject.Object
	for _, name := range slices.Sorted(maps.Keys(studentNoteFiles)) {
		object, err := dataobject.Parse(name, []byte(studentNoteFiles[name]))
		if err != nil {
			t.Fatal(err)
		}
		objects = append(objects, object)
	}
	memory, err := datalogic.NewMemory(objects...)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := memory.Save("note", map[string]any{"text": "Lin", "student": 1.0}); err == nil {
		t.Fatalf("Preview landed a note that remakes student 1: %v", memory.Rows("student"))
	}
	if rows := memory.Rows("student"); len(rows) != 2 || rows[0]["name"] != "Ada" || len(memory.Rows("note")) != 0 {
		t.Fatalf("Preview holds students %v and notes %v", rows, memory.Rows("note"))
	}
}

// The app numbers a new record past every key its table holds, given ones included,
// as memory does: a student saved with key 4 is followed by one that is not 4.
func TestTheAppNumbersPastAKeyGiven(t *testing.T) {
	project := projectOf(t, studentNoteFiles)
	students := sourceOf(t, project, "student")
	for _, values := range []map[string]any{{"id": 4.0, "name": "Lin"}, {"name": "Mo"}, {"name": "Jo"}} {
		if said := saved(t, students, values); said != "" {
			t.Fatalf("saving %v: %s", values, said)
		}
	}
	found, err := (&records{p: project}).All("student")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, record := range found {
		key := datalogic.Text(record["id"])
		if seen[key] {
			t.Fatalf("two students have key %s: %v", key, found)
		}
		seen[key] = true
	}
	if len(found) != 5 {
		t.Fatalf("the students are %v", found)
	}
}
