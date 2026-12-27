package datasamples

import "strings"

const

// ColumnTypeReference is the column type of a reference to another table.
ColumnTypeReference = "reference"

// IsReference reports whether the column refers to another table's rows.
func (c *DatabaseColumn) IsReference() bool {
	return c != nil && NormalizeDatabaseType(c.Type) == ColumnTypeReference
}

// ReferencedTable is the declared table a reference column points at.
func (s DatabaseSchema) ReferencedTable(c *DatabaseColumn) (*DatabaseTable, bool) {
	if !c.IsReference() {
		return nil, false
	}
	return s.Table(strings.TrimSpace(c.References))
}

// nearestName is the nearest candidate to name (nearest_names.go); ""
// when none is near.
func nearestName(name string, candidates []string) string {
	if near := nearestNames(name, candidates, nil); len(near) > 0 {
		return near[0]
	}
	return ""
}
