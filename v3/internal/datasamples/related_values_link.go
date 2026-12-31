package datasamples

import "strings"

// relatedThroughReference reports whether path, read on each row of child,
// reads through child's reference columns to a column (or id) of the row
// they refer to, at most three references deep.
func relatedThroughReference(schema *DatabaseSchema, child *DatabaseTable, path []string) bool {
	table := child
	for depth := 0; len(path) >= 2 && depth < 3; depth++ {
		column := table.Column(path[0])
		if !column.IsReference() {
			return false
		}
		target, ok := schema.ReferencedTable(column)
		if !ok {
			return false
		}
		table, path = target, path[1:]
	}
	return len(path) == 1 && (strings.EqualFold(path[0], "id") || table.ReadColumn(path[0]) != nil)
}
