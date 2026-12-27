package viewdoc

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A table bound to rows shows one row for each of them, as a list does. Each column
// shows the field of the row its heading names, in a view's spelling: Name shows
// the name field, and Unit price unitPrice. A running view puts the rows in with
// TableRow once its widgets are registered. The canvas shows what it is given in
// BoundRows, such as a data file's samples, or else the node's sampleRows, or else
// stand-ins. Both go through the table's TableView, so they choose, order and show
// rows the same way, and both line their cells up in the same Columns.

// TableFields lists the field of a row each column of a table shows.
func TableFields(n *Node) []string {
	columns := RenderList(NodeProps(n)["columns"])
	fields := make([]string, len(columns))
	for i, heading := range columns {
		fields[i] = headingField(heading)
	}
	return fields
}

// headingField is the field a heading names: Unit price is unitPrice.
func headingField(heading string) string {
	words := strings.FieldsFunc(heading, func(r rune) bool { return r == ' ' || r == '_' || r == '-' })
	var field strings.Builder
	for i, word := range words {
		runes := []rune(word)
		if i == 0 {
			field.WriteString(FieldName(word))
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		field.WriteString(string(runes))
	}
	return field.String()
}

// TableRowOptions is what a running view gives the rows of a table bound to rows.
type TableRowOptions struct {
	// View is the table's, from ReadTableView.
	View TableView
	// Columns are the table's, which its heading is in: TableColumnsOf gives them.
	Columns *fluidui.Columns
	// Expressions works out the table's highlight and when its buttons show.
	Expressions Expressions
	// Now is when relative dates count from.
	Now time.Time
	// Press is what a row button does on this row. Without it a button does nothing.
	Press func(button RowButton) func() error
	// Toggle writes a yes or no field of this row, for rowToggle.
	Toggle func(field string, value bool) func() error
}

// TableColumnsOf is the Columns a table's heading and rows line up in, from the
// options it was compiled with.
func TableColumnsOf(options RenderOptions, n *Node) *fluidui.Columns {
	if columns := options.TableColumns[n.ID]; columns != nil {
		return columns
	}
	columns := fluidui.NewColumns(tableSizing(n, options.boundFormats(n))...)
	if options.TableColumns != nil {
		options.TableColumns[n.ID] = columns
	}
	return columns
}

// tableSizing is how each of a table's columns takes its width: numbers and dates
// whole, a date and time wrapping only after its comma, and a first column of names
// keeping two words a line.
func tableSizing(n *Node, defaults map[string]CellFormat) []ColumnSizingSpec {
	view, _ := ReadTableView(n)
	view = view.WithDefaults(defaults)
	fields := TableFields(n)
	sizing := make([]ColumnSizingSpec, len(fields))
	for i, field := range fields {
		if format, ok := view.Formats[field]; ok {
			sizing[i].Number = format.IsNumber() || format.Format == FormatTime || format.Format == FormatISO
			sizing[i].BreakAfterComma = format.IsDate()
		}
		if i == 0 && len(fields) > 2 && !sizing[i].Number {
			sizing[i].Words = 2
		}
	}
	return sizing
}

// ColumnSizingSpec is a column's fluidui.ColumnSizing.
type ColumnSizingSpec = fluidui.ColumnSizing

// TableRow is one row of a table bound to rows, which reads its fields with field.
// index counts from 1, after the heading, and decides its stripe.
func TableRow(n *Node, index int, field func(string) (string, bool), options TableRowOptions) fluidui.Element {
	props := NodeProps(n)
	compact, _ := props["compact"].(bool)
	striped, _ := props["striped"].(bool)
	row := &fluidui.Widget{ID: "row", Kind: fluidui.FlexKind}
	tableRowStyle(row, compact)
	element := fluidui.Element{Widget: row}
	if striped && index%2 == 0 {
		stripe := tableStripe(row.ID)
		stripe.ID = "stripe"
		element.Children = append(element.Children, fluidui.Element{Widget: stripe})
	}
	if rule, ok := options.View.Highlight(field, options.Expressions); ok {
		for _, part := range highlightParts("", rule) {
			element.Children = append(element.Children, fluidui.Element{Widget: part})
		}
		row.Accessibility = &fluidui.AccessibilityOptions{Description: rule.Description()}
	}
	for col, name := range TableFields(n) {
		value, _ := field(name)
		var cell fluidui.Element
		if checked, isBool := tickValue(value); options.View.Toggle && isBool {
			cell = tableTick(fmt.Sprintf("cell%d", col), checked, options.Toggle, name)
		} else {
			text := &fluidui.Widget{ID: fmt.Sprintf("cell%d", col), Kind: fluidui.TextKind, Text: options.View.Cell(name, value, options.Now)}
			tableCellStyle(text, false)
			cell = fluidui.Element{Widget: text}
		}
		if options.Columns != nil {
			cell = cell.Column(options.Columns, col)
		}
		element.Children = append(element.Children, cell)
	}
	for _, button := range options.View.Buttons {
		element.Children = append(element.Children, tableButton(button, field, options))
	}
	return tableLine(element)
}

// tableLine is a line of a table in a running view: a row, or a group's heading, under
// the divider the canvas draws above it.
func tableLine(element fluidui.Element) fluidui.Element {
	divider := &fluidui.Widget{ID: "divider", Kind: fluidui.SeparatorKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(1), NoShrink: true}}
	return fluidui.Element{Widget: &fluidui.Widget{ID: "line", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, NoShrink: true}},
		Children: []fluidui.Element{{Widget: divider}, element}}
}

