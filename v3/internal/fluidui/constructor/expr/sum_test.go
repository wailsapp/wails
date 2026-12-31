package expr

import (
	"math"
	"testing"
)

// TestSumsAddAsSQLiteDoes: sum() and avg() keep what each addition
// rounds away, as SQLite's do, so pence add up: 0.1 + 0.2 + 0.3 is 0.6,
// an invoice of 0.6 paid by them owes exactly 0, and ten payments of 0.1
// are 1. An overflowed error leaves the plain sum.
func TestSumsAddAsSQLiteDoes(t *testing.T) {
	sixTenths := 0.6
	cases := []struct {
		expression string
		want       float64
	}{
		{"sum(0.1, 0.2, 0.3)", 0.6},
		{"0.6 - sum(0.1, 0.2, 0.3)", 0},
		{"sum(0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1)", 1},
		{"avg(0.1, 0.2, 0.3)", sixTenths / 3},
		{"sum(1e308, 1e308, -1e308)", math.Inf(1)},
	}
	for _, c := range cases {
		e, err := Parse(c.expression)
		if err != nil {
			t.Fatal(err)
		}
		got, err := e.Eval(nil)
		if err != nil {
			t.Fatalf("%s: %v", c.expression, err)
		}
		if got != c.want {
			t.Errorf("%s = %v, want %v", c.expression, got, c.want)
		}
	}
	if got := compensatedSum([]float64{math.MaxFloat64, math.MaxFloat64, 1}); !math.IsInf(got, 1) {
		t.Errorf("an overflowed sum is %v", got)
	}
}
