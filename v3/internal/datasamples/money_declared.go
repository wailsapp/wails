package datasamples

import "strings"

const

// ColumnFormatMoney is a column's "format" when it was declared money.
ColumnFormatMoney = "money"

// declaredMoney reports whether column is a number column declared money.
func declaredMoney(column *DatabaseColumn) bool {
	if column == nil || !strings.EqualFold(strings.TrimSpace(column.Format), ColumnFormatMoney) {
		return false
	}
	kind := NormalizeDatabaseType(column.Type)
	return kind == "real" || kind == "integer"
}
