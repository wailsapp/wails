package fluidui

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	tableCellPaddingX = 12
	tableCellPaddingY = 8
	// tableTimeLayout is how a table shows a time.
	tableTimeLayout = "2006-01-02 15:04"
)

// tableColumn is one field of T shown in a table.
type tableColumn struct {
	index int
	label string
	right bool
}

// TableOf shows a slice of structs as a table, with one column for each exported
// field of simple type: text, a number, a bool, a time or a fmt.Stringer. A tag names
// a column, or leaves a field out, and a tagged field of another type is shown too.
// Columns share the width evenly, and numbers line up on the right:
//
//	type Order struct {
//		ID    string    `ui:"-"`
//		Name  string
//		Total float64   `ui:"Total (GBP)"`
//		Made  time.Time
//	}
//	fluidui.TableOf(orders).Key(orderID).Select(current)
//
// Pressing a heading sorts by that column, and again reverses it. Sorting changes
// what is shown, never the slice. Rows are the rows of a List, in the same pool, so
// Key, Select, the keyboard and the cost of a long slice are all as they are there.
// T can be a struct or a pointer to one. For cells of your own, use List.
//
// Where T is any, as for a store from data.OpenType, rows has to say what it holds
// with a method RowType() reflect.Type, as a data.Rows does.
func TableOf[T any](rows Ref[[]T]) ListElement[T] {
	return idTableOf[T](placeholderID(), rows)
}

// idTableOf is TableOf with the ID it is given.
func idTableOf[T any](id string, rows Ref[[]T]) ListElement[T] {
	list := &typedList[T]{rows: rows}
	columns, err := tableColumns(rows)
	if rows == nil || id == "" {
		err = fmt.Errorf("a table needs an ID and a Ref")
	}
	if err != nil {
		return ListElement[T]{failedElement(id, err), list}
	}
	table := &sortedTable[T]{list: list, columns: columns, column: -1}
	list.row, list.arrange, list.label = table.row, table.arrange, table.label
	list.pool = newRowPool(id+"::body", list, rowPoolOptions{part: PartTableRow, role: AccessibilityTable, rowRole: AccessibilityRow, separator: true})
	root := idFlexColumn(id).Width(Percent(100)).Grow(1).Basis(Px(0)).MinHeight(Px(0))
	list.pool.outer = root.Widget
	root.Children = []Element{table.header(id), list.pool.element(list.connect)}
	return ListElement[T]{root, list}
}

// sortedTable is what a table adds to its rows.
type sortedTable[T any] struct {
	list       *typedList[T]
	columns    []tableColumn
	column     int // sorted by, or -1
	descending bool
	headings   []*Widget
}

func tableColumns[T any](rows Ref[[]T]) ([]tableColumn, error) {
	kind := reflect.TypeFor[T]()
	if typed, ok := rows.(interface{ RowType() reflect.Type }); ok && kind.Kind() == reflect.Interface {
		kind = typed.RowType()
	}
	if kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	if kind.Kind() != reflect.Struct {
		return nil, fmt.Errorf("a table's rows must be structs, not %s", kind)
	}
	var columns []tableColumn
	for i := range kind.NumField() {
		field := kind.Field(i)
		label, tagged := field.Tag.Lookup("ui")
		if !field.IsExported() || field.Anonymous || label == "-" || !tagged && !simpleField(field.Type) {
			continue
		}
		if label == "" {
			label = spacedName(field.Name)
		}
		columns = append(columns, tableColumn{index: i, label: label, right: numberKind(field.Type.Kind())})
	}
	if len(columns) == 0 {
		return nil, fmt.Errorf("%s has no fields to show as columns", kind)
	}
	return columns, nil
}

var (
	timeType     = reflect.TypeFor[time.Time]()
	stringerType = reflect.TypeFor[fmt.Stringer]()
)

func numberKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32,
		reflect.Uint64, reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func simpleField(kind reflect.Type) bool {
	return kind == timeType || kind.Implements(stringerType) || kind.Kind() == reflect.String || kind.Kind() == reflect.Bool || numberKind(kind.Kind())
}

// spacedName makes a field's name read as a heading: CreatedAt is Created At.
func spacedName(name string) string {
	var text strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && (!unicode.IsUpper(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			text.WriteByte(' ')
		}
		text.WriteRune(r)
	}
	return text.String()
}

