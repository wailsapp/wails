package datasamples

// settleSampleLinkedRows makes rows (following existing) of table agree with
// the tables they name (see above).
func settleSampleLinkedRows(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) {
	type link struct {
		column *DatabaseColumn
		target *DatabaseTable
	}
	var links []link
	for _, column := range table.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		if target, ok := schema.ReferencedTable(column); ok && target.Key() != table.Key() && len(target.SampleRows) > 0 {
			links = append(links, link{column, target})
		}
	}
	anchored := map[*DatabaseColumn]bool{}
	for _, l := range links {
		if l.column.Unique || sampleTableKind(l.target) != sampleKindInvoice {
			continue
		}
		anchored[l.column] = true
		plan := invoicePlan(len(l.target.SampleRows), len(existing)+len(rows)) // one to three each
		for position, row := range rows {
			if id := plan[len(existing)+position]; id > 0 {
				row[l.column.Name] = float64(id)
			}
		}
		if !workFollows(schema, table, l.target) {
			settleWorkDates(table, l.column, l.target, rows) // worked before it was issued; a job of a quote is after it
		}
	}
	for _, keep := range links {
		if !anchored[keep.column] {
			continue
		}
		for _, adjust := range links {
			if adjust.column == keep.column || anchored[adjust.column] || adjust.column.Unique {
				continue
			}
			via, by := sharedReference(schema, adjust.target, keep.target)
			if via == nil {
				continue
			}
			used := map[float64]int{}
			for _, row := range rows {
				want, ok := referencedValue(keep.target, row[keep.column.Name], by.Name)
				if !ok {
					continue
				}
				if have, ok := referencedValue(adjust.target, row[adjust.column.Name], via.Name); ok && have == want {
					continue
				}
				var candidates []float64
				for i, other := range adjust.target.SampleRows {
					if value, ok := sampleNumber(other[via.Name]); ok && value == want {
						candidates = append(candidates, float64(i+1))
					}
				}
				if len(candidates) == 0 {
					continue
				}
				row[adjust.column.Name] = candidates[used[want]%len(candidates)]
				used[want]++
			}
		}
	}
}

// sharedReference is the pair of reference columns, one in a and one
// in b, that name the same table (a project's client and an invoice's
// client), or nils.
func sharedReference(schema DatabaseSchema, a, b *DatabaseTable) (*DatabaseColumn, *DatabaseColumn) {
	for _, ca := range a.Columns {
		if ca == nil || !ca.IsReference() {
			continue
		}
		ta, ok := schema.ReferencedTable(ca)
		if !ok {
			continue
		}
		for _, cb := range b.Columns {
			if cb == nil || !cb.IsReference() {
				continue
			}
			if tb, ok := schema.ReferencedTable(cb); ok && tb.Key() == ta.Key() {
				return ca, cb
			}
		}
	}
	return nil, nil
}

// referencedValue is the number column holds in the sample row of
// target that id (a reference's value, counted from 1) names.
func referencedValue(target *DatabaseTable, id any, column string) (float64, bool) {
	n, ok := sampleNumber(id)
	k, named := sampleRowIndex(n, len(target.SampleRows))
	if !ok || !named {
		return 0, false
	}
	return sampleNumber(target.SampleRows[k][column])
}
