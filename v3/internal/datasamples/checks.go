package datasamples

import "slices"

// sampleSavedOrderColumn is the column table's rows were saved in order of:
// a ledger's date, else a created stamp; nil for row order.
func sampleSavedOrderColumn(table *DatabaseTable, ledger *sampleLedger) *DatabaseColumn {
	if ledger != nil && ledger.date != nil {
		return ledger.date
	}
	for _, column := range table.Columns {
		if column == nil {
			continue
		}
		switch NormalizeDatabaseType(column.Type) {
		case "date", "datetime":
			if sampleStampColumn(column) && column.OnUpdate == "" {
				return column
			}
		}
	}
	return nil
}

// sampleSavedOrder is rows' indexes in the order they were saved: oldest first by
// the saved-order column, ties and undated rows in row order.
func sampleSavedOrder(stamp *DatabaseColumn, rows []map[string]any) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	if stamp == nil {
		return order
	}
	when := func(row map[string]any) (int64, bool) {
		text, _ := sampleRowValue(row, stamp.Name).(string)
		at, ok := sampleParseDate(text)
		return at.UnixNano(), ok
	}
	slices.SortStableFunc(order, func(a, b int) int {
		ta, okA := when(rows[a])
		tb, okB := when(rows[b])
		switch {
		case okA && okB && ta != tb:
			if ta < tb {
				return -1
			}
			return 1
		case okA != okB:
			if okA {
				return -1
			}
			return 1
		}
		return b - a // the same moment: the later row in the list is older
	})
	return order
}
