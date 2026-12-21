package fluidui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// DataGridTextEditor is the standard single-line cell editor. The field uses
// the grid's normal text editing, including selection, undo and clipboard.
func DataGridTextEditor(id, value string) Element {
	return idInput(id).Value(value)
}

// DataGridNumberEditor is a cell editor for decimal numbers. Up and Down step
// the value by one (Shift by ten). Pair it with Validate for a range or to
// accept integers only.
func DataGridNumberEditor(id, value string) Element {
	e := idInput(id).Value(value)
	w := e.Widget
	w.OnKey = func(key Key, mods Modifiers) bool {
		if key != KeyUp && key != KeyDown {
			return false
		}
		if mods.Control || mods.Meta || mods.Alt {
			return false
		}
		number, err := strconv.ParseFloat(strings.TrimSpace(w.Text), 64)
		if err != nil {
			return false
		}
		step := 1.0
		if mods.Shift {
			step = 10
		}
		if key == KeyDown {
			step = -step
		}
		w.Text = strconv.FormatFloat(number+step, 'f', -1, 64)
		w.Invalid = false
		return true
	}
	return e
}

// dataGridEdit is one open cell editor. The editor widget lives in the list's
// scroll area, so virtualised scrolling moves it with its row.
type dataGridEdit struct {
	rowID, columnID string
	col             int
	original        string
	widgetID        string
}

// Editing reports the cell that is being edited ("" when none).
func (g *DataGrid) Editing() (rowID, columnID string, ok bool) {
	if g.editing == nil {
		return "", "", false
	}
	return g.editing.rowID, g.editing.columnID, true
}

// EditCell starts editing a cell. The row is revealed when it is on another
// page; a column without an Editor or an unknown row is rejected.
func (g *DataGrid) EditCell(rowID, column string) error {
	return g.editCell(rowID, column, true)
}

func (g *DataGrid) editCell(rowID, column string, focus bool) error {
	col := slices.IndexFunc(g.cols, func(c DataGridColumn) bool { return c.ID == column })
	if col < 0 {
		return fmt.Errorf("unknown column %q", column)
	}
	if g.cols[col].Editor == nil {
		return fmt.Errorf("column %q is not editable", column)
	}
	if g.rowIndex(rowID) < 0 {
		return fmt.Errorf("unknown row %q", rowID)
	}
	if g.shownIndex(rowID) < 0 {
		g.Select(rowID)
	}
	index := g.shownIndex(rowID)
	if index < 0 {
		return fmt.Errorf("row %q is not on the current page", rowID)
	}
	g.beginEditWithFocus(index, col, focus)
	return nil
}

func (g *DataGrid) beginEdit(index, col int) {
	g.beginEditWithFocus(index, col, true)
}

func (g *DataGrid) beginEditWithFocus(index, col int, focus bool) {
	if index < 0 || index >= len(g.shown) || col < 0 || col >= len(g.cols) || g.cols[col].Editor == nil {
		return
	}
	g.cancelEdit(false)
	row := g.all[g.shown[index]]
	g.cursor = col
	g.list.Select(index)
	g.list.Reveal(index)

	edit := &dataGridEdit{rowID: row.ID, columnID: g.cols[col].ID, col: col, original: cell(row, col)}
	element := g.cols[col].Editor(g.id+"::cell-editor", edit.original)
	if element.Widget == nil {
		return
	}
	w := element.Widget
	edit.widgetID = w.ID
	w.Parent = g.list.Root().ID
	w.Bounds = g.editBounds(index, col)
	w.Flex = nil
	if w.Accessibility == nil {
		w.Accessibility = &AccessibilityOptions{}
	}
	if w.Accessibility.Label == nil {
		label := fmt.Sprintf("%s, row %d", g.columnID(col), g.page*g.pageSize+index+1)
		w.Accessibility.Label = &label
	}

	previousKey := w.OnKey
	w.OnKey = func(key Key, mods Modifiers) bool {
		if previousKey != nil && previousKey(key, mods) {
			return true
		}
		switch key {
		case KeyEscape:
			g.cancelEdit(true)
			return true
		case KeyEnter:
			g.commitEdit(true)
			return true
		}
		return false
	}
	previousEvent := w.OnEvent
	w.OnEvent = func(event Event) {
		if previousEvent != nil {
			previousEvent(event)
		}
		if g.editing != edit {
			return
		}
		switch event.Type {
		case Commit:
			g.commitEdit(true)
		case Blur:
			g.commitEdit(false)
		}
	}
	g.editing = edit
	if err := g.app.AddTree(element); err != nil {
		g.editing = nil
		g.updateFooter()
		return
	}
	if focus {
		_ = g.app.Focus(edit.widgetID)
	}
}

// commitEdit validates the draft and, when it is accepted, stores it in the
// grid's row copy, reports it, and returns focus to the edited cell.
func (g *DataGrid) commitEdit(restoreFocus bool) {
	edit := g.editing
	if edit == nil {
		return
	}
	w, ok := g.app.Lookup(edit.widgetID)
	if !ok {
		g.editing = nil
		return
	}
	value := w.Text
	if validate := g.cols[edit.col].Validate; validate != nil {
		if err := validate(value); err != nil {
			w.Invalid = true
			message := err.Error()
			if message == "" {
				message = "invalid value"
			}
			g.summary.Text = fmt.Sprintf("%s: %s", g.columnID(edit.col), message)
			if restoreFocus {
				_ = g.app.Focus(edit.widgetID)
			}
			return
		}
	}
	g.editing = nil
	_ = g.app.Remove(edit.widgetID)
	if index := g.rowIndex(edit.rowID); index >= 0 {
		cells := slices.Clone(g.all[index].Cells)
		for len(cells) <= edit.col {
			cells = append(cells, "")
		}
		cells[edit.col] = value
		g.all[index].Cells = cells
	}
	g.rebuild()
	g.Select(edit.rowID)
	if restoreFocus {
		_ = g.app.Focus(g.list.Root().ID)
	}
	if g.onCellCommit != nil {
		g.onCellCommit(edit.rowID, edit.columnID, value)
	}
}

