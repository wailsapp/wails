package expr

import (
	"slices"
	"strings"
	"testing"
)

func TestCountComparisons(t *testing.T) {
	parsed, err := Parse("count(attendees where session = form.session and status = 'Booked') >= form.session.capacity and 3 < count(rooms)")
	if err != nil {
		t.Fatal(err)
	}
	got := parsed.CountComparisons()
	if len(got) != 2 {
		t.Fatalf("comparisons %+v", got)
	}
	first := got[0]
	if first.Op != ">=" || first.OpText != ">=" || first.Table != "attendees" || !slices.Equal(first.Other, []string{"form", "session", "capacity"}) || !slices.Equal(first.Counted, []string{"Booked"}) {
		t.Fatalf("first %+v", first)
	}
	if second := got[1]; second.Op != ">" || second.OpText != "<" || second.Table != "rooms" || !second.IsNumber || second.Number != 3 {
		t.Fatalf("second, the count on the right: %+v", second)
	}
	src := parsed.Source()
	if fixed := WithoutEquals(src, first); fixed != strings.Replace(src, ">=", ">", 1) {
		t.Fatalf("strict: %s", fixed)
	}
	if same := WithoutEquals(src, got[1]); same != src {
		t.Fatalf("an already strict comparison changed: %s", same)
	}
	// A count of a plain value, or no count, is no comparison.
	for _, src := range []string{"count(form.tags) > 2", "form.qty >= 3", "sum(lines.qty) >= 2"} {
		parsed, _ := Parse(src)
		if got := parsed.CountComparisons(); len(got) != 0 {
			t.Errorf("%s: %+v", src, got)
		}
	}
}

func TestRewriteOwnCountVia(t *testing.T) {
	reference := func(column string) bool { return column == "session" }
	for _, tc := range []struct{ src, want string }{
		{"count(attendees via session where status = 'Booked') >= session.capacity",
			"count(attendees where session = this.session and status = 'Booked') > this.session.capacity"},
		{"count(attendees via session) >= form.session.capacity",
			"count(attendees where session = this.session) > form.session.capacity"},
		{"session.capacity <= count(attendees via session where status = 'Booked' or status = 'Held')",
			"this.session.capacity < count(attendees where session = this.session and (status = 'Booked' or status = 'Held'))"},
		{"count(attendees where status = 'Booked' via session) > session.capacity",
			"count(attendees where session = this.session and status = 'Booked') > this.session.capacity"},
		// A count that leaves the row being written out does not count it, so one
		// attendee already booked fills a session of one: >= stays.
		{"count(attendees via session where id != this.id) >= session.capacity",
			"count(attendees where session = this.session and id != this.id) >= this.session.capacity"},
	} {
		got, ok := RewriteOwnCountVia(tc.src, "attendees", reference)
		if !ok || got != tc.want {
			t.Errorf("%s:\n got  %s (%v)\n want %s", tc.src, got, ok, tc.want)
		}
	}
	for _, src := range []string{
		"count(attendees where session = this.session) > this.session.capacity", // already the check's form
		"count(deals via owner) > 3",                                      // another table's count
		"count(attendees via room) > 3",                                   // not a reference
		"count(attendees via session) + count(attendees via session) > 3", // which one?
	} {
		if got, ok := RewriteOwnCountVia(src, "attendees", reference); ok {
			t.Errorf("%s rewritten to %s", src, got)
		}
	}
}

func TestTotalFilters(t *testing.T) {
	parsed, err := Parse("count(attendees where session = form.session and status = 'Booked') > form.session.capacity + count(waitlist) + sum(lines.qty * lines.price where invoice.customer = form.customer)")
	if err != nil {
		t.Fatal(err)
	}
	got := parsed.TotalFilters()
	if len(got) != 3 {
		t.Fatalf("totals %+v", got)
	}
	if !slices.Equal(got[0].Candidates, []string{"attendees"}) || got[0].Plain || len(got[0].Equalities) != 1 || !slices.Equal(got[0].Equalities[0][0], []string{"session"}) || !slices.Equal(got[0].Equalities[0][1], []string{"form", "session"}) {
		t.Fatalf("filtered %+v", got[0])
	}
	if !got[1].Plain || !slices.Equal(got[1].Candidates, []string{"waitlist"}) {
		t.Fatalf("plain %+v", got[1])
	}
	if !slices.Equal(got[2].Candidates, []string{"lines"}) || got[2].Nested || len(got[2].Equalities) != 1 {
		t.Fatalf("computed %+v", got[2])
	}
	nested, _ := Parse("count(sessions where count(attendees) > 2) > 0")
	if got := nested.TotalFilters(); len(got) != 2 || got[0].Nested || !got[1].Nested || !got[1].Plain {
		t.Fatalf("nested %+v", got)
	}
}
