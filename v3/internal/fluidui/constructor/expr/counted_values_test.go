package expr

import (
	"slices"
	"testing"
)

// A count's counted values are the texts its where requires a column to
// equal, either way round; a text compared with a text requires no column
// anything.
func TestCountedValuesNeedAColumnOnTheOtherSide(t *testing.T) {
	for src, want := range map[string][]string{
		"count(attendees where status = 'Booked') >= capacity":   {"Booked"},
		"count(attendees where 'Booked' = status) >= capacity":   {"Booked"},
		"count(attendees where 'Booked' = 'Booked') >= capacity": nil,
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		found := parsed.CountComparisons()
		if len(found) != 1 || !slices.Equal(found[0].Counted, want) {
			t.Errorf("%s: %+v, want counted %q", src, found, want)
		}
	}
}
