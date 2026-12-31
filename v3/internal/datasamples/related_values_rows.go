package datasamples

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"strings"
)

// relatedReference is the table named child among schema's tables and its
// reference column to parent: via when named, or its only one. problem
// says why there is none, in words.
func relatedReference(schema *DatabaseSchema, parent *DatabaseTable, child, via string) (table *DatabaseTable, reference *DatabaseColumn, problem string) {
	if schema == nil || parent == nil {
		return nil, nil, "there are no tables"
	}
	table, ok := schema.Table(child)
	if !ok {
		return nil, nil, fmt.Sprintf("%s is not a table", child)
	}
	if via == expr.MatchedVia {
		return matchedReference(schema, parent, table) // every row, matched by the where (matched_totals.go)
	}
	only, all := referenceTo(schema, table, parent)
	names := make([]string, len(all))
	for i, column := range all {
		names[i] = column.Name
	}
	if via != "" {
		for _, column := range all {
			if strings.EqualFold(column.Name, via) {
				return table, column, ""
			}
		}
		if len(all) == 0 {
			return table, nil, fmt.Sprintf("table %s has no reference column to %s", table.Key(), parent.Key())
		}
		return table, nil, fmt.Sprintf("%s is not a reference column of table %s to %s; its references to %s are %s", via, table.Key(), parent.Key(), parent.Key(), strings.Join(names, " and "))
	}
	switch {
	case only != nil:
		return table, only, ""
	case len(all) == 0:
		return table, nil, fmt.Sprintf("table %s has no reference column to %s, so none of its rows belong to a row here", table.Key(), parent.Key()) + matchedHint(schema, parent, table) // matched_totals.go
	}
	return table, nil, fmt.Sprintf("table %s refers to %s through %s, so it could mean either: name one with via, such as %s(%s via %s)", table.Key(), parent.Key(), strings.Join(names, " and "), "count", table.Key(), names[0])
}

// relatedRowTypes is the type of a name a related row reads inside a
// filtered or computed total: path is [table, via, name…], and [table,
// via] alone says whether the table is related.
func relatedRowTypes(schema *DatabaseSchema, table *DatabaseTable, path []string, depth int) (expr.Type, bool) {
	if len(path) < 2 {
		return expr.Any, false
	}
	child, _, problem := relatedReference(schema, table, path[0], path[1])
	if problem != "" {
		return expr.Any, false
	}
	if len(path) == 2 {
		return expr.Any, true
	}
	return columnExpressionTypesDepth(schema, child, depth+1)(path[2:])
}
