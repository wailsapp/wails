package datasamples

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"slices"
	"strings"
)

// parseRowExpression parses a binding's expression or where.
func parseRowExpression(key, text string) (*expr.Expr, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	src := text
	if IsExpression(text) {
		src = expressionSource(text)
	}
	parsed, err := expr.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("%s %q is not an expression: %w%s", key, text, err, expressionAt(src, err))
	}
	return parsed, nil
}

func columnExpressionTypesDepth(schema *DatabaseSchema, table *DatabaseTable, depth int) expr.TypeEnv {
	return func(path []string) (expr.Type, bool) {
		if len(path) >= 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		if strings.EqualFold(path[0], NowReferenceRoot) {
			if len(path) == 2 {
				return nowPropertyType(path[1]), slices.Contains(NowProperties, path[1]) // clock_quarters.go
			}
			return expr.DateType, len(path) == 1
		}
		if len(path) != 1 {
			return relatedExpressionTypes(schema, table, path, depth)
		}
		if strings.EqualFold(path[0], "id") {
			return expr.NumberType, true
		}
		column := table.Column(path[0])
		if column == nil {
			if computed := table.ComputedColumn(path[0]); computed != nil {
				return computedColumnTypeDepth(schema, table, computed, depth), true // computed_columns.go
			}
			return relatedExpressionTypes(schema, table, path, depth)
		}
		switch NormalizeDatabaseType(column.Type) {
		case "integer", "real", ColumnTypeReference:
			return expr.NumberType, true
		case "text":
			return expr.TextType, true
		case "boolean":
			return expr.Bool, true
		case "date", "datetime":
			return expr.DateType, true
		case ColumnTypeTime:
			return expr.TimeType, true // time_of_day.go
		}
		return expr.Any, true
	}
}