// cancelEdit discards the draft, leaving every cell as it was.
func (g *DataGrid) cancelEdit(restoreFocus bool) {
	edit := g.editing
	if edit == nil {
		return
	}
	g.editing = nil
	_ = g.app.Remove(edit.widgetID)
	g.updateFooter()
	if restoreFocus {
		_ = g.app.Focus(g.list.Root().ID)
	}
}

// positionEditor keeps the field over its cell as the viewport or page changes.
func (g *DataGrid) positionEditor(index int) {
	edit := g.editing
	if edit == nil {
		return
	}
	w, ok := g.app.Lookup(edit.widgetID)
	if !ok {
		return
	}
	w.Bounds = g.editBounds(index, edit.col)
}

func (g *DataGrid) editBounds(index, col int) Rect {
	edges := g.columnEdges(g.contentWidth())
	left := 0.0
	if col > 0 {
		left = edges[col-1]
	}
	return Rect{X: left, Y: float64(index) * g.effectiveRowHeight(), W: max(0, edges[col]-left), H: g.effectiveRowHeight()}
}

// contentWidth matches the row painter: the scroll area keeps a gutter for its
// vertical scrollbar.
func (g *DataGrid) contentWidth() float64 {
	if root, ok := g.app.Lookup(g.list.Root().ID); ok {
		return max(0, root.Bounds.W-gridScrollbar)
	}
	return 0
}

func (g *DataGrid) step(*UI, *Widget) bool {
	if g.editing == nil {
		return false
	}
	index := g.shownIndex(g.editing.rowID)
	if index < 0 {
		g.cancelEdit(false)
		return true
	}
	w, ok := g.app.Lookup(g.editing.widgetID)
	if !ok {
		g.editing = nil
		return false
	}
	bounds := g.editBounds(index, g.editing.col)
	if w.Bounds == bounds {
		return false
	}
	w.Bounds = bounds
	return true
}

func (g *DataGrid) columnID(col int) string {
	if title := g.cols[col].Title; title != "" {
		return title
	}
	return g.cols[col].ID
}

func (g *DataGrid) rowIndex(id string) int {
	for i, row := range g.all {
		if row.ID == id {
			return i
		}
	}
	return -1
}

func (g *DataGrid) shownIndex(id string) int {
	for i, row := range g.shown {
		if g.all[row].ID == id {
			return i
		}
	}
	return -1
}

// cellKey moves the cell cursor and opens the editor for an editable column.
func (g *DataGrid) cellKey(index int, key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta || mods.Alt || len(g.cols) == 0 {
		return false
	}
	switch key {
	case KeyLeft:
		g.cursor = max(0, g.cursor-1)
		return true
	case KeyRight:
		g.cursor = min(len(g.cols)-1, g.cursor+1)
		return true
	case KeyF2:
		return g.editAt(index)
	case KeyEnter:
		if g.cursor >= 0 && g.cursor < len(g.cols) && g.cols[g.cursor].Editor != nil {
			return g.editAt(index)
		}
	}
	return false
}

func (g *DataGrid) editAt(index int) bool {
	if index < 0 || index >= len(g.shown) || g.cursor < 0 || g.cursor >= len(g.cols) || g.cols[g.cursor].Editor == nil {
		return false
	}
	rowID, columnID := g.all[g.shown[index]].ID, g.cols[g.cursor].ID
	g.app.InvokeAccessibilityChild(g.id, gridCellKey(rowID, columnID), func() bool {
		g.beginEdit(index, g.cursor)
		return g.editing != nil
	})
	return true // The editable-cell shortcut is consumed even if construction failed.
}

// cellPress tracks the column under the pointer so a double-click edits the
// cell the user aimed at.
func (g *DataGrid) cellPress(index int, x, y float64) bool {
	if index < 0 || index >= len(g.shown) || len(g.cols) == 0 {
		return false
	}
	row := g.list.RowBounds(index)
	if row.W <= 0 {
		return false
	}
	x, _, ok := g.app.UnprojectPoint(g.list.Root().ID, x, y)
	if !ok {
		return false
	}
	local := x - row.X + g.list.Root().ScrollX
	for col, right := range g.columnEdges(g.contentWidth()) {
		if local < right {
			g.cursor = col
			break
		}
	}
	return false
}

// activate edits an editable cell; otherwise it keeps the row activation.
func (g *DataGrid) activate(index int) {
	if index < 0 || index >= len(g.shown) {
		return
	}
	if g.cursor >= 0 && g.cursor < len(g.cols) && g.cols[g.cursor].Editor != nil {
		g.beginEdit(index, g.cursor)
		return
	}
	if g.onActivate != nil {
		g.onActivate(g.all[g.shown[index]].ID)
	}
}
