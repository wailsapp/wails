package datasource

import (
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// An application with data files works out its tables' where, highlight and row
// buttons as Constructor's canvas does, with the data files' own expressions.
func init() { viewdoc.DataExpressions = datalogic.Expressions{} }
