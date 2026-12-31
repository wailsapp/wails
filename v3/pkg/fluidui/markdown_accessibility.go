package fluidui

import (
	"strconv"
	"strings"
)

// plainText is the document as it reads on screen: the text of each block on
// its own line, without the Markdown that styles it. It names the view for a
// screen reader, which would otherwise speak every asterisk, pound sign and
// link destination.
func (d *markdownDocument) plainText() string {
	var out strings.Builder
	out.Grow(len(d.source))
	writeMarkdownBlocks(&out, d.blocks)
	return strings.TrimRight(out.String(), "\n ")
}

func writeMarkdownBlocks(out *strings.Builder, blocks []markdownBlock) {
	for _, block := range blocks {
		switch block.kind {
		case markdownCode:
			for _, line := range block.code {
				out.WriteString(line)
				out.WriteByte('\n')
			}
		case markdownQuote:
			writeMarkdownBlocks(out, block.children)
		case markdownList:
			for i, item := range block.items {
				// The marker shares its line with the item's first block. A
				// task's box has no text of its own, so it gets the symbol.
				switch {
				case item.task == markdownTaskDone:
					out.WriteString("☑ ")
				case item.task == markdownTaskOpen:
					out.WriteString("☐ ")
				case block.ordered:
					out.WriteString(strconv.Itoa(block.start+i) + ". ")
				default:
					out.WriteString("• ")
				}
				writeMarkdownBlocks(out, item.blocks)
				if len(item.blocks) == 0 {
					out.WriteByte('\n')
				}
			}
		case markdownTable:
			if block.table == nil {
				continue
			}
			writeMarkdownRow(out, block.table.header)
			for _, row := range block.table.rows {
				writeMarkdownRow(out, row)
			}
		case markdownThematicBreak:
		default:
			// An image is one span holding its alternative text.
			for _, span := range block.spans {
				out.WriteString(span.text)
			}
			out.WriteByte('\n')
		}
	}
}

func writeMarkdownRow(out *strings.Builder, row []markdownTableCell) {
	for i, cell := range row {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(markdownTableCellText(cell))
	}
	out.WriteByte('\n')
}

// markdownTableAccessibility publishes one table's column headers, rows and
// cells, so a screen reader can move through it as a table rather than hear
// only the cell the keyboard is on.
type markdownTableAccessibility struct {
	view  *MarkdownView
	index int
}

// table returns the parsed table, its geometry and the widget that stands for
// it, or false when the document has not been laid out.
func (t *markdownTableAccessibility) table() (*markdownTableData, markdownTableLayout, *Widget, bool) {
	v := t.view
	if v.layout == nil || t.index >= len(v.layout.tables) || t.index >= len(v.document.tables) || t.index >= len(v.tableWidgets) {
		return nil, markdownTableLayout{}, nil, false
	}
	data := v.document.tables[t.index].table
	return data, v.layout.tables[t.index], v.tableWidgets[t.index], data != nil
}

// AccessibilityChildren numbers rows from the first below the header. The header
// cells are published as column headers, as DataGrid's are.
func (t *markdownTableAccessibility) AccessibilityChildren() []AccessibilityChild {
	data, layout, w, ok := t.table()
	if !ok {
		return nil
	}
	v := t.view
	// Cell geometry is in the document's coordinates, the widget's in its own.
	bounds := func(r Rect) Rect {
		r.X, r.Y = r.X-layout.x, r.Y-layout.y
		mapped, _ := v.ui.PartBounds(w.ID, r)
		return mapped
	}
	rows, columns := len(data.rows), len(data.header)
	state := v.tableStates[t.index]
	focused := v.ui.Focused() == w.ID
	result := make([]AccessibilityChild, 0, columns+rows*(columns+1))
	titles := make([]string, columns)
	for column, cell := range data.header {
		titles[column] = markdownTableCellText(cell)
		result = append(result, AccessibilityChild{Key: "column:" + strconv.Itoa(column), Node: AccessibilityNode{
			Role: AccessibilityColumnHeader, Name: titles[column], Bounds: bounds(layout.cellRect(0, column)),
			ColumnIndex: column, RowCount: rows, ColumnCount: columns,
			Focused: focused && state.row == 0 && state.col == column,
			Actions: AccessibilityFocus,
		}})
	}
	for row, cells := range data.rows {
		if row+1 >= len(layout.rowY) {
			break
		}
		rowKey := "row:" + strconv.Itoa(row)
		result = append(result, AccessibilityChild{Key: rowKey, Node: AccessibilityNode{
			Role: AccessibilityRow, Bounds: bounds(Rect{layout.x, layout.rowY[row+1], layout.w, layout.rowH[row+1]}),
			RowIndex: row, RowCount: rows, ColumnCount: columns, PositionInSet: row + 1, SetSize: rows,
		}})
		for column := range columns {
			text := ""
			if column < len(cells) {
				text = markdownTableCellText(cells[column])
			}
			result = append(result, AccessibilityChild{Key: "cell:" + strconv.Itoa(row) + ":" + strconv.Itoa(column), ParentKey: rowKey, Node: AccessibilityNode{
				Role: AccessibilityCell, Name: text, Description: titles[column], Bounds: bounds(layout.cellRect(row+1, column)),
				RowIndex: row, ColumnIndex: column, RowCount: rows, ColumnCount: columns,
				Focused: focused && state.row == row+1 && state.col == column,
				Actions: AccessibilityFocus,
			}})
		}
	}
	return result
}

// PerformAccessibilityChildRequest moves the keyboard's cell to the one a screen
// reader chose.
func (t *markdownTableAccessibility) PerformAccessibilityChildRequest(key string, _ AccessibilityRequest) bool {
	data, _, w, ok := t.table()
	if !ok {
		return false
	}
	row, column := -1, -1
	if rest, found := strings.CutPrefix(key, "column:"); found {
		row = 0
		column, _ = strconv.Atoi(rest)
	} else if rest, found := strings.CutPrefix(key, "cell:"); found {
		first, second, _ := strings.Cut(rest, ":")
		r, _ := strconv.Atoi(first)
		row = r + 1
		column, _ = strconv.Atoi(second)
	}
	if row < 0 || row > len(data.rows) || column < 0 || column >= len(data.header) {
		return false
	}
	state := &t.view.tableStates[t.index]
	state.row, state.col = row, column
	state.label = t.view.describeTableCell(t.index)
	t.view.ui.FocusWidget(w.ID)
	return true
}
