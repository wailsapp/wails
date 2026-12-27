package datasamples

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// referencedRow is the row a sample reference names, counted from 1.
func referencedRow(t *testing.T, schema DatabaseSchema, table string, id any) map[string]any {
	t.Helper()
	found, _ := schema.Table(table)
	n, ok := sampleNumber(id)
	if !ok || n < 1 || int(n) > len(found.SampleRows) {
		t.Fatalf("%s row %v doesn't exist", table, id)
	}
	return found.SampleRows[int(n)-1]
}

// sampleDate reads a sample date.
func sampleDate(t *testing.T, value any) time.Time {
	t.Helper()
	at, err := time.Parse(time.DateOnly, fmt.Sprint(value))
	if err != nil {
		t.Fatalf("date %v: %v", value, err)
	}
	return at
}

// TestRatesAreMoneyAndTermsAreDays: an hourly rate is money in the tens to hundreds, a
// day rate in hundreds, a tax rate a percentage and a rating no rate;
// payment terms are days around their default.
func TestRatesAreMoneyAndTermsAreDays(t *testing.T) {
	for _, c := range []struct {
		name string
		want float64
		ok   bool
	}{
		{"rate", 90, true}, {"hourly_rate", 90, true}, {"rate_per_hour", 90, true}, {"billing_rate", 90, true},
		{"day_rate", 450, true}, {"nightly_rate", 120, true}, {"tax_rate", 20, true}, {"interest_rate", 20, true},
		{"heart_rate", 72, true}, {"exchange_rate", 1.08, true}, {"rating", 0, false}, {"price", 0, false}, {"birth_rate", 0, false},
	} {
		if got, ok := rateValue(c.name, false, 0); ok != c.ok || got != c.want {
			t.Errorf("%s: %v %v, want %v %v", c.name, got, ok, c.want, c.ok)
		}
	}
	for _, c := range []struct {
		column *DatabaseColumn
		want   []float64
	}{
		{&DatabaseColumn{Name: "payment_terms_days", Type: "integer", Default: "30"}, []float64{30, 14, 30, 60, 30}},
		{&DatabaseColumn{Name: "terms", Type: "integer", Default: "45"}, []float64{45, 14, 45, 60, 45}},
		{&DatabaseColumn{Name: "net_days", Type: "integer"}, []float64{30, 14, 30, 60, 30}},
	} {
		var got []float64
		for index := range 5 {
			value, ok := termsValue(c.column, sampleSnake(c.column.Name), index)
			if !ok {
				t.Fatalf("%s isn't read as terms", c.column.Name)
			}
			got = append(got, value)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.column.Name, got, c.want)
		}
	}
	if _, ok := termsValue(&DatabaseColumn{Name: "payment_amount", Type: "real"}, "payment_amount", 0); ok {
		t.Error("a payment's amount read as terms")
	}
}
