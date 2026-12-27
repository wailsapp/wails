package datasamples

// IsLinkTable reports whether table links other tables' rows: it has two
// or more reference columns.
func IsLinkTable(table *DatabaseTable) bool {
	return len(tableReferenceColumns(table)) >= 2
}

func tableReferenceColumns(table *DatabaseTable) []*DatabaseColumn {
	if table == nil {
		return nil
	}
	var out []*DatabaseColumn
	for _, column := range table.Columns {
		if column.IsReference() {
			out = append(out, column)
		}
	}
	return out
}
