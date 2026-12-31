package expr

import (
	"strings"
	"testing"
)

// TestUnguardedDateReads: the names a date function reads directly,
// outside an if or an and that tests them first, and outside totals.
func TestUnguardedDateReads(t *testing.T) {
	for _, c := range []struct {
		src  string
		want string
	}{
		{"add_months(last_done, every)", "last_done add_months, every add_months"},
		{"days(now.date, last_done)", "now.date days, last_done days"},
		{"if(not last_done, now.date, add_months(last_done, every))", "every add_months"},
		{"if(last_done, add_days(last_done, 7), now.date)", ""},
		{"if(unit = 'Months', add_months(last_done, every), add_days(last_done, every))", "last_done add_months, every add_months"},
		{"last_done and days(last_done, now.date) > 30", "now.date days"},
		{"days(last_done, now.date) > 30 and last_done", "last_done days, now.date days"},
		{"hours(starts_at, ends_at)", "starts_at hours, ends_at hours"},
		{"sum(volunteer_shifts.hours where days(shift.starts_at, now.monthEnd) >= 0)", ""},
		{"add_days(add_months(last_done, 1), 2)", "last_done add_months"},
		{"round(days(owner.joined, now.date) / 7)", "owner.joined days, now.date days"},
	} {
		parsed, err := Parse(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		var got []string
		for _, read := range parsed.UnguardedDateReads() {
			got = append(got, strings.Join(read.Path, ".")+" "+read.Func)
		}
		if strings.Join(got, ", ") != c.want {
			t.Errorf("%s: unguarded %q, want %q", c.src, strings.Join(got, ", "), c.want)
		}
	}
}
