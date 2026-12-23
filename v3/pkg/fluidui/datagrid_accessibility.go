package fluidui

import (
	"fmt"
)

func gridRowKey(id string) string           { return "row:" + id }
func gridCellKey(row, column string) string { return fmt.Sprintf("cell:%q/%q", row, column) }

// AccessibilityChildren publishes the current page and its column headers.
// Existing footer buttons expose the other pages. Cells retain identity across
// sorting and column reordering and share the grid's real selection/edit paths.
func (g *DataGrid) AccessibilityChildren() []AccessibilityChild {
	if g.list == nil {
		return nil
	}
	var result []AccessibilityChild
	header, _ := g.app.Bounds(g.header.ID)
	edges := g.columnEdges(max(0, header.W-gridScrollbar))
	for pos, col := range g.order {
		left := 0.
		if pos > 0 {
			left = edges[pos-1]
		}
		width := edges[pos] - left
		x := header.X + left
		if g.rtl() {
			x = header.X + header.W - gridScrollbar - edges[pos]
		}
		description := "Activate to sort"
		if g.sortCol == col {
			description = "Sorted ascending"
			if g.descending {
				description = "Sorted descending"
			}
		}
		result = append(result, AccessibilityChild{Key: "column:" + g.cols[col].ID, Node: AccessibilityNode{Role: AccessibilityColumnHeader, Name: g.cols[col].Title, Description: description, Bounds: Rect{X: x, Y: header.Y, W: width, H: header.H}, ColumnIndex: pos, RowCount: len(g.view), ColumnCount: len(g.cols), Actions: AccessibilityActivate | AccessibilityFocus}})
	}
	for index, source := range g.shown {
		row := g.all[source]
		bounds := g.list.RowBounds(index)
		if bounds.W <= 0 || bounds.H <= 0 {
			continue
		}
		selected := AccessibilityFalse
		if g.Selected() == row.ID {
			selected = AccessibilityTrue
		}
		result = append(result, AccessibilityChild{Key: gridRowKey(row.ID), Node: AccessibilityNode{Role: AccessibilityRow, Bounds: bounds, RowIndex: g.page*g.pageSize + index, RowCount: len(g.view), ColumnCount: len(g.cols), PositionInSet: g.page*g.pageSize + index + 1, SetSize: len(g.view), Selected: selected, Actions: AccessibilitySelect | AccessibilityActivate | AccessibilityFocus}})
		for pos, col := range g.order {
			label := ""
			if col < len(row.Cells) {
				label = row.Cells[col]
			}
			left := 0.
			if pos > 0 {
				left = edges[pos-1]
			}
			x := bounds.X + left
			if g.rtl() {
				x = bounds.X + bounds.W - edges[pos]
			}
			b := Rect{X: x, Y: bounds.Y, W: edges[pos] - left, H: bounds.H}
			result = append(result, AccessibilityChild{Key: gridCellKey(row.ID, g.cols[col].ID), ParentKey: gridRowKey(row.ID), Node: AccessibilityNode{Role: AccessibilityCell, Name: label, Description: g.cols[col].Title, Bounds: b, RowIndex: g.page*g.pageSize + index, ColumnIndex: pos, RowCount: len(g.view), ColumnCount: len(g.cols), Selected: selected, Focused: g.app.Focused() == g.list.Root().ID && g.list.Focused() == index && g.cursor == col, Actions: AccessibilityFocus | AccessibilitySelect | AccessibilityActivate}})
		}
	}
	return result
}
func (g *DataGrid) PerformAccessibilityChildRequest(key string, r AccessibilityRequest) bool {
	for pos, col := range g.order {
		if key == "column:"+g.cols[col].ID {
			g.focusCol = pos
			g.app.FocusWidget(g.header.ID)
			if r.Action == AccessibilityActivate {
				g.toggleSort(pos)
			}
			return true
		}
	}
	for index, source := range g.shown {
		row := g.all[source]
		if key == gridRowKey(row.ID) {
			g.Select(row.ID)
			g.app.FocusWidget(g.list.Root().ID)
			if r.Action == AccessibilitySelect && g.onSelect != nil {
				g.onSelect(row.ID)
			}
			if r.Action == AccessibilityActivate {
				g.activate(index)
			}
			return true
		}
		for _, col := range g.order {
			if key == gridCellKey(row.ID, g.cols[col].ID) {
				g.cursor = col
				g.Select(row.ID)
				g.app.FocusWidget(g.list.Root().ID)
				if r.Action == AccessibilitySelect && g.onSelect != nil {
					g.onSelect(row.ID)
				}
				if r.Action == AccessibilityActivate {
					if g.cols[col].Editor != nil {
						return g.EditCell(row.ID, g.cols[col].ID) == nil
					}
					g.activate(index)
				}
				return true
			}
		}
	}
	return false
}

func (g *DataGrid) sortInput(position int) {
	if position < 0 || position >= len(g.order) {
		return
	}
	key := "column:" + g.cols[g.order[position]].ID
	g.app.InvokeAccessibilityChild(g.id, key, func() bool { g.toggleSort(position); return true })
}

func (g *DataGrid) activateInput(index int) {
	if index < 0 || index >= len(g.shown) {
		return
	}
	rowID := g.all[g.shown[index]].ID
	if g.cursor >= 0 && g.cursor < len(g.cols) && g.cols[g.cursor].Editor != nil {
		_ = g.editAt(index)
		return
	}
	if g.onActivate != nil {
		g.app.InvokeAccessibilityChild(g.id, gridRowKey(rowID), func() bool { g.activate(index); return true })
	}
}
