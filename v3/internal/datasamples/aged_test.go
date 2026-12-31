package datasamples

import (
	"strings"
	"testing"
)

// TestOlderRowsMostlyReachTheirOutcome: past the first cycle the rows take the last step now
// and then, a negative outcome now and then, and mostly the positive one;
// every choice is still seen.
func TestOlderRowsMostlyReachTheirOutcome(t *testing.T) {
	choices := []string{"Lead", "Qualified", "Proposal", "Won", "Lost"}
	var got []string
	for i := range 17 {
		pick, ok := agedPick(choices, i)
		if !ok {
			t.Fatalf("row %d: not aged", i)
		}
		got = append(got, choices[pick])
	}
	if want := "Lead,Qualified,Proposal,Won,Lost,Proposal,Won,Lost,Won,Proposal,Won,Won,Lost,Won,Won,Proposal,Won"; strings.Join(got, ",") != want {
		t.Errorf("deals read %s, want %s", strings.Join(got, ","), want)
	}
	for _, choices := range [][]string{{"Won", "Lost"}, {"Booked", "Waitlisted", "Cancelled"}, {"Low", "Medium", "High"}, {"Paid", "Draft", "Sent"}} {
		if _, ok := agedPick(choices, 7); ok {
			t.Errorf("%v follows age", choices)
		}
	}
}
