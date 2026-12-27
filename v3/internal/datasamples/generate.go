package datasamples

import (
	"slices"
	"strconv"
	"strings"
)

// maxRefusedTries bounds how often generateRecords makes a record again when
// the application would refuse the one it made.
const maxRefusedTries = 8

// sampleColumnOptions is what some of table's columns are picked from: the
// values Options.Values gives, the rows of the tables its references point
// at, and what the application is about.
func sampleColumnOptions(schema DatabaseSchema, table *DatabaseTable) map[string][]string {
	if table == nil {
		return nil
	}
	var out map[string][]string
	add := func(column, value string) {
		column, value = strings.TrimSpace(column), strings.TrimSpace(value)
		if column == "" || value == "" || table.Column(column) == nil {
			return
		}
		if out == nil {
			out = map[string][]string{}
		}
		if !slices.Contains(out[column], value) {
			out[column] = append(out[column], value)
		}
	}
	for column, values := range schema.values[table.Key()] {
		for _, value := range values {
			add(column, value)
		}
	}
	for _, column := range table.Columns {
		if target, ok := schema.ReferencedTable(column); ok && len(out[column.Name]) == 0 {
			for i := range target.SampleRows {
				add(column.Name, strconv.Itoa(i+1))
			}
		}
	}
	return regionOptions(schema, sampleDomainOptions(schema, table, out))
}

// generateRecords makes count more sample rows for table after existing, the
// rows of the tables it references read from schema, so they agree with
// them: an invoice's client's terms, a payment within what its invoice owes,
// an order at a seated party's table. A row the application would refuse is
// made again, as it would be saved after the rows before it.
func generateRecords(schema DatabaseSchema, table *DatabaseTable, existing []map[string]any, count int, refuses func(row map[string]any, before []map[string]any) bool) []map[string]any {
	options := sampleColumnOptions(schema, table)
	start := len(existing)
	context := newSampleContext(schema, table) // an invoice's client's terms
	rows := generateSampleRowsIn(context, table, start, count, options)
	settleOccupancyAfter(table, existing, rows, options) // one tenant in a unit at a time
	settleSampleCapacity(schema, table, existing, rows)
	settleSampleLinkedRows(schema, table, existing, rows)                             // an invoice's rows agree
	settleBelongsTo(schema, table, rows)                                              // a deal's contact works at its company
	settleEnrolledParts(schema, table, rows)                                          // a grade's course is one its student takes
	settleReferencedMax(schema, table, rows)                                          // a mark is out of its assignment's points
	settleSamples(schema, table, existing, rows, options)                             // a club's renewals and payments, a stockroom's orders
	rows = obeySettleSamples(schema, table, existing, rows)                           // jobs of accepted quotes, payments within what is owed
	settleStageReferences(schema, table, existing, rows)                              // an interview of an application at Interview
	rows = settleOneEach(schema, table, existing, rows)                               // one offer per application
	settleAfterParent(schema, table, rows)                                            // not offered before it applied
	settleSeats(schema, table, rows)                                                  // a party of four at a table for four
	settleVisitRows(schema, table, existing, rows)                                    // an order at a seated party's table
	settleNoShowThisWeek(schema, table, existing, rows, options)                      // a No-show this week
	settleMenu(newSampleRowIn(table, options), table, existing, rows, start, options) // appended dishes don't repeat existing ones
	settleWorkLines(table, rows)                                                      // a quote's lines read Labour, Materials
	rows = settleBilledRows(&schema, table, existing, rows)                           // each job billed once
	if refuses == nil {
		return rows
	}
	// The application's checks and rules, those reading other records too,
	// in the order the rows are saved.
	before := slices.Clone(existing)
	var kept []map[string]any
	next := start + count // a record made again takes the next unused place, so it repeats none
	for _, row := range rows {
		for try := 0; row != nil && refuses(row, before) && try < maxRefusedTries; try++ {
			row = regenerateRecord(schema, table, context, before, next, options)
			next++
		}
		if row == nil || refuses(row, before) {
			continue // no row of this table's fits what it saves
		}
		kept = append(kept, row)
		before = append(before, row)
	}
	return kept
}

// regenerateRecord makes one row again, settled as generateRecords settles
// rows, for a row the application refused.
func regenerateRecord(schema DatabaseSchema, table *DatabaseTable, context *sampleContext, before []map[string]any, index int, options map[string][]string) map[string]any {
	more := generateSampleRowsIn(context, table, index, 1, options)
	if len(more) == 0 {
		return nil
	}
	settleSampleCapacity(schema, table, before, more)
	settleRegenerated(schema, table, more)             // its contact at its company, its course one its student takes
	settleReferencedMax(schema, table, more)           // out of its assignment's points too
	settleStageReferences(schema, table, before, more) // an accepted offer on a hired row none other is on
	if more = settleOneEach(schema, table, before, more); len(more) == 0 {
		return nil // no application has room for another offer
	}
	settleAfterParent(schema, table, more)                                          // not offered before it applied
	settleSeats(schema, table, more)                                                // at a table with room
	settleVisitRows(schema, table, before, more)                                    // at a visit of its own
	settleMenu(newSampleRowIn(table, options), table, before, more, index, options) // a dish not already on the menu
	return more[0]
}

// SampleDatabaseRows is every table's sample rows as the application shows
// them, by table key, with the computed columns the schema's compute works
// out (none without one).
func (s DatabaseSchema) SampleDatabaseRows() map[string]DatabaseRows {
	out := map[string]DatabaseRows{}
	for _, table := range s.Tables {
		if table == nil {
			continue
		}
		var data DatabaseRows
		for _, column := range table.Columns {
			if column != nil {
				data.Columns = append(data.Columns, column.Name)
			}
		}
		var computed []map[string]any
		if s.compute != nil && len(table.Computed) > 0 {
			computed = s.compute(table, table.SampleRows)
			for _, column := range table.Computed {
				if column != nil {
					data.Columns = append(data.Columns, column.Name)
				}
			}
		}
		for i, row := range table.SampleRows {
			cells := make([]string, 0, len(data.Columns))
			for _, column := range table.Columns {
				if column != nil {
					cells = append(cells, cellText(sampleRowValue(row, column.Name)))
				}
			}
			if computed != nil {
				for _, column := range table.Computed {
					if column == nil {
						continue
					}
					var value any
					if i < len(computed) {
						value = computed[i][column.Name]
					}
					cells = append(cells, cellText(value))
				}
			}
			data.IDs = append(data.IDs, int64(i+1))
			data.Rows = append(data.Rows, cells)
		}
		out[table.Key()] = data
	}
	return out
}

// cellText is a value as a cell's text.
func cellText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return "0"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	}
	if n, ok := sampleNumber(value); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return ""
}

// settleBilledRows settles rows, which follow existing, so that each piece of
// work is billed once (settleBilledOnce), as the source Constructor did after
// every generation, and gives them back.
func settleBilledRows(schema *DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) []map[string]any {
	saved := table.SampleRows
	table.SampleRows = append(slices.Clone(existing), rows...)
	settleBilledOnce(schema, table, len(existing))
	rows = table.SampleRows[len(existing):]
	table.SampleRows = saved
	return rows
}
