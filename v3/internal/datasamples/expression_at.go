package datasamples

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"unicode/utf8"
)

// expressionAt says where in its expression err is: " (at character 7)".
// src is the expression's own text, inside ${= …}.
func expressionAt(src string, err error) string {
	pos := -1
	var syntax *expr.Error
	var name *expr.NameError
	switch {
	case errors.As(err, &syntax):
		pos = syntax.Pos
	case errors.As(err, &name):
		pos = name.Pos
	}
	if pos < 0 || pos > len(src) {
		return ""
	}
	return fmt.Sprintf(" (at character %d)", utf8.RuneCountInString(src[:pos])+1)
}
