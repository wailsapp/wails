package stage

import "testing"

func TestPortalMotionPreferenceParsing(t *testing.T) {
	for _, tt := range []struct {
		input         string
		reduce, valid bool
	}{
		{"(<uint32 0>,)", false, true},
		{"(<uint32 1>,)\n", true, true},
		{"(<uint32 7>,)", false, true},
		{"(<uint32 -1>,)", false, false},
		{"(<true>,)", false, false},
		{"(<uint32 4294967296>,)", false, false},
		{"error: unavailable", false, false},
	} {
		got, err := parsePortalMotion(tt.input)
		if got != tt.reduce || (err == nil) != tt.valid {
			t.Fatalf("%q: reduced=%v err=%v", tt.input, got, err)
		}
	}
}
