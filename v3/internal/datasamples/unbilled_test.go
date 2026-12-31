package datasamples

import (
	"testing"
)

// childSums is what each row of parent (by id) adds up to in child's
// column, through child's reference ref.
func childSums(t *testing.T, schema DatabaseSchema, child, ref, column string) map[float64]float64 {
	t.Helper()
	out := map[float64]float64{}
	for _, row := range sampleRowsOf(t, schema, child) {
		out[sampleNumberOf(row[ref])] += sampleNumberOf(row[column])
	}
	return out
}

// TestAnInvoiceBillsWorkNotYetBilled: the work an invoice that would bill a job twice
// takes instead is done before under way, under way before planned, never
// cancelled, never a quote's (whose invoices add up to the quote's total)
// and never billed.
func TestAnInvoiceBillsWorkNotYetBilled(t *testing.T) {
	status := &DatabaseColumn{Name: "status", Type: "text", Choices: []string{"Scheduled", "In progress", "Done", "Cancelled"}}
	via := &DatabaseColumn{Name: "quote", Type: ColumnTypeReference}
	work := &DatabaseTable{ID: "jobs", Columns: []*DatabaseColumn{via, status}}
	for _, c := range []struct {
		rows   []map[string]any
		billed map[float64]int
		want   float64
	}{
		{[]map[string]any{{"status": "Scheduled"}, {"status": "In progress"}, {"status": "Done"}}, nil, 3},
		{[]map[string]any{{"status": "Scheduled"}, {"status": "In progress"}, {"status": "Done"}}, map[float64]int{3: 1}, 2},
		{[]map[string]any{{"status": "Scheduled"}, {"quote": 1.0, "status": "In progress"}}, nil, 1},
		{[]map[string]any{{"status": "Cancelled"}, {"status": "Scheduled"}}, nil, 2},
		{[]map[string]any{{"status": "Cancelled"}, {"quote": 2.0, "status": "Done"}}, nil, 0},
	} {
		work.SampleRows = c.rows
		if got := firstUnbilled(work, status, via, c.billed); got != c.want {
			t.Errorf("%v billed %v: picked %v, want %v", c.rows, c.billed, got, c.want)
		}
	}
}
