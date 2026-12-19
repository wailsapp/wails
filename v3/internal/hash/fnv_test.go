package hash

import "testing"

// Binding method IDs are derived from this hash, so the values must not change.
func TestFnv(t *testing.T) {
	for in, want := range map[string]uint32{
		"":                        2166136261,
		"a":                       3826002220,
		"foobar":                  3214735720,
		"main.GreetService.Greet": 1411160069,
	} {
		if got := Fnv(in); got != want {
			t.Errorf("Fnv(%q) = %d, want %d", in, got, want)
		}
	}
}