// tableButton is a row's button. One its row does not show keeps its place, empty,
// so the columns of every row line up.
func tableButton(button RowButton, field func(string) (string, bool), options TableRowOptions) fluidui.Element {
	id := "button-" + button.ID
	if !button.Shows(field, options.Expressions) {
		return fluidui.Element{Widget: buttonGap(id, button)}
	}
	element := rowButton(button, button.LabelFor(field), id)
	if options.Press != nil {
		if action := options.Press(button); action != nil {
			element = element.Do(action)
		}
	}
	return element
}

// rowButton is a row button's control, smaller than a form's, so a row stays a row.
func rowButton(button RowButton, label, id string) fluidui.Element {
	element := fluidui.Button(label).ID(id).Variant(buttonVariant(button))
	if button.Icon != "" {
		element.Widget.Icons.Leading = renderIcon(button.Icon)
	}
	if button.namesStage() {
		// The arrow is for the eye: a screen reader hears where the row goes.
		name := "Move to " + strings.TrimSuffix(label, nextArrow)
		element.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
	}
	if element.Widget.Flex == nil {
		element.Widget.Flex = &fluidui.FlexStyle{}
	}
	// Fixed, as the room the heading keeps for it is, so the columns before it line up.
	element.Widget.Flex.Height, element.Widget.Flex.Width, element.Widget.Flex.NoShrink = fluidui.Px(28), fluidui.Px(button.Room()), true
	return element
}

// buttonGap keeps a button's room where a row does not show it, or in the heading.
func buttonGap(id string, button RowButton) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(button.Room()), NoShrink: true}}
}

func buttonVariant(button RowButton) fluidui.Variant {
	if button.Kind == RowDelete {
		return fluidui.Destructive
	}
	return fluidui.Outline
}

// tableTick is a yes or no cell of a table with rowToggle: a tick box that writes the
// row when pressed.
func tableTick(id string, checked bool, toggle func(string, bool) func() error, field string) fluidui.Element {
	box := fluidui.Checkbox().Checked(checked).ID(id)
	if toggle != nil {
		if action := toggle(field, !checked); action != nil {
			box = box.Do(action)
		}
	}
	return box
}

// tickValue reads a cell as yes or no.
func tickValue(value string) (checked, isBool bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "yes":
		return true, true
	case "false", "no":
		return false, true
	}
	return false, false
}

// tableRowStyle is how a table lays out a row, whether the compiler or TableRow made it.
func tableRowStyle(row *fluidui.Widget, compact bool) {
	height := 40.
	if compact {
		height = 32
	}
	if row.Flex == nil {
		row.Flex = &fluidui.FlexStyle{NoShrink: true}
	}
	row.Flex.Height, row.Flex.MinHeight = fluidui.Length{}, fluidui.Px(height)
	row.Flex.Direction = fluidui.Row
	row.Flex.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 4, Bottom: 4}
	row.Flex.AlignItems = fluidui.AlignCenter
	row.Flex.Gap = 12
}

