package expr

import (
	"errors"
	"strings"
	"testing"
)

// A total whose where guards a reference before matching through it counts
// the rows the guard lets through, though the first row has no reference:
// a grade with no assignment reads no assignment.course, which says nothing
// of whether grades can read it. A match the related rows can't read at all
// is still refused.
func TestAGuardedMatchThroughAnEmptyReferenceCounts(t *testing.T) {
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
	grades := Rows{grade("", ""), grade(9.0, "Maths"), grade(10.0, "Art")}
	env := func(path []string) (any, bool) {
		if path[0] == RowsRoot {
			return grades, path[1] == "grades" && path[2] == MatchedVia
		}
		return "Maths", strings.Join(path, ".") == "course"
	}
	parsed, err := Parse("count(grades where assignment != '' and assignment.course = this.course)")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parsed.Eval(env); err != nil || got != 1.0 {
		t.Fatalf("the guarded count is %#v, %v, want 1", got, err)
	}
	missing, err := Parse("count(grades where teacher.course = this.course)")
	if err != nil {
		t.Fatal(err)
	}
	var nameErr *NameError
	if _, err := missing.Eval(env); !errors.As(err, &nameErr) || nameErr.Match == "" {
		t.Fatalf("a match grades cannot read gave %v", err)
	}
}
