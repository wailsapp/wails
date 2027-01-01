package fluidui

import (
	"testing"
)

func TestDataGridAccessibleCellsSortEditAndRetirement(t *testing.T) {
	app, g := newGrid(t, 100, DataGridOptions{})
	g.cols[1].Editor = DataGridTextEditor
	var header, cell AccessibilityNode
	for _, n := range app.AccessibilityTree() {
		if n.Role == AccessibilityColumnHeader && n.Name == "name" {
			header = n
		}
		if n.Role == AccessibilityCell && n.RowIndex == 0 && n.ColumnIndex == 1 {
			cell = n
		}
	}
	if header.ID == 0 || cell.ID == 0 || cell.RowCount != 100 || cell.Bounds.Y <= header.Bounds.Y {
		t.Fatal("table geometry/semantics", header, cell)
	}
	if !app.PerformAccessibilityAction(cell.ID, AccessibilityActivate) {
		t.Fatal("cell activation failed")
	}
	if _, column, editing := g.Editing(); !editing || column != "name" {
		t.Fatal("cell did not enter normal editing")
	}
	g.cancelEdit(false)
	if !app.PerformAccessibilityAction(header.ID, AccessibilityActivate) || g.State().SortColumn != "name" {
		t.Fatal("header did not sort")
	}
	g.SetFilter("no matching row")
	if app.PerformAccessibilityAction(cell.ID, AccessibilityActivate) {
		t.Fatal("filtered cell accepted a stale action")
	}
}

func TestDataGridAccessibilityUsesCellContentAndLogicalEditorRow(t *testing.T) {
	app, g := newGrid(t, 100, DataGridOptions{PageSize: 25})
	g.cols[1].Editor = DataGridTextEditor
	g.SetPage(1)
	if err := app.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	rows, cells := 0, 0
	for _, node := range app.AccessibilityTree() {
		if node.Role == AccessibilityRow {
			rows++
			if node.Name != "" {
				t.Fatalf("row overrides its cell labels with %q", node.Name)
			}
		}
		if node.Role == AccessibilityCell && node.Name == g.Visible()[0].Cells[1] {
			cells++
		}
	}
	if rows == 0 || cells == 0 {
		t.Fatalf("missing visible rows/cell content: rows=%d cells=%d", rows, cells)
	}
	if err := g.EditCell("r25", "name"); err != nil {
		t.Fatal(err)
	}
	editor, _ := app.Lookup(g.editing.widgetID)
	if editor == nil || editor.Accessibility.Label == nil || *editor.Accessibility.Label != "name, row 26" {
		t.Fatalf("editor label: %+v", editor)
	}
	g.cancelEdit(false)
	g.cols[1].Editor = func(id, value string) Element {
		e := DataGridTextEditor(id, value)
		label := "Custom document editor"
		e.Widget.Accessibility = &AccessibilityOptions{Label: &label}
		return e
	}
	if err := g.EditCell("r25", "name"); err != nil {
		t.Fatal(err)
	}
	editor, _ = app.Lookup(g.editing.widgetID)
	if got := *editor.Accessibility.Label; got != "Custom document editor" {
		t.Fatalf("custom label = %q", got)
	}
}

func TestDataGridOrdinaryInvocationUsesSemanticParts(t *testing.T) {
	calls := 0
	app, g := newGrid(t, 20, DataGridOptions{OnActivate: func(string) { calls++ }})
	var header, row, cell AccessibilityID
	g.cols[1].Editor = DataGridTextEditor
	for _, n := range app.AccessibilityTree() {
		if n.Role == AccessibilityColumnHeader && n.ColumnIndex == 0 {
			header = n.ID
		}
		if n.Role == AccessibilityRow && n.RowIndex == 0 {
			row = n.ID
		}
		if n.Role == AccessibilityCell && n.RowIndex == 0 && n.ColumnIndex == 1 {
			cell = n.ID
		}
	}
	if header == 0 || row == 0 || cell == 0 {
		t.Fatal("missing table parts")
	}
	g.focusCol = 0
	g.headerKey(KeyEnter, Modifiers{})
	events := app.AccessibilityInvocations(0)
	if len(events) != 1 || events[0].ID != header {
		t.Fatal("header sort completion identity", events)
	}
	g.cursor = 0
	g.Select("r0")
	_ = app.Focus(g.list.Root().ID)
	app.KeyDown(KeyEnter, false)
	events = app.AccessibilityInvocations(1)
	if calls != 1 || len(events) != 1 || events[0].ID != row {
		t.Fatal("row activation identity/duplicate", events)
	}
	g.cursor = 1
	app.KeyDown(KeyEnter, false)
	events = app.AccessibilityInvocations(2)
	if _, _, editing := g.Editing(); !editing || len(events) != 1 || events[0].ID != cell {
		t.Fatal("cell editing completion identity", events)
	}
}

func TestDataGridInvocationDoesNotGateOrdinaryInputOnSemantics(t *testing.T) {
	app, g := newGrid(t, 20, DataGridOptions{})
	app.AccessibilityTree()
	g.root.Accessibility.Hidden = true
	g.headerKey(KeyEnter, Modifiers{})
	if g.State().SortColumn != "index" || len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("semantic hiding disabled sorting or leaked event")
	}
	attempts := 0
	g.cols[1].Editor = func(string, string) Element { attempts++; return Element{} }
	g.Select("r0")
	g.cursor = 1
	_ = app.Focus(g.list.Root().ID)
	app.KeyDown(KeyEnter, false)
	if attempts != 1 || len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("failed editor ran twice or reported completion", attempts)
	}
}
