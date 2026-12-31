package expr

import "testing"

// workdays counts spans longer than a time.Duration holds: 400 years are
// 146097 days, 20871 whole weeks, so 104355 Monday-to-Friday days.
func TestWorkdaysCountsSpansOfCenturies(t *testing.T) {
	for src, want := range map[string]float64{
		"workdays('1600-01-01', '1999-12-31')":                          104355,
		"workdays('1999-12-31', '1600-01-01')":                          -104355,
		"workdays('1600-01-01', '1999-12-31', 'Mon-Thu')":               83484,
		"workdays('1600-01-01', '1999-12-31', 'Mon-Fri', '1999-12-31')": 104354,
		"workdays('2026-05-17', '2026-05-21')":                          4,
	} {
		parsed, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parsed.Eval(env(nil)); err != nil || got != want {
			t.Errorf("%s = %#v, %v; want %v", src, got, err, want)
		}
	}
}