// tableCellStyle is how a table lays out a cell. Its width comes from the table's
// Columns.
func tableCellStyle(cell *fluidui.Widget, heading bool) {
	if cell.Flex == nil {
		cell.Flex = &fluidui.FlexStyle{}
	}
	cell.Flex.Height, cell.Flex.NoShrink = fluidui.Length{}, false
	if heading {
		cell.Weight = 600
	}
}

// tableStripe paints every other row. It is painted rather than a surface, so it
// follows the theme when that changes.
func tableStripe(parent string) *fluidui.Widget {
	stripe := &fluidui.Widget{ID: parent + "::stripe", Kind: fluidui.CustomKind}
	stripe.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Right: fluidui.Px(0), Top: fluidui.Px(0), Bottom: fluidui.Px(0)}
	stripe.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Secondary) }
	return stripe
}

// now is when a compile counts relative dates from.
func (b *widgetCompiler) now() time.Time {
	if b.options.Now != nil {
		return b.options.Now()
	}
	return time.Now()
}

// boundTable compiles a table bound to rows: its heading, and on the canvas the rows
// it is shown with. A running view adds the rows.
func (b *widgetCompiler) boundTable(n *Node, w *fluidui.Widget, p Props, source string) {
	view, issues := ReadTableView(n)
	view = view.WithDefaults(b.options.boundFormats(n))
	b.issues = append(b.issues, issues...)
	if b.options.BoundRows[source] != nil {
		// The data file was read, so its choices are the stages a button moves along.
		view.BindChoices(ChoicesFrom(source, b.options.BoundLists))
		if err := stageProblem(view.Buttons); err != nil {
			b.issues = append(b.issues, Issue{NodeID: n.ID, Property: "rowActionsSet", Message: err.Error()})
		}
	}
	columns := TableColumnsOf(b.options, n)
	heading := b.part(w, "row0", fluidui.FlexKind, "", 0)
	tableRowStyle(heading, p.flag("compact"))
	for col, text := range p.list("columns") {
		cell := b.part(heading, fmt.Sprintf("cell%d", col), fluidui.TextKind, text, 0)
		tableCellStyle(cell, true)
		fluidui.Element{Widget: cell}.Column(columns, col)
	}
	for _, button := range view.Buttons {
		// The heading keeps each button's room, so the columns above them line up.
		room := buttonGap(heading.ID+"::button-"+button.ID, button)
		room.Parent = heading.ID
		b.add(room)
	}
	if !b.design && !b.options.SampleRows {
		return
	}
	fields := TableFields(n)
	rows := b.options.BoundRows[source]
	if rows == nil {
		rows = sampleTableRows(p, fields)
	}
	filter := b.designValue(view.FilterFrom)
	shown := view.Rows(len(rows), func(row int, name string) (string, bool) { value, ok := rows[row][name]; return value, ok },
		filter, b.designValue(view.SearchBox), b.options.Expressions)
	if len(shown) == 0 {
		if prompt := b.options.Waiting[source]; prompt != "" {
			b.waitingText(w, prompt)
		} else if text := view.Empty(filter); text != "" {
			empty := b.part(w, "empty", fluidui.TextKind, text, 0)
			empty.Flex.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 12, Bottom: 12}
		}
		return
	}
	now := b.now()
	field := func(row int, name string) (string, bool) { value, ok := rows[row][name]; return value, ok }
	// A grouped table's headings are lines of it as its rows are, numbered with them.
	starts := groupStarts(view.Groups(shown, field, now))
	line := 0
	for i, at := range shown {
		values := rows[at]
		read := func(name string) (string, bool) { value, ok := values[name]; return value, ok }
		if group, starts := starts[i]; starts {
			b.part(w, fmt.Sprintf("divider%d", line), fluidui.SeparatorKind, "", 1)
			line++
			b.groupHeading(w, fmt.Sprintf("row%d", line), group, source)
		}
		b.part(w, fmt.Sprintf("divider%d", line), fluidui.SeparatorKind, "", 1)
		line++
		row := b.part(w, fmt.Sprintf("row%d", line), fluidui.FlexKind, "", 0)
		tableRowStyle(row, p.flag("compact"))
		if !b.design && b.options.Rows != nil {
			b.options.Rows(row.ID, source, values)
		}
		if p.flag("striped") && (i+1)%2 == 0 {
			b.add(tableStripe(row.ID)).Parent = row.ID
		}
		if rule, ok := view.Highlight(read, b.options.Expressions); ok {
			for _, part := range highlightParts(row.ID, rule) {
				b.add(part)
			}
			row.Accessibility = &fluidui.AccessibilityOptions{Description: rule.Description()}
		}
		for col, name := range fields {
			value := values[name]
			if checked, isBool := tickValue(value); view.Toggle && isBool {
				box := fluidui.Checkbox().Checked(checked).ID(row.ID + fmt.Sprintf("::cell%d", col)).Widget
				box.Parent = row.ID
				fluidui.Element{Widget: b.add(box)}.Column(columns, col)
				continue
			}
			cell := b.part(row, fmt.Sprintf("cell%d", col), fluidui.TextKind, view.Cell(name, value, now), 0)
			tableCellStyle(cell, false)
			fluidui.Element{Widget: cell}.Column(columns, col)
		}
		for _, button := range view.Buttons {
			id := row.ID + "::button-" + button.ID
			if !button.Shows(read, b.options.Expressions) {
				gap := buttonGap(id, button)
				gap.Parent = row.ID
				b.add(gap)
				continue
			}
			built := rowButton(button, button.LabelFor(read), id).Widget
			if !b.design && b.options.RowButtons != nil {
				b.options.RowButtons(id, source, values, button)
			}
			built.Parent = row.ID
			b.add(built)
		}
	}
}

