package expr

import (
	"fmt"
	"testing"
)

// TestEqualitiesAreTheNameComparisonsAnAndRequires: only name = name parts
// of top-level ands count; an or, a not, a literal and other comparisons
// narrow nothing.
func TestEqualitiesAreTheNameComparisonsAnAndRequires(t *testing.T) {
	for src, want := range map[string]string{
		"room = form.room and starts_at < form.ends_at and (title = form.title and form.size = size)": "[[[room] [form room]] [[title] [form title]] [[form size] [size]]]",
		"room = form.room or title = form.title":                                                      "[]",
		"not (room = form.room) and row.a = form.a":                                                   "[[[row a] [form a]]]",
		"room = 3 and room != form.room":                                                              "[]",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(parsed.Equalities()); got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
	}
	var none *Expr
	if none.Equalities() != nil {
		t.Fatal("a nil expression has equalities")
	}
}
