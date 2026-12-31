package datalogic_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A matched total through a reference reads nothing through a record's empty
// reference, not the record the total is of: an enrolment in Maths whose own
// assignment is a Maths one counts only the grade whose assignment is Maths.
func TestAMatchedTotalReadsNothingThroughAnEmptyReference(t *testing.T) {
	assignment := &dataobject.Object{File: "assignment", Version: 1, Name: "Assignment", Table: "assignments", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "course", Name: "Course", Type: "string"}},
		Samples: []map[string]any{{"id": "a1", "course": "Maths"}}}
	enrolment := &dataobject.Object{File: "enrolment", Version: 1, Name: "Enrolment", Table: "enrolments", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "course", Name: "Course", Type: "string"}, {ID: "assignment", Name: "Assignment", Type: "string", References: "assignment"}},
		Computed: []dataobject.Computed{{ID: "graded", Name: "Graded", Expr: "count(grades where assignment.course = this.course)"}},
		Samples:  []map[string]any{{"id": "e1", "course": "Maths", "assignment": "a1"}}}
	grade := &dataobject.Object{File: "grade", Version: 1, Name: "Grade", Table: "grades", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "assignment", Name: "Assignment", Type: "string", References: "assignment"}},
		Samples: []map[string]any{{"id": "g1", "assignment": ""}, {"id": "g2"}, {"id": "g3", "assignment": "a1"}}}
	objects := []*dataobject.Object{assignment, enrolment, grade}
	if err := dataobject.Check(objects); err != nil {
		t.Fatal(err)
	}
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Logic("enrolment").Samples()[0]["graded"]; got != "1" {
		t.Fatalf("the enrolment counts %q grades, want 1", got)
	}
}
