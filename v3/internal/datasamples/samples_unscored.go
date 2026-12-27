package datasamples

import "strings"

var

// doneWords name a date work is handed in or finished on.
doneWords = []string{"submitted", "handed_in", "turned_in", "completed", "done", "finished"}

// doneDate reports whether column is a date its row's work is handed
// in or finished on: submitted_on, completed_at.
func doneDate(column *DatabaseColumn) bool {
	return column != nil && dateType(column.Type) && nameHasAny(strings.ToLower(column.Name), doneWords) // headings_typed.go, name_words.go
}

// scoreColumns are table's stored number columns holding a mark or a
// result, when it has a done date; nil otherwise.
func scoreColumns(table *DatabaseTable) []*DatabaseColumn {
	if table == nil || !hasDoneDate(table) {
		return nil
	}
	var scores []*DatabaseColumn
	for _, column := range table.Columns {
		if column == nil || !numberType(column.Type) {
			continue
		}
		if scoreColumn(strings.ToLower(column.Name)) { // property.go
			scores = append(scores, column)
		}
	}
	return scores
}

// hasDoneDate reports whether table has a done date.
func hasDoneDate(table *DatabaseTable) bool {
	for _, column := range table.Columns {
		if doneDate(column) {
			return true
		}
	}
	return false
}

// numberType reports whether a column's type holds a number.
func numberType(kind string) bool {
	switch NormalizeDatabaseType(kind) {
	case "integer", "real":
		return true
	}
	return false
}

// settleUnscored empties row's scores while its done date is empty:
// a generated grade not handed in has no mark.
func settleUnscored(table *DatabaseTable, row map[string]any) {
	scores := scoreColumns(table)
	if len(scores) == 0 || row == nil {
		return
	}
	for _, column := range table.Columns {
		if doneDate(column) && emptySample(row, column.Name) {
			for _, score := range scores {
				if key, ok := sampleRowKey(row, score.Name); ok { // generator.go
					delete(row, key)
				}
			}
			return
		}
	}
}

// emptySample reports whether row holds nothing for column.
func emptySample(row map[string]any, column string) bool {
	key, ok := sampleRowKey(row, column)
	if !ok {
		return true
	}
	switch value := row[key].(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(value) == ""
	}
	return false
}
