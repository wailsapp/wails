package expr

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestThisReadsTheRowAroundATotal: this.<column> inside a total reads the
// row the total belongs to, though the related row has a column of that
// name; outside a total there is no such row.
func TestThisReadsTheRowAroundATotal(t *testing.T) {
	inner := rowsEnv()
	env := func(path []string) (any, bool) {
		if len(path) == 1 && path[0] == "stage" {
			return "Won", true // the person's own stage
		}
		return inner(path)
	}
	for _, test := range []struct {
		src  string
		want any
	}{
		{"count(deals via owner where stage = this.stage)", 2.0},
		{"count(deals via owner where stage != this.stage)", 2.0},
		{"max(deals.value via owner where value < this.target)", 500.0},
		{"count(deals via owner where this.name = 'Ada')", 4.0},
		{"count(deals via owner where this.name = 'Grace')", 0.0},
	} {
		got, err := Eval(test.src, env)
		if err != nil {
			t.Fatalf("%s: %v", test.src, err)
		}
		if got != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, got, test.want)
		}
	}
	_, err := Eval("this.stage = 'Won'", env)
	var nameErr *NameError
	if !errors.As(err, &nameErr) || nameErr.Name != "this.stage" || nameErr.Table != "" {
		t.Fatalf("this. outside a total: %v", err)
	}
	// this is never a related table's name.
	parsed, err := Parse("count(this.stage)")
	if err != nil {
		t.Fatal(err)
	}
	if totals, _ := parsed.Totals(); len(totals) != 0 {
		t.Errorf("count(this.stage) totals %+v", totals)
	}
}

// TestNameUsesKnowTheirTotals: each name is listed with the totals around
// it, outermost first, and a via column as a use of its own.
func TestNameUsesKnowTheirTotals(t *testing.T) {
	parsed, err := Parse("count(deals via owner where stage = 'Won' and count(notes where kind = this.stage) > 0) + stage")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, use := range parsed.Uses() {
		var scopes []string
		for _, total := range use.Totals {
			scopes = append(scopes, strings.Join(total.Candidates, "|")+"/"+total.Via)
		}
		got = append(got, fmt.Sprintf("%s via=%v [%s]", strings.Join(use.Path, "."), use.Via, strings.Join(scopes, " ")))
	}
	want := []string{
		"deals via=false [deals/owner]",
		"owner via=true [deals/owner]",
		"stage via=false [deals/owner]",
		"notes via=false [deals/owner notes/]",
		"kind via=false [deals/owner notes/]",
		"this.stage via=false [deals/owner notes/]",
		"stage via=false []",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("uses:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRewriteUsesByScope: a rename sees where each name is read, so it can
// rename a related row's stage and keep this row's, or the other way round.
func TestRewriteUsesByScope(t *testing.T) {
	src := "count(deals via owner where stage = 'Won') + count(stage) + this_stage"
	inside := func(use NameUse) (string, bool) {
		return "phase", len(use.Totals) == 1 && strings.Join(use.Path, ".") == "stage"
	}
	if got, err := RewriteUses(src, inside); err != nil || got != "count(deals via owner where phase = 'Won') + count(stage) + this_stage" {
		t.Errorf("inside: %q %v", got, err)
	}
	outside := func(use NameUse) (string, bool) {
		return "phase", len(use.Totals) == 0 && strings.Join(use.Path, ".") == "stage"
	}
	if got, err := RewriteUses(src, outside); err != nil || got != "count(deals via owner where stage = 'Won') + count(phase) + this_stage" {
		t.Errorf("outside: %q %v", got, err)
	}
	via := func(use NameUse) (string, bool) { return "seller", use.Via }
	if got, err := RewriteUses(src, via); err != nil || got != "count(deals via seller where stage = 'Won') + count(stage) + this_stage" {
		t.Errorf("via: %q %v", got, err)
	}
	this := func(use NameUse) (string, bool) {
		own, ok := ThisPathOf(use.Path)
		return "this.phase", ok && own[0] == "stage"
	}
	if got, err := RewriteUses("count(deals where stage = this.stage)", this); err != nil || got != "count(deals where stage = this.phase)" {
		t.Errorf("this: %q %v", got, err)
	}
	// Text that doesn't parse is renamed name by name, as Rewrite does.
	if got, err := RewriteUses("stage = = 'Won'", outside); err != nil || got != "phase = = 'Won'" {
		t.Errorf("unparsed: %q %v", got, err)
	}
}

// TestRewriteComparedUsesByScope: a choice renamed only where the compared
// name is the column's: inside the total, not outside, or the other way.
func TestRewriteComparedUsesByScope(t *testing.T) {
	src := "stage = 'Won' and count(deals where stage = 'Won' or 'Won' = stage) > 0"
	replace := func(text string) (string, bool) { return "Closed", text == "Won" }
	inside := func(use NameUse) bool { return len(use.Totals) == 1 }
	if got, changed, err := RewriteComparedUses(src, inside, replace); err != nil || !changed || got != "stage = 'Won' and count(deals where stage = 'Closed' or 'Closed' = stage) > 0" {
		t.Errorf("inside: %q %v %v", got, changed, err)
	}
	outside := func(use NameUse) bool { return len(use.Totals) == 0 }
	if got, changed, err := RewriteComparedUses(src, outside, replace); err != nil || !changed || got != "stage = 'Closed' and count(deals where stage = 'Won' or 'Won' = stage) > 0" {
		t.Errorf("outside: %q %v %v", got, changed, err)
	}
	if _, changed, _ := RewriteComparedUses(src, func(NameUse) bool { return false }, replace); changed {
		t.Error("renamed with no name accepted")
	}
}

// TestComparisonsListTheirTexts: each name compared with a text literal,
// with where the literal is, inside totals too.
func TestComparisonsListTheirTexts(t *testing.T) {
	src := "contact = 'Ada' or count(deals where 'Alan' != contact.name and value = 2) > 0"
	parsed, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range parsed.Comparisons() {
		got = append(got, fmt.Sprintf("%s=%s %d %s", strings.Join(c.Use.Path, "."), c.Text, len(c.Use.Totals), src[c.Pos:c.End]))
	}
	if want := "contact=Ada 0 'Ada'\ncontact.name=Alan 1 'Alan'"; strings.Join(got, "\n") != want {
		t.Fatalf("comparisons:\n%s\nwant:\n%s", strings.Join(got, "\n"), want)
	}
}
