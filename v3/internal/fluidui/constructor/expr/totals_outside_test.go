package expr

import (
	"slices"
	"strings"
	"testing"
)

func TestNamesOutsideTotals(t *testing.T) {
	cases := []struct {
		src     string
		outside []string
		totals  bool
	}{
		{"count(attendees where session = form.session and status = 'Booked') > form.session.capacity", []string{"form.session.capacity"}, true},
		{"form.qty > sum(movements.qty where product = form.product and direction = 'In')", []string{"form.qty"}, true},
		{"count(attendees) > 100", nil, true},
		{"sum(movements.qty) < form.qty", []string{"form.qty"}, true},
		{"room = form.room and start < form.end", []string{"room", "form.room", "start", "form.end"}, false},
		{"max(form.qty) > 3", []string{"form.qty"}, false},
		{"this.qty <= 0", []string{"this.qty"}, false},
	}
	for _, c := range cases {
		e, err := Parse(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		var got []string
		for _, path := range e.NamesOutsideTotals() {
			got = append(got, strings.Join(path, "."))
		}
		if !slices.Equal(got, c.outside) {
			t.Errorf("%s: outside %v, want %v", c.src, got, c.outside)
		}
		if e.HasTotals() != c.totals {
			t.Errorf("%s: HasTotals %v, want %v", c.src, e.HasTotals(), c.totals)
		}
	}
}
