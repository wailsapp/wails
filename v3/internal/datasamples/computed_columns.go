package datasamples

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"strings"
)

// ComputedColumn is the computed column of t named name, case-insensitively,
// or nil.
func (t *DatabaseTable) ComputedColumn(name string) *DatabaseColumn {
	if t == nil {
		return nil
	}
	name = strings.TrimSpace(name)
	for _, column := range t.Computed {
		if column != nil && strings.EqualFold(column.Name, name) {
			return column
		}
	}
	return nil
}

// ReadColumn is the column of t named name that a read can use: a stored
// column, else a computed one, else nil.
func (t *DatabaseTable) ReadColumn(name string) *DatabaseColumn {
	if column := t.Column(name); column != nil {
		return column
	}
	return t.ComputedColumn(name)
}

// computedColumnTypeDepth is the expression type of computed column c of
// table: what its expression computes, checked against the table's columns,
// its other computed columns and its related tables. A computed column that
// reads itself, directly or through others, stops at depth.
func computedColumnTypeDepth(schema *DatabaseSchema, table *DatabaseTable, c *DatabaseColumn, depth int) expr.Type {
	if depth > 6 {
		return expr.Any
	}
	parsed, err := parseRowExpression("computed", c.Computed)
	if err != nil || parsed == nil {
		return expr.Any
	}
	t, err := parsed.Check(columnExpressionTypesDepth(schema, table, depth+1))
	if err != nil {
		return expr.Any
	}
	return t
}

// ComputedColumnKind is the column type computed column c of table reads as:
// "real" for a number, "date" for a date, "boolean" for yes or no, "text"
// otherwise.
func ComputedColumnKind(schema *DatabaseSchema, table *DatabaseTable, c *DatabaseColumn) string {
	return computedTypeKind(computedColumnTypeDepth(schema, table, c, 0))
}

func computedTypeKind(t expr.Type) string {
	switch t {
	case expr.NumberType:
		return "real"
	case expr.DateType:
		return "date"
	case expr.Bool:
		return "boolean"
	}
	return "text"
}
