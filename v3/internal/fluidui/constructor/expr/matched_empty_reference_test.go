package expr

import (
	"strings"
	"testing"
)

// A match's related-row side is the related row's even where the row
// can't read it: a grade with no assignment reads no assignment.course, and
// doesn't borrow this row's assignment.course, which would match this row
// with itself and count the grade.
func TestAMatchThroughAnEmptyReferenceDoesNotReadThisRow(t *testing.T) {
	grade := func(assignment any, course string) Env {
		return func(path []string) (any, bool) {
			switch strings.Join(path, ".") {
			case "id":
				return 1.0, true
			case "assignment":
				return assignment, true
			case "assignment.course":
				return course, course != ""
			}
			return nil, false
		}
	}
	outer := map[string]any{"course": "Maths", "assignment": 3.0, "assignment.course": "Maths"}
	for _, test := range []struct {
		name   string
		grades Rows
		want   float64
	}{
		{"no grade has an assignment", Rows{grade("", ""), grade(nil, "")}, 0},
		{"one grade has an assignment", Rows{grade(9.0, "Art"), grade("", ""), grade(10.0, "Maths")}, 1},
	} {
		env := func(path []string) (any, bool) {
			if path[0] == RowsRoot {
				return test.grades, path[1] == "grades" && path[2] == MatchedVia
			}
			value, ok := outer[strings.Join(path, ".")]
			return value, ok
		}
		parsed, err := Parse("count(grades where assignment.course = this.course)")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(env); err != nil || got != test.want {
			t.Fatalf("%s: counted %#v, %v; want %v", test.name, got, err, test.want)
		}
	}
}
