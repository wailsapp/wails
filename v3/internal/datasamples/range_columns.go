package datasamples

import "strings"

// checkRangeColumns are table's start and end date or datetime columns
// (starts and ends, starts_at and ends_at, check_in and check_out, …),
// named as sample rows read a range (sense.go).
func checkRangeColumns(table *DatabaseTable) (start, end *DatabaseColumn, ok bool) {
	if table == nil {
		return nil, nil, false
	}
	byName := map[string]*DatabaseColumn{}
	for _, c := range table.Columns {
		if c != nil && checkDateType(c.Type) {
			byName[strings.ToLower(c.Name)] = c
		}
	}
	for _, c := range table.Columns {
		if c == nil || byName[strings.ToLower(c.Name)] == nil {
			continue
		}
		if s := sampleRangeStart(strings.ToLower(c.Name), byName); s != nil && s != c {
			return s, c, true
		}
	}
	return nil, nil, false
}

// checkDateType reports whether a column of kind holds dates or times.
func checkDateType(kind string) bool {
	switch NormalizeDatabaseType(kind) {
	case "date", "datetime":
		return true
	}
	return false
}
