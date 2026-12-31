package expr

import "testing"

// add_hours rounds once, to the minute or second it writes: 29.88 seconds
// on is still 07:00, not 30 seconds rounded up to 07:01.
func TestAddHoursRoundsOnceToTheMinute(t *testing.T) {
	for src, want := range map[string]string{
		"add_hours(created_at, 0.0083)":    "2026-03-18 07:00",
		"add_hours(created_at, 0.0084)":    "2026-03-18 07:01",
		"add_hours(created_secs, 0.00013)": "2026-03-18 07:00:00",
		"add_hours(created_secs, 0.00014)": "2026-03-18 07:00:01",
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(addHoursEnv); err != nil || got != want {
			t.Fatalf("%s = %#v, %v; want %s", src, got, err, want)
		}
	}
}