func (t *sortedTable[T]) header(id string) Element {
	style := FlexStyle{Direction: Row, NoShrink: true, Width: Percent(100)}
	cells := make([]Element, len(t.columns))
	for i, column := range t.columns {
		heading := idButton(id+"::heading-"+strconv.Itoa(i), column.label).Variant(Ghost).OnClick(func() { t.sortBy(i) })
		heading.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityColumnHeader}
		heading.Widget.Tooltip = "Sort by " + column.label
		t.headings = append(t.headings, heading.Widget)
		cells[i] = idFlexRow(id+"::heading-cell-"+strconv.Itoa(i), heading).Grow(1).Basis(Px(0)).MinWidth(Px(0))
		if column.right {
			cells[i].Widget.Flex.Justify = JustifyEnd
		}
	}
	return idNewFlex(id+"::header", style, cells...)
}

func (t *sortedTable[T]) sortBy(column int) {
	t.descending = t.column == column && !t.descending
	t.column = column
	for i, heading := range t.headings {
		heading.Icons.Trailing = 0
		if i == column && t.descending {
			heading.Icons.Trailing = lucide.ArrowDown
		} else if i == column {
			heading.Icons.Trailing = lucide.ArrowUp
		}
	}
	t.list.rearrange()
}

// field reads a column of a row, or reports a nil row.
func (t *sortedTable[T]) field(row reflect.Value, column tableColumn) (reflect.Value, bool) {
	if row.Kind() == reflect.Interface {
		row = row.Elem()
	}
	if row.Kind() == reflect.Pointer {
		if row.IsNil() {
			return reflect.Value{}, false
		}
		row = row.Elem()
	}
	return row.Field(column.index), true
}

func (t *sortedTable[T]) row(value T) Element {
	row := reflect.ValueOf(&value).Elem()
	cells := make([]Element, len(t.columns))
	for i, column := range t.columns {
		text := ""
		if field, ok := t.field(row, column); ok {
			text = cellText(field)
		}
		id := strconv.Itoa(i)
		cell := idNewFlex("cell-"+id, FlexStyle{Direction: Row, Grow: 1, Basis: Px(0), MinWidth: Px(0), Padding: Edges{tableCellPaddingY, tableCellPaddingX, tableCellPaddingY, tableCellPaddingX}},
			idNewText("text-"+id, text, TextProps{Truncate: true}))
		cell.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityCell}
		if column.right {
			cell.Widget.Flex.Justify = JustifyEnd
		}
		cells[i] = cell
	}
	return idFlexRow("row", cells...).Width(Percent(100))
}

func (t *sortedTable[T]) label(value T) string {
	row := reflect.ValueOf(&value).Elem()
	if field, ok := t.field(row, t.columns[0]); ok {
		return cellText(field)
	}
	return ""
}

func cellText(field reflect.Value) string {
	if field.Type() == timeType {
		if when := field.Interface().(time.Time); !when.IsZero() {
			return when.Format(tableTimeLayout)
		}
		return ""
	}
	if text, ok := field.Interface().(fmt.Stringer); ok {
		return text.String()
	}
	switch kind := field.Kind(); {
	case kind == reflect.String:
		return field.String()
	case kind == reflect.Bool:
		if field.Bool() {
			return "Yes"
		}
		return "No"
	case kind == reflect.Float32 || kind == reflect.Float64:
		return strconv.FormatFloat(field.Float(), 'f', -1, 64)
	}
	return fmt.Sprint(field.Interface())
}

// tableSortKey is a cell in the form it sorts by, read once for each row.
type tableSortKey struct {
	number float64
	text   string
	index  int
}

func sortKey(field reflect.Value) tableSortKey {
	switch {
	case field.Type() == timeType:
		return tableSortKey{number: float64(field.Interface().(time.Time).UnixNano())}
	case field.CanInt():
		return tableSortKey{number: float64(field.Int())}
	case field.CanUint():
		return tableSortKey{number: float64(field.Uint())}
	case field.CanFloat():
		return tableSortKey{number: field.Float()}
	case field.Kind() == reflect.Bool:
		if field.Bool() {
			return tableSortKey{number: 1}
		}
		return tableSortKey{}
	}
	return tableSortKey{text: strings.ToLower(cellText(field))}
}

// arrange returns the rows in the table's order. Equal rows keep theirs.
func (t *sortedTable[T]) arrange(rows []T) []T {
	if t.column < 0 {
		return rows
	}
	column := t.columns[t.column]
	keys := make([]tableSortKey, len(rows))
	for i := range rows {
		row := reflect.ValueOf(&rows[i]).Elem()
		if field, ok := t.field(row, column); ok {
			keys[i] = sortKey(field)
		}
		keys[i].index = i
	}
	slices.SortStableFunc(keys, func(a, b tableSortKey) int {
		order := cmp.Or(cmp.Compare(a.number, b.number), strings.Compare(a.text, b.text))
		if t.descending {
			return -order
		}
		return order
	})
	sorted := make([]T, len(rows))
	for i, key := range keys {
		sorted[i] = rows[key.index]
	}
	return sorted
}
