package datasamples

import "github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"

const

// nowQuarterProperty is now.quarter, the quarter's number: a number, not a
// date (columnExpressionTypes).
nowQuarterProperty = "quarter"

// nowPropertyType is the type now.<property> has in an expression: the
// time is text, the quarter a number, the rest dates.
func nowPropertyType(property string) expr.Type {
	switch property {
	case "time":
		return expr.TimeType // a time of day (time_of_day.go)
	case nowQuarterProperty:
		return expr.NumberType
	}
	return expr.DateType
}
