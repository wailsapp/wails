package datasamples

import (
	"slices"
	"strings"
)

var (
	sampleCapacityWaitWords = []string{"waitlisted", "waitlist", "wait listed", "wait-listed", "waiting list", "on waitlist", "on the waitlist"}
)

var (
	sampleCapacityFullWords = []string{"full", "sold out", "fully booked", "overbooked", "no places"}
)

var

// sampleCancelledWords are status values of a row that takes no place.
sampleCancelledWords = outcomeRoleWords(outcomeCancelled)

var

// sampleCapacityColumnWords name how many rows a referenced row has room
// for.
sampleCapacityColumnWords = []string{"capacity", "seats", "places", "spaces", "spots", "slots", "max_attendees", "max_people", "max_guests", "limit"}

const

// sampleCheckRetries is how many later positions a row that fails a check is
// generated again from before it is dropped.
sampleCheckRetries = 6

// sampleStatusIn reports whether value is one of words.
func sampleStatusIn(value string, words []string) bool {
	return slices.Contains(words, strings.ToLower(strings.TrimSpace(value)))
}

type

// sampleCapacity is how a table's status follows a referenced row's
// capacity: status values that take a place (booked) or wait for one, the
// reference, and the referenced table's capacity column.
sampleCapacity struct {
	status    *DatabaseColumn
	booked    string
	wait      string // "" when the status has no waiting value
	reference *DatabaseColumn
	target    *DatabaseTable
	capacity  *DatabaseColumn
}

// settleSampleCapacity makes rows' capacity-dependent statuses true: rows
// follow existing, in the order they were saved (list order
// before), as a seeding app inserts them.
func settleSampleCapacity(schema DatabaseSchema, table *DatabaseTable, existing, rows []map[string]any) {
	status, values := sampleCapacityStatus(table)
	if status == nil {
		return
	}
	c := sampleCapacity{status: status}
	for _, value := range values {
		if !sampleStatusIn(value, sampleCapacityWaitWords) && !sampleStatusIn(value, sampleCapacityFullWords) && !sampleStatusIn(value, sampleCancelledWords) {
			if c.booked == "" || strings.EqualFold(value, status.Default) {
				c.booked = value
			}
		}
		if c.wait == "" && sampleStatusIn(value, sampleCapacityWaitWords) {
			c.wait = value
		}
	}
	if c.booked == "" {
		return // every value depends on a total: nothing to give instead
	}
	for _, column := range table.Columns {
		if column == nil || !column.IsReference() {
			continue
		}
		target, ok := schema.ReferencedTable(column)
		if !ok || len(target.SampleRows) == 0 {
			continue
		}
		for _, tc := range target.Columns {
			if tc == nil {
				continue
			}
			kind := NormalizeDatabaseType(tc.Type)
			if (kind == "integer" || kind == "real") && sampleNameHas(sampleSnake(tc.Name), sampleCapacityColumnWords...) {
				c.reference, c.target, c.capacity = column, target, tc
				break
			}
		}
		if c.capacity != nil {
			break
		}
	}
	taken := map[float64]float64{}
	readable := c.capacity != nil && c.wait != ""
	for _, row := range existing {
		if readable {
			c.place(row, taken, false)
		}
	}
	// The oldest rows get the places, as a seeding app saving them in the
	// order they were made would give them: by a created stamp or a
	// ledger's date, oldest first (sampleSavedOrder).
	for _, i := range sampleSavedOrder(sampleSavedOrderColumn(table, sampleLedgerOf(table, nil)), rows) {
		row := rows[i]
		if readable {
			c.place(row, taken, true)
			continue
		}
		// No related total to follow: don't claim one.
		if value, _ := row[status.Name].(string); sampleStatusIn(value, sampleCapacityWaitWords) || sampleStatusIn(value, sampleCapacityFullWords) {
			row[status.Name] = ParseSampleInput(status, c.booked)
		}
	}
}

// place counts row's place in its referenced row, taken being the places
// each referenced row's earlier rows take; when change is true it turns a
// booking past the capacity into a waiting one, and a waiting one with
// room into a booking.
func (c sampleCapacity) place(row map[string]any, taken map[float64]float64, change bool) {
	value, _ := row[c.status.Name].(string)
	if sampleStatusIn(value, sampleCancelledWords) {
		return
	}
	id, ok := sampleNumber(row[c.reference.Name])
	k, named := sampleRowIndex(id, len(c.target.SampleRows))
	if !ok || !named {
		return
	}
	limit, ok := sampleNumber(sampleRowValue(c.target.SampleRows[k], c.capacity.Name))
	if !ok {
		return
	}
	waiting := sampleStatusIn(value, sampleCapacityWaitWords) || sampleStatusIn(value, sampleCapacityFullWords)
	full := taken[id] >= limit
	switch {
	case !change:
		if !waiting {
			taken[id]++
		}
	case waiting && !full:
		row[c.status.Name] = ParseSampleInput(c.status, c.booked)
		taken[id]++
	case !waiting && full:
		row[c.status.Name] = ParseSampleInput(c.status, c.wait)
	case !waiting:
		taken[id]++
	}
}

// sampleCapacityStatus is table's status column whose values include one
// that depends on a related total, and its values; nil when it has none.
func sampleCapacityStatus(table *DatabaseTable) (*DatabaseColumn, []string) {
	for _, column := range table.Columns {
		if column == nil {
			continue
		}
		values := column.ChoiceList()
		if slices.ContainsFunc(values, func(v string) bool {
			return sampleStatusIn(v, sampleCapacityWaitWords) || sampleStatusIn(v, sampleCapacityFullWords)
		}) {
			return column, values
		}
	}
	return nil, nil
}
