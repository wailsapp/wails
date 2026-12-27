package expr

import "testing"

// InsertVia writes the via into the total whose argument reads the name,
// past any parentheses and calls inside that argument, and refuses a total
// that names a via already, after its where too.
func TestInsertViaGoesIntoTheTotalAroundTheName(t *testing.T) {
	for _, test := range []struct{ src, name, want string }{
		{"count(deals)", "deals", "count(deals via owner)"},
		{"count(deals where stage = 'Won')", "deals", "count(deals via owner where stage = 'Won')"},
		{"sum(lines.qty)", "lines.qty", "sum(lines.qty via owner)"},
		{"sum((lines.qty))", "lines.qty", "sum((lines.qty) via owner)"},
		{"sum(abs(lines.qty))", "lines.qty", "sum(abs(lines.qty) via owner)"},
		{"sum(lines.qty * (lines.price + 1)) > 3", "lines.qty", "sum(lines.qty * (lines.price + 1) via owner) > 3"},
		{"1 + count(deals where count(notes) > 0)", "deals", "1 + count(deals via owner where count(notes) > 0)"},
	} {
		pos := indexOfName(t, test.src, test.name)
		got, ok := InsertVia(test.src, pos, "owner")
		if !ok || got != test.want {
			t.Errorf("%s: got %s (%v), want %s", test.src, got, ok, test.want)
			continue
		}
		if _, err := Parse(got); err != nil {
			t.Errorf("%s: %s doesn't parse: %v", test.src, got, err)
		}
	}
	for _, src := range []string{
		"count(deals via created_by)",
		"count(deals where stage = 'Won' via created_by)",
		"round(deals)",
	} {
		if got, ok := InsertVia(src, indexOfName(t, src, "deals"), "owner"); ok {
			t.Errorf("%s: rewritten to %s", src, got)
		}
	}
}

// indexOfName is where the first name spelt name starts in src.
func indexOfName(t *testing.T, src, name string) int {
	t.Helper()
	p := &parser{src: src}
	if err := p.lex(); err != nil {
		t.Fatal(err)
	}
	for _, token := range p.tokens {
		if token.kind == tokName && token.text == name {
			return token.pos
		}
	}
	t.Fatalf("%s has no %s", src, name)
	return -1
}
