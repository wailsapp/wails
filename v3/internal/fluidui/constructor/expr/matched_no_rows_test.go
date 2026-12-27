package expr

import "testing"

// A match over a related table with no rows counts none: there is no row
// to say whether it reads the match's side, and nothing to count.
func TestAMatchOverNoRelatedRowsCountsNone(t *testing.T) {
	env := func(path []string) (any, bool) {
		if path[0] == RowsRoot {
			return Rows{}, path[1] == "grades"
		}
		return "Maths", len(path) == 1 && path[0] == "course"
	}
	for _, src := range []string{
		"count(grades where course = this.course)",
		"count(grades where assignment.course = this.course)",
		"sum(grades.score where course = this.course)",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(env); err != nil || got != 0.0 {
			t.Fatalf("%s = %#v, %v; want 0", src, got, err)
		}
	}
}
