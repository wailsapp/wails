package datasamples

import (
	"slices"
	"testing"
)

// TestInvoiceRowsKeepTogether: invoices get one row each while there are no more
// rows than invoices, then one to three each, an invoice's rows together.
func TestInvoiceRowsKeepTogether(t *testing.T) {
	cases := []struct {
		invoices, total int
		want            []int
	}{
		{5, 5, []int{1, 2, 3, 4, 5}},
		{5, 3, []int{1, 2, 3}},
		{5, 8, []int{1, 1, 2, 3, 3, 4, 4, 5}},
		{5, 10, []int{1, 1, 1, 2, 3, 3, 3, 4, 4, 5}},
		{2, 7, []int{1, 1, 1, 2, 2, 2, 0}},
		{0, 3, []int{0, 0, 0}},
	}
	for _, c := range cases {
		if got := invoicePlan(c.invoices, c.total); !slices.Equal(got, c.want) {
			t.Errorf("%d rows for %d invoices: %v, want %v", c.total, c.invoices, got, c.want)
		}
	}
	for invoices := 1; invoices <= 12; invoices++ {
		for total := invoices + 1; total <= 3*invoices; total++ {
			counts := map[int]int{}
			for _, id := range invoicePlan(invoices, total) {
				counts[id]++
			}
			sizes := map[int]bool{}
			for id := 1; id <= invoices; id++ {
				if counts[id] < 1 || counts[id] > 3 {
					t.Fatalf("%d rows for %d invoices: invoice %d has %d", total, invoices, id, counts[id])
				}
				sizes[counts[id]] = true
			}
			if invoices > 1 && len(sizes) < 2 && total < 3*invoices {
				t.Errorf("%d rows for %d invoices: every invoice has %v rows", total, invoices, sizes)
			}
		}
	}
}
