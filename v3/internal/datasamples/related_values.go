package datasamples

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"strings"
)

// referenceTo is child's one reference column to parent: nil with no such
// column, and every such column when there are several.
func referenceTo(schema *DatabaseSchema, child, parent *DatabaseTable) (only *DatabaseColumn, all []*DatabaseColumn) {
	if schema == nil || child == nil || parent == nil {
		return nil, nil
	}
	for _, column := range child.Columns {
		if target, ok := schema.ReferencedTable(column); ok && target == parent {
			all = append(all, column)
		}
	}
	if len(all) == 1 {
		return all[0], all
	}
	return nil, all
}

// relatedColumnKnown reports whether table has the column name, or name is
// id.
func relatedColumnKnown(table *DatabaseTable, name string) bool {
	return strings.EqualFold(name, "id") || table.ReadColumn(name) != nil // computed columns too
}

// relatedExpressionTypes is what columnExpressionTypes doesn't know of a
// name over table's rows: a referenced row's column, or a related table's
// values (a List).
func relatedExpressionTypes(schema *DatabaseSchema, table *DatabaseTable, path []string, depth int) (expr.Type, bool) {
	if schema == nil || table == nil || len(path) == 0 || depth > 3 {
		return expr.Any, false
	}
	if path[0] == expr.RowRoot {
		return relatedRowTypes(schema, table, path[1:], depth) // related_values_rows.go
	}
	if path[0] == expr.TableRoot {
		return tableColumnType(schema, path[1:], depth) // related_values_table.go
	}
	if len(path) >= 2 {
		if column := table.Column(path[0]); column.IsReference() {
			target, ok := schema.ReferencedTable(column)
			if !ok {
				return expr.Any, false
			}
			return columnExpressionTypesDepth(schema, target, depth+1)(path[1:])
		}
	}
	child, ok := schema.Table(path[0])
	if !ok || len(path) > 2 && !relatedThroughReference(schema, child, path[1:]) { // related_values_link.go
		return expr.Any, false
	}
	if reference, _ := referenceTo(schema, child, table); reference == nil {
		return expr.Any, false
	}
	if len(path) == 2 && !relatedColumnKnown(child, path[1]) {
		return expr.Any, false
	}
	return expr.ListType, true
}
