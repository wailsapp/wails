package datasamples

// computedDates are table's computed date and datetime columns that
// aren't themselves completion dates, in order.
func computedDates(table *DatabaseTable) []*DatabaseColumn {
	if table == nil || len(table.Computed) == 0 {
		return nil
	}
	schema := DatabaseSchema{Tables: []*DatabaseTable{table}}
	var out []*DatabaseColumn
	for _, c := range table.Computed {
		if c == nil || completionDateName(c.Name) {
			continue
		}
		if kind := ComputedColumnKind(&schema, table, c); kind == "date" || kind == "datetime" {
			out = append(out, c)
		}
	}
	return out
}

// hasComputedDate reports whether table has a computed date that can
// stand as the date a person sets beside an end date (endColumn).
func hasComputedDate(table *DatabaseTable) bool {
	return len(computedDates(table)) > 0
}
