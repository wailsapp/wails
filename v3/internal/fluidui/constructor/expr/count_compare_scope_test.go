package expr

import (
	"strings"
	"testing"
)

// Rewriting an attendee's own count leaves the names inside another
// total's rows as written: in count(rooms where session.capacity < 2) the
// session is each room's, and this.session would read the attendee's.
func TestRewriteOwnCountViaLeavesAnotherTotalsRowNamesAlone(t *testing.T) {
	reference := func(column string) bool { return column == "session" }
	src := "count(attendees via session) >= session.capacity and count(rooms where session.capacity < 2) > 0"
	want := "count(attendees where session = this.session) > this.session.capacity and count(rooms where session.capacity < 2) > 0"
	got, ok := RewriteOwnCountVia(src, "attendees", reference)
	if !ok || got != want {
		t.Fatalf("rewritten to\n %s (%v)\nwant\n %s", got, ok, want)
	}
	// The two spellings read different rows: a room's session holds one, the
	// attendee's five.
	room := func(path []string) (any, bool) {
		switch strings.Join(path, ".") {
		case "id":
			return 1.0, true
		case "session":
			return 7.0, true
		case "session.capacity":
			return 1.0, true
		}
		return nil, false
	}
	env := func(path []string) (any, bool) {
		if path[0] == RowsRoot {
			return Rows{room}, path[1] == "rooms" && path[2] == ""
		}
		return 5.0, strings.Join(path, ".") == "session.capacity"
	}
	for src, want := range map[string]float64{
		"count(rooms where session.capacity < 2)":      1,
		"count(rooms where this.session.capacity < 2)": 0,
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(env); err != nil || got != want {
			t.Fatalf("%s = %v, %v; want %v", src, got, err, want)
		}
	}
}
