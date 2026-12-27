package expr

import (
	"slices"
	"testing"
)

// ComparedValues reads a negative number as written: priority = -3 picks
// out -3.
func TestComparedValuesIncludeNegativeNumbers(t *testing.T) {
	for src, want := range map[string][]string{
		"direction = 'In' and priority = 3": {"In", "3"},
		"priority = -3":                     {"-3"},
		"-2.5 = score and kind = 'x'":       {"-2.5", "x"},
		"priority = -(3)":                   {"-3"},
		"priority = 3 - 1":                  nil,
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := parsed.ComparedValues(); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", src, got, want)
		}
	}
}