// groupHeading adds the heading of a group of a table's or a list's rows to w, as
// TableGroupHeading makes it for a running view.
func (b *widgetCompiler) groupHeading(w *fluidui.Widget, id string, group RowGroup, rows string) {
	heading := b.part(w, id, fluidui.FlexKind, "", 0)
	groupHeadingStyle(heading)
	label, summary := groupHeadingParts(heading.ID, group, rows)
	b.add(label)
	b.add(summary)
}

// buttonRoom is about the width a small button with a label takes.
func buttonRoom(label string) float64 { return float64(len([]rune(label)))*7.5 + 28 }

// designValue is what a control named by ID or name holds on the canvas: its value.
func (b *widgetCompiler) designValue(control string) string {
	if control == "" || b.options.TableFilters == nil {
		return ""
	}
	return b.options.TableFilters[control]
}

// sampleTableRows are a bound table's sampleRows, with stand-ins named by the field
// and the row for the fields they do not give, as a list's are.
func sampleTableRows(p Props, fields []string) []map[string]string {
	samples, _ := p["sampleRows"].([]any)
	count := sampleRows
	if len(samples) > 0 {
		count = min(len(samples), maxSampleRows)
	}
	rows := make([]map[string]string, count)
	for i := range rows {
		rows[i] = map[string]string{}
		given, _ := map[string]any(nil), false
		if i < len(samples) {
			given, _ = samples[i].(map[string]any)
		}
		// Every field a sample gives, for a where to read as well as the named ones.
		for name, value := range given {
			rows[i][name] = fmt.Sprint(value)
		}
		for _, name := range fields {
			if _, ok := given[name]; !ok && name != "" {
				rows[i][name] = strings.ToUpper(name[:1]) + name[1:] + " " + strconv.Itoa(i+1)
			}
		}
	}
	return rows
}

// waitingText is what a table or list says while its rows follow a record nothing has
// chosen, Choose an invoice, where its rows would be, as its empty text is said and as
// the app says it.
func (b *widgetCompiler) waitingText(w *fluidui.Widget, prompt string) {
	empty := b.part(w, "empty", fluidui.TextKind, prompt, 0)
	empty.Flex.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 12, Bottom: 12}
}
