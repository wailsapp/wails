package datasamples

import (
	"maps"
	"math"
	"testing"
)

// unnamedReferences are reference values that name no row of a one-row
// table: too large for an int, not a number, below 1, or past the end.
var unnamedReferences = []float64{1e30, -1e30, math.Inf(1), math.Inf(-1), math.NaN(), 0, 0.5, -3, 2}

// TestAReferenceThatNamesNoRowFindsNone: a sample reference too large for
// an int, or one that isn't a number, below 1 or past the last row, names
// no row. Converting such a value to an int gave an index past the rows on
// amd64, and the sample generator panicked.
func TestAReferenceThatNamesNoRowFindsNone(t *testing.T) {
	target := &DatabaseTable{Name: "rooms", Columns: []*DatabaseColumn{{Name: "seats", Type: "integer"}, {Name: "opened_on", Type: "date"}}}
	target.SampleRows = []map[string]any{{"seats": 4.0, "opened_on": "2026-03-01"}}
	seats := target.Columns[0]
	for _, id := range unnamedReferences {
		if k, ok := sampleRowIndex(id, len(target.SampleRows)); ok {
			t.Errorf("reference %v is row index %d of 1", id, k)
		}
		if v, ok := referencedValue(target, id, "seats"); ok {
			t.Errorf("reference %v reads %v", id, v)
		}
		if v := clubCell(target.SampleRows, id, seats); v != nil {
			t.Errorf("reference %v's cell is %v", id, v)
		}
		if row, ok := obeyRow(target, id); ok {
			t.Errorf("reference %v is row %v", id, row)
		}
		if day, ok := rowDay(target, id); ok {
			t.Errorf("reference %v last moved on %v", id, day)
		}
	}
	// A reference that names the row still finds it, a fraction by its
	// whole part as before.
	for _, id := range []float64{1, 1.5} {
		if k, ok := sampleRowIndex(id, 1); !ok || k != 0 {
			t.Errorf("reference %v is row index %d (%v), want 0", id, k, ok)
		}
		if v, ok := referencedValue(target, id, "seats"); !ok || v != 4 {
			t.Errorf("reference %v reads %v (%v), want 4", id, v, ok)
		}
	}
	if row, ok := obeyRow(target, 1.5); ok {
		t.Errorf("a fraction names row %v for a rule", row)
	}
	if day, ok := rowDay(target, 1); !ok || day.Format("2006-01-02") != "2026-03-01" {
		t.Errorf("row 1 last moved on %v (%v)", day, ok)
	}
}

// TestRenewalsOfAMemberThatIsNoRowSettle: renewals whose member reference
// is 0, negative or too large for an int settle as renewals of no member.
// A key of "0" or "-3" counted back from -1 and indexed before the start
// of the renewal offsets.
func TestRenewalsOfAMemberThatIsNoRowSettle(t *testing.T) {
	setRuleNow(t, walkthroughDay)
	schema := clubProject(t, "Membership club", 5,
		"plans: name, monthly_price real",
		"members: name, email, joined_on, plan",
		"renewals: member, plan, starts_on, ends_on")
	club, ok := readClub(schema, sampleDomainClub)
	if !ok {
		t.Fatal("no club")
	}
	renewals, _ := schema.Table("renewals")
	var rows []map[string]any
	for i, id := range unnamedReferences {
		row := maps.Clone(renewals.SampleRows[i%len(renewals.SampleRows)])
		row["member"] = id
		rows = append(rows, row)
	}
	club.settleRenewals(schema, renewals, rows)
	for i, row := range rows {
		if row["starts_on"] == nil || row["ends_on"] == nil {
			t.Errorf("renewal %d of member %v has no term: %v", i, unnamedReferences[i], row)
		}
	}
}

// TestPaymentsOfAReferenceThatIsNoRowPayNothing: a payment whose
// reference names no row of what it pays leaves what is left alone.
func TestPaymentsOfAReferenceThatIsNoRowPayNothing(t *testing.T) {
	ref, amount := &DatabaseColumn{Name: "invoice"}, &DatabaseColumn{Name: "amount", Type: "real"}
	var rows []map[string]any
	for _, id := range unnamedReferences {
		rows = append(rows, map[string]any{"invoice": id, "amount": 10.0})
	}
	left := []float64{25}
	capPayments(rows, ref, amount, left)
	if left[0] != 25 {
		t.Errorf("payments of no invoice left %v of 25", left[0])
	}
}
