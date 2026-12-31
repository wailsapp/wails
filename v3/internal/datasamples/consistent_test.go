package datasamples

import (
	"fmt"
	"testing"
	"time"
)

// samples round 7. Tests fix the day (walkthroughDay, Wednesday 18 March
// 2026, 10:30).

// leaseDay reads a sample date or datetime cell as its day.
func leaseDay(t *testing.T, cell any) time.Time {
	t.Helper()
	at, ok := sampleParseDate(fmt.Sprint(cell))
	if !ok {
		t.Fatalf("%v isn't a date", cell)
	}
	return linkedDay(at)
}

// leaseLeases checks no two of tenants' leases in the same unit share a
// day, and returns how many units they live in.
func leaseLeases(t *testing.T, what string, tenants []map[string]any) int {
	t.Helper()
	units := map[string][][2]time.Time{}
	for i, row := range tenants {
		from, to := leaseDay(t, row["lease_start"]), leaseDay(t, row["lease_end"])
		if to.Before(from) {
			t.Errorf("%s: tenant %d's lease runs %s to %s", what, i, from.Format(time.DateOnly), to.Format(time.DateOnly))
		}
		unit := fmt.Sprint(row["unit"])
		for _, other := range units[unit] {
			if !from.After(other[1]) && !other[0].After(to) {
				t.Errorf("%s: tenant %d's lease in unit %s, %s to %s, overlaps %s to %s", what, i, unit, from.Format(time.DateOnly), to.Format(time.DateOnly), other[0].Format(time.DateOnly), other[1].Format(time.DateOnly))
			}
		}
		units[unit] = append(units[unit], [2]time.Time{from, to})
	}
	return len(units)
}
