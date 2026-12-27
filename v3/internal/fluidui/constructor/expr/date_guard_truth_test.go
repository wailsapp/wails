package expr

import (
	"strings"
	"testing"
)

// TestEmptyDateTruth: what a where is for a row without last_done,
// worked out from the where, agrees with running it on rows
// without one: whichever every and other a row has, a where said to fail
// such a row fails it, one said to pass passes, and one the rest decides
// goes both ways.
func TestEmptyDateTruth(t *testing.T) {
	cases := []struct {
		where string
		want  EmptyTruth
	}{
		{"add_days(last_done, 30) < now.date", EmptyFails},
		{"days(last_done, now.date) > 30 and every > 1", EmptyFails},
		{"not (add_days(last_done, 30) >= now.date)", EmptyPasses},
		{"days(last_done, now.date) = 3", EmptyFails},
		{"days(last_done, now.date) != 3", EmptyPasses},
		{"3 != days(last_done, now.date)", EmptyPasses},
		{"days(last_done, now.date) = null", EmptyPasses},
		{"days(last_done, now.date) != ''", EmptyFails},
		{"days(last_done, now.date) + 1 > 30", EmptyFails},
		{"days(last_done, now.date) > 60 or days(last_done, now.date) < 2", EmptyFails},
		{"days(last_done, now.date) != 3 or every > 5", EmptyPasses},
		{"not (days(last_done, now.date) > 60 or every > 5)", EmptyEither},
		{"days(last_done, now.date) > 60 or every > 5", EmptyEither},
		{"days(last_done, now.date) = every", EmptyEither},
		{"days(last_done, now.date) != other", EmptyEither},
		{"if(every > 2, days(last_done, now.date) > 3, add_days(last_done, 1) < now.date)", EmptyFails},
		{"if(not last_done, true, days(last_done, now.date) > 3)", EmptyPasses},
		{"if(every > 2, days(last_done, now.date) > 3, every = 1)", EmptyEither},
		{"not last_done", EmptyPasses},
		{"last_done", EmptyFails},
	}
	envs := []map[string]any{}
	for _, lastDone := range []any{nil, ""} {
		for _, every := range []any{nil, float64(1), float64(3), float64(9)} {
			for _, other := range []any{nil, float64(3), "x"} {
				envs = append(envs, map[string]any{"last_done": lastDone, "every": every, "other": other, "now.date": "2027-04-14"})
			}
		}
	}
	for _, c := range cases {
		parsed, err := Parse(c.where)
		if err != nil {
			t.Fatalf("%s: %v", c.where, err)
		}
		if got := parsed.EmptyDateTruth([]string{"last_done"}); got != c.want {
			t.Errorf("%s: truth %d, want %d", c.where, got, c.want)
		}
		seen := map[bool]bool{}
		for _, values := range envs {
			got, err := parsed.Eval(func(path []string) (any, bool) {
				value, ok := values[strings.Join(path, ".")]
				return value, ok
			})
			if err != nil {
				t.Fatalf("%s on %v: %v", c.where, values, err)
			}
			seen[Truthy(got)] = true
		}
		switch c.want {
		case EmptyFails:
			if seen[true] {
				t.Errorf("%s passes a row without last_done, though its truth says it fails", c.where)
			}
		case EmptyPasses:
			if seen[false] {
				t.Errorf("%s fails a row without last_done, though its truth says it passes", c.where)
			}
		case EmptyEither:
			if !seen[true] || !seen[false] {
				t.Errorf("%s goes one way for every row without last_done (%v); its truth could say so", c.where, seen)
			}
		}
	}
}

// TestOrGuardsAnEmptyDate: the note's own advice for a where, not last_done or
// (…), guards it, as do last_done = null or (…) and a chain of nots; an or
// whose left side says nothing about the date doesn't.
func TestOrGuardsAnEmptyDate(t *testing.T) {
	for source, unguarded := range map[string]bool{
		"not last_done or (add_days(last_done, 30) < now.date)":                   false,
		"not last_done or add_days(last_done, 30) < now.date":                     false,
		"last_done = null or days(last_done, now.date) > 3":                       false,
		"'' = last_done or days(last_done, now.date) > 3":                         false,
		"not every or not last_done or (days(last_done, now.date) > 3)":           false,
		"last_done and (add_days(last_done, 30) < now.date)":                      false,
		"if(not last_done, now.date, add_months(last_done, every))":               false,
		"every > 3 or days(last_done, now.date) > 3":                              true,
		"last_done or days(last_done, now.date) > 3":                              true,
		"not every or days(last_done, now.date) > 3":                              true,
		"not last_done and days(last_done, now.date) > 3 or add_days(x, 1) > now": false,
	} {
		parsed, err := Parse(source)
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		found := false
		for _, read := range parsed.UnguardedDateReads() {
			if strings.Join(read.Path, ".") == "last_done" {
				found = true
			}
		}
		if found != unguarded {
			t.Errorf("%s: unguarded last_done %v, want %v", source, found, unguarded)
		}
	}
}
