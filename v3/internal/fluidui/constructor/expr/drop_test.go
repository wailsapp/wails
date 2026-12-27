package expr

import (
	"strings"
	"testing"
)

// emptyNode treats node.people.* and node.search.* as holding nothing.
func emptyNode(path []string) bool {
	return len(path) >= 2 && path[0] == "node" && (path[1] == "people" || path[1] == "search")
}

// TestDropReadingDropsOnlyTheEmptyParts covers each rule of DropReading:
// an and keeps its other side, an or with an empty side is no
// condition, a not around an empty part is no condition, and parts that
// read nothing empty are kept as they were.
func TestDropReadingDropsOnlyTheEmptyParts(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		// an and keeps its other side, either way round
		{"assignee = node.people.value and status != 'Done'", "status != 'Done'"},
		{"status != 'Done' and assignee = node.people.value", "status != 'Done'"},
		{"assignee = ${node.people.value} and status != 'Done'", "status != 'Done'"},
		// both sides empty: no condition
		{"assignee = node.people.value and abs(node.search.value) > 1", ""},
		// an or with an empty side is no condition, and its and keeps the rest
		{"(assignee = node.people.value or assignee = '') and status != 'Done'", "status != 'Done'"},
		{"status = 'Done' or assignee = node.people.value", ""},
		// a not around an empty part is no condition
		{"not (assignee = node.people.value) and due <= now.date", "due <= now.date"},
		{"not abs(node.search.value) > 1", ""},
		// the empty name anywhere in a part empties the part
		{"hours * node.people.value > 2 and done", "done"},
		// nested: the kept parts keep their meaning, with ( ) where needed
		{"(a = 1 or b = 2) and node.people.value = owner and (c = 3 or d = 4)", "(a = 1 or b = 2) and (c = 3 or d = 4)"},
		{"a = 1 and (b = 2 and node.search.value = title)", "a = 1 and b = 2"},
		{"not (a = 1 and node.people.value = owner)", "not a = 1"},
		{"a - (b - c) > 0 and node.people.value = owner", "a - (b - c) > 0"},
		{"-x < 0 and ${node.people.selectedRow.team} = team", "-x < 0"},
		{"${row.first-name} = 'Ada' and node.people.value = owner", "${row.first-name} = 'Ada'"},
		{"title = 'It\\'s' and node.people.value = owner", "title = 'It\\'s'"},
		{"amount >= 1.5e3 and node.people.value = owner", "amount >= 1500"},
		// a total's where is inside its part: a total reading the empty
		// name is empty, and one that doesn't is kept with its clauses
		{"count(deals where owner = node.people.value) > 0 and active", "active"},
		{"count(deals via owner where stage = 'Won') >= 2 and node.people.value = owner", "count(deals via owner where stage = 'Won') >= 2"},
	} {
		got, changed, err := DropReading(tc.src, emptyNode)
		if err != nil || !changed || got != tc.want {
			t.Errorf("DropReading(%q) = %q, %v, %v; want %q", tc.src, got, changed, err, tc.want)
			continue
		}
		if got == "" {
			continue
		}
		// What is kept parses, and reads the same as the parts it kept.
		want, err := Parse(tc.want)
		if err != nil {
			t.Fatalf("%q: %v", tc.want, err)
		}
		kept, err := Parse(got)
		if err != nil {
			t.Fatalf("%q kept %q, which doesn't parse: %v", tc.src, got, err)
		}
		row := func(path []string) (any, bool) {
			switch strings.Join(path, ".") {
			case "a", "b", "c", "d", "x":
				return 1.0, true
			case "status", "title", "row.first-name":
				return "Ada", true
			case "amount":
				return 2000.0, true
			case "done":
				return true, true
			case "due", "now.date":
				return "2026-12-25", true
			}
			return nil, true
		}
		wantValue, _ := want.Eval(row)
		gotValue, _ := kept.Eval(row)
		if wantValue != gotValue {
			t.Errorf("%q kept %q, which reads %v, want %v", tc.src, got, gotValue, wantValue)
		}
	}
}

// TestDropReadingKeepsAWhereWithNothingEmpty: nothing reads an empty name,
// so the where is returned as written, and a where that doesn't parse is
// returned with its error.
func TestDropReadingKeepsAWhereWithNothingEmpty(t *testing.T) {
	src := "assignee   = node.me.value  and status != 'Done'"
	if got, changed, err := DropReading(src, emptyNode); err != nil || changed || got != src {
		t.Fatalf("DropReading(%q) = %q, %v, %v; want it unchanged", src, got, changed, err)
	}
	if got, changed, err := DropReading("status = ", emptyNode); err == nil || changed || got != "status = " {
		t.Fatalf("a where that doesn't parse gives %q, %v, %v", got, changed, err)
	}
}

// TestFormatRoundTrips: text written back by format parses to the same
// expression text again.
func TestFormatRoundTrips(t *testing.T) {
	for _, src := range []string{
		"a + b * c", "(a + b) * c", "a - (b - c)", "a / (b * c)", "not (a or b)", "not a = b",
		"(a < b) = true", "-(a + b)", "- -a", "if(a > 1, 'big', \"small\")", "${node.form-1.value} = 'x'",
		"round(a * 1.5, 2) >= 0.001", "x = null or y = true", "a or b and c", "(a or b) and c",
		"count(deals via owner where stage = 'Won' or value > 10) >= 2", "sum(lines.qty * lines.unit_price where lines.qty > 0)",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		once := format(parsed.root)
		again, err := Parse(once)
		if err != nil {
			t.Fatalf("%q wrote %q, which doesn't parse: %v", src, once, err)
		}
		if twice := format(again.root); twice != once {
			t.Errorf("%q wrote %q, then %q", src, once, twice)
		}
	}
}
