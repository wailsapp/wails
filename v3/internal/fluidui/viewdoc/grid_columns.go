package viewdoc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// A grid's columns are equal unless its columnWidths gives each a share: "2:3"
// makes two columns, the second half as wide again as the first, as
// grid-template-columns: 2fr 3fr does on the web. The number of shares is the
// number of columns, so columns is not read while they are set; children wrap onto
// a new row after that many, as they do for equal columns. The canvas, Preview and
// the application all lay a grid out through widgetCompiler.grid.

// GridColumnWidths is the grid property that holds its column shares.
const GridColumnWidths = "columnWidths"

// gridMostColumns is the most columns a grid has, as its columns property's limit.
const gridMostColumns = 12

func gridColumnWidthsProperty() PropertySpec {
	return PropertySpec{Key: GridColumnWidths, Label: "Column widths", Type: "string", Group: "Layout", Default: "",
		Help: "Relative column widths, such as 2:3 (the second column half as wide again as the first) or 1:2:1. The number of widths is the number of columns, so Columns is not read. Empty gives equal columns."}
}

// ParseColumnWidths reads column shares: text such as "2:3", "2 3", "2, 3" or
// "2fr 3fr", or a list of numbers. Nothing, empty text or an empty list is no
// shares. Each must be a positive number, and there may be up to twelve.
func ParseColumnWidths(value any) ([]float64, error) {
	var parts []string
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []any:
		for _, item := range typed {
			parts = append(parts, strings.TrimSpace(fmt.Sprint(item)))
		}
	case []float64:
		for _, item := range typed {
			parts = append(parts, strconv.FormatFloat(item, 'f', -1, 64))
		}
	case float64:
		parts = []string{strconv.FormatFloat(typed, 'f', -1, 64)}
	default:
		parts = strings.FieldsFunc(fmt.Sprint(typed), func(r rune) bool { return r == ':' || r == ',' || r == ' ' || r == '/' || r == '\t' })
	}
	if len(parts) == 0 {
		return nil, nil
	}
	if len(parts) > gridMostColumns {
		return nil, fmt.Errorf("use 1 to %d widths, such as 2:3", gridMostColumns)
	}
	widths := make([]float64, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(part), "fr"), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 {
			return nil, fmt.Errorf("%q is not a positive number; write widths such as 2:3", part)
		}
		widths = append(widths, n)
	}
	return widths, nil
}

// FormatColumnWidths writes shares as the Inspector shows them: "2:3".
func FormatColumnWidths(widths []float64) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		parts[i] = strconv.FormatFloat(width, 'f', -1, 64)
	}
	return strings.Join(parts, ":")
}

// columnWidthsProblem is what validation says of a columnWidths value it cannot read.
func columnWidthsProblem(value any) string {
	if _, err := ParseColumnWidths(value); err != nil {
		return err.Error()
	}
	return ""
}

// gridColumns is how many columns a grid has and each one's share, from its
// columnWidths when they read and otherwise its columns. A value that does not
// read is an issue, and gives equal columns.
func (b *widgetCompiler) gridColumns(n *Node, p Props) (int, []float64) {
	columns := max(1, min(int(p.num("columns", 2)), gridMostColumns))
	widths, err := ParseColumnWidths(p[GridColumnWidths])
	if err != nil {
		b.issueOn(n, GridColumnWidths, fmt.Sprintf("Column widths %v: %v; the grid uses equal columns", p[GridColumnWidths], err))
		return columns, nil
	}
	if len(widths) == 0 {
		return columns, nil
	}
	return len(widths), widths
}

// share is column i's share of a row: 1 with no widths.
func share(widths []float64, i int) float64 {
	if i < len(widths) {
		return widths[i]
	}
	return 1
}
