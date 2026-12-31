package datasamples

// dateType reports whether a column's type holds a date.
func dateType(kind string) bool {
	switch NormalizeDatabaseType(kind) {
	case "date", "datetime":
		return true
	}
	return false
}
