package importer_test

import (
	"encoding/json"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// teamTables are people, the tasks assigned to them, which lose their assignee when
// the person is deleted, and comments on the tasks, which keep a task from being
// deleted.
const teamTables = `"database": {"tables": [
	{"id": "people", "columns": [{"name": "name", "type": "text"}], "sampleRows": [{"name": "Ada"}, {"name": "Lin"}]},
	{"id": "tasks", "columns": [{"name": "title", "type": "text"},
		{"name": "assignee", "type": "reference", "references": "people", "onDelete": "setNull"}],
	 "sampleRows": [{"title": "Fix the printer", "assignee": 1}]},
	{"id": "comments", "columns": [{"name": "body", "type": "text"}, {"name": "task", "type": "reference", "references": "tasks"}],
	 "sampleRows": [{"body": "On it", "task": 1}]}]}`

// What deleting a referenced record did in Constructor stays a note, on the object
// referenced, because a data file has no onDelete: a reference that was cleared and one
// that refused the delete both say so. The computed value and rule the note gives
// compile as written, and refuse deleting a record that is referred to and no other.
func TestANoteSaysWhatDeletingAReferencedRecordDidAndHowToRefuseIt(t *testing.T) {
	result := withData(t, project(``, teamTables))
	people := notesAbout(result, "table people onDelete")
	tasks := notesAbout(result, "table tasks onDelete")
	if len(people) != 1 || !strings.Contains(people[0].Reason, `cleared the assignee of the tasks that named it (onDelete "setNull")`) {
		t.Fatalf("deleting a person says %v, want that it cleared the tasks' assignee", people)
	}
	if len(tasks) != 1 || !strings.Contains(tasks[0].Reason, `was refused while comments named it (onDelete "restrict", the default)`) {
		t.Fatalf("deleting a task says %v, want that it was refused while comments named it", tasks)
	}
	if notes := notesAbout(result, "table comments onDelete"); len(notes) != 0 {
		t.Errorf("nothing references a comment, yet deleting one says %v", notes)
	}
	advice := deleteAdvice.FindStringSubmatch(people[0].Reason)
	if advice == nil || advice[1] != "people" || advice[2] != "has_tasks" || advice[3] != "count(tasks) > 0" {
		t.Fatalf("the note's advice is %q, want people's has_tasks, count(tasks) > 0", advice)
	}
	objects := []*dataobject.Object{object(t, result, "people"), object(t, result, "task"), object(t, result, "comment")}
	for _, object := range objects {
		object.Seed = true
	}
	// As the note says, the delete goes through until the advice is followed.
	unguarded, err := datalogic.Simulate(objects, "people", "delete", map[string]any{"id": 1.0})
	if err != nil {
		t.Fatal(err)
	}
	if unguarded.Refused != nil {
		t.Fatalf("deleting Ada, who has a task, was refused before the advice was followed: %+v", unguarded.Refused)
	}
	follow(objects[0], advice)
	if _, err := datalogic.CompileSet(objects); err != nil {
		t.Fatalf("the advice does not compile: %v", err)
	}
	assigned, err := datalogic.Simulate(objects, "people", "delete", map[string]any{"id": 1.0})
	if err != nil {
		t.Fatal(err)
	}
	if assigned.Refused == nil || assigned.Refused.Message != "Move their tasks first" {
		t.Errorf("deleting Ada, who has a task, was not refused: %+v", assigned.Refused)
	}
	free, err := datalogic.Simulate(objects, "people", "delete", map[string]any{"id": 2.0})
	if err != nil {
		t.Fatal(err)
	}
	if free.Refused != nil {
		t.Errorf("deleting Lin, who has no task, was refused: %+v", free.Refused)
	}
}

// deleteAdvice reads the object, computed value and expression a note on deleting
// gives.
var deleteAdvice = regexp.MustCompile(`give (\S+) the computed value (\S+), "([^"]+)", and a rule on delete`)

// follow does what a note on deleting says: a computed value and a rule on delete
// that refuses when it is true.
func follow(object *dataobject.Object, advice []string) {
	object.Computed = append(object.Computed, dataobject.Computed{ID: advice[2], Name: dataobject.GoName(advice[2]), Expr: advice[3]})
	condition, _ := json.Marshal(map[string]string{"type": "truthy", "left": "${event." + advice[2] + "}"})
	object.Rules = append(object.Rules, dataobject.Rule{ID: "keep-referred", On: []string{"delete"}, Conditions: []json.RawMessage{condition},
		Actions: []json.RawMessage{json.RawMessage(`{"type": "record.refuse", "params": {"message": "Move their tasks first"}}`)}})
}

// Over the corpus, every note on deleting gives a computed value and a rule that
// compile with the project's objects as they are written.
func TestEveryNoteOnDeletingGivesAdviceThatCompiles(t *testing.T) {
	advised := 0
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		result := withData(t, corpus(t)[name])
		objects := map[string]*dataobject.Object{}
		for file := range result.Files {
			if strings.HasPrefix(file, dataobject.Folder+"/") {
				id := strings.TrimSuffix(path.Base(file), dataobject.Extension)
				objects[id] = object(t, result, id)
			}
		}
		for _, note := range result.Notes {
			if !strings.HasSuffix(note.Property, " onDelete") {
				continue
			}
			advice := deleteAdvice.FindStringSubmatch(note.Reason)
			if advice == nil || objects[advice[1]] == nil {
				t.Errorf("%s: %s gives no advice to follow: %s", name, note.Property, note.Reason)
				continue
			}
			follow(objects[advice[1]], advice)
			advised++
		}
		if _, err := datalogic.CompileSet(slices.Collect(maps.Values(objects))); err != nil {
			t.Errorf("%s: the advice on deleting does not compile: %v", name, err)
		}
	}
	if advised == 0 {
		t.Error("no project in the corpus has a note on deleting")
	}
	t.Logf("%d notes on deleting", advised)
}
