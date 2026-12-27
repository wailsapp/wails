package datasamples

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"strings"
)

// tableColumnType is the type of path's column, [table, column], read
// whole.
func tableColumnType(schema *DatabaseSchema, path []string, depth int) (expr.Type, bool) {
	if schema == nil || len(path) != 2 {
		return expr.Any, false
	}
	target, ok := schema.Table(path[0])
	if !ok || !relatedColumnKnown(target, path[1]) {
		return expr.Any, false
	}
	if strings.EqualFold(path[1], "id") {
		return expr.NumberType, true
	}
	return columnExpressionTypesDepth(schema, target, depth+1)(path[1:])
}
