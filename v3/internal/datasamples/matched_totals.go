package datasamples

import (
	"fmt"
	"strings"
)

// matchedReference is child as a matched total over parent's rows reads
// it: every row, so no reference column; problem when child refers to
// parent, whose totals read the rows that belong to the row.
func matchedReference(schema *DatabaseSchema, parent, child *DatabaseTable) (*DatabaseTable, *DatabaseColumn, string) {
	if _, all := referenceTo(schema, child, parent); len(all) > 0 {
		return child, nil, fmt.Sprintf("table %s refers to %s, so a total of it reads the rows that belong to this one", child.Key(), parent.Key())
	}
	return child, nil, ""
}

// matchedHint is how a total of child over parent's rows matches them
// when child has no reference to parent: the matches of their shared
// references (matchedPairs), or of one column child shares with parent.
func matchedHint(schema *DatabaseSchema, parent, child *DatabaseTable) string {
	if schema == nil || parent == nil || child == nil {
		return ""
	}
	where := ""
	if pairs := matchedPairs(*schema, parent, child); len(pairs) > 0 {
		where = matchedWhere(pairs)
	} else {
		for _, column := range child.Columns {
			if column != nil && parent.Column(column.Name) != nil {
				where = column.Name + " = this." + column.Name
				break
			}
		}
	}
	if where == "" {
		return fmt.Sprintf("; to total the %s that match this row, compare a column of theirs with this row's in a where, such as count(%s where <column> = this.<column>)", child.Key(), child.Key())
	}
	return fmt.Sprintf("; to total the %s that match this row, compare their columns with this row's: count(%s where %s)", child.Key(), child.Key(), where)
}

// matchedWhere is the where of a total matched on pairs.
func matchedWhere(pairs []matchedPair) string {
	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		parts[i] = strings.Join(pair.Child, ".") + " = this." + pair.Parent
	}
	return strings.Join(parts, " and ")
}
