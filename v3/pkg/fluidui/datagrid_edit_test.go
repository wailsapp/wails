package fluidui

import (
	"errors"
	"strings"
	"testing"
)

func newEditGrid(t *testing.T, n, pageSize int, validate func(string) error) (*UI, *DataGrid) {
	t.Helper()
	app := NewUI()
	style := FlexStyle{Width: Px(400), Height: Px(300)}
	g, err := app.AddDataGrid(DataGridOptions{
		ID: "grid", Flex: &style, PageSize: pageSize, Rows: gridRows(n),
		Columns: []DataGridColumn{
			{ID: "index", Title: "#", Width: 40},
			{ID: "name", Title: "name", Width: 100, Editor: DataGridTextEditor, Validate: validate},
			{ID: "n", Title: "n", Width: 50, Right: true, Editor: DataGridNumberEditor},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	return app, g
}

func replaceText(app *UI, t *testing.T, id, text string) {
	t.Helper()
	w, ok := app.Lookup(id)
	if !ok {
		t.Fatalf("editor %q is missing", id)
	}
	if err := app.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	if text == "" {
		app.KeyDown(KeyBackspace, false)
		return
	}
	app.TextInput(text)
}

func TestDataGridEditCommitAndCancel(t *testing.T) {
	app, g := newEditGrid(t, 4, 10, nil)
	if err := g.EditCell("r0", "name"); err != nil {
		t.Fatal(err)
	}
	if row, column, ok := g.Editing(); !ok || row != "r0" || column != "name" {
		t.Fatalf("editing %q %q %v", row, column, ok)
	}
	if app.Focused() != "grid::cell-editor" {
		t.Fatalf("editor did not take focus: %q", app.Focused())
	}

	replaceText(app, t, "grid::cell-editor", "renamed")
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if row, _, ok := g.Editing(); ok {
		t.Fatalf("edit still open after Enter: %q", row)
	}
	if _, ok := app.Lookup("grid::cell-editor"); ok {
		t.Fatal("editor stayed mounted after commit")
	}
	cells := g.Visible()[0].Cells
	if cells[1] != "renamed" || cells[0] != "0" || cells[2] != "0" {
		t.Fatalf("committed cells changed neighbours: %v", cells)
	}
	if app.Focused() != g.list.Root().ID {
		t.Fatalf("focus did not return to the edited row: %q", app.Focused())
	}
	if g.summary.Text != "1–4 of 4" {
		t.Fatalf("footer was not restored: %q", g.summary.Text)
	}

	before := g.Visible()[1].Cells[1]
	if err := g.EditCell("r1", "name"); err != nil {
		t.Fatal(err)
	}
	replaceText(app, t, "grid::cell-editor", "discarded")
	if err := app.KeyDownWithModifiers(KeyEscape, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if got := g.Visible()[1].Cells[1]; got != before {
		t.Fatalf("Escape stored %q, want %q", got, before)
	}
	if app.Focused() != g.list.Root().ID {
		t.Fatalf("focus did not return after cancel: %q", app.Focused())
	}
}

func TestDataGridEditValidationStaysVisible(t *testing.T) {
	validate := func(value string) error {
		if strings.TrimSpace(value) == "" {
			return errors.New("name is required")
		}
		return nil
	}
	app, g := newEditGrid(t, 3, 10, validate)
	if err := g.EditCell("r0", "name"); err != nil {
		t.Fatal(err)
	}
	replaceText(app, t, "grid::cell-editor", "")
	original := g.Visible()[0].Cells[1]
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := g.Editing(); !ok {
		t.Fatal("invalid commit closed the editor")
	}
	w, _ := app.Lookup("grid::cell-editor")
	if w == nil || !w.Invalid {
		t.Fatalf("editor was not marked invalid: %+v", w)
	}
	if !strings.Contains(g.summary.Text, "name is required") {
		t.Fatalf("validation error is not visible: %q", g.summary.Text)
	}
	if app.Focused() != "grid::cell-editor" {
		t.Fatalf("validation stole focus: %q", app.Focused())
	}
	if got := g.Visible()[0].Cells[1]; got != original {
		t.Fatalf("invalid value was stored: %q", got)
	}

	replaceText(app, t, "grid::cell-editor", "accepted")
	if !strings.Contains(g.summary.Text, "name is required") {
		t.Fatalf("error vanished while correcting the value: %q", g.summary.Text)
	}
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := g.Editing(); ok {
		t.Fatal("valid commit left the editor open")
	}
	if got := g.Visible()[0].Cells[1]; got != "accepted" {
		t.Fatalf("valid value not stored: %q", got)
	}
	if g.summary.Text != "1–3 of 3" {
		t.Fatalf("footer did not clear the error: %q", g.summary.Text)
	}
}

func TestDataGridEditKeyboardAndActivation(t *testing.T) {
	activated := ""
	app, g := newEditGrid(t, 3, 10, nil)
	g.onActivate = func(id string) { activated = id }
	if err := app.Focus("grid::rows"); err != nil {
		t.Fatal(err)
	}
	if err := app.KeyDownWithModifiers(KeyRight, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if g.cursor != 1 {
		t.Fatalf("Right did not move the cell cursor: %d", g.cursor)
	}
	if err := app.KeyDownWithModifiers(KeyF2, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, column, ok := g.Editing(); !ok || column != "name" {
		t.Fatalf("F2 did not edit the current cell: %q %v", column, ok)
	}
	_ = app.KeyDownWithModifiers(KeyEscape, Modifiers{})
	if _, _, ok := g.Editing(); ok {
		t.Fatal("Escape did not close the editor")
	}

	// Enter opens the editor for an editable column.
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, column, ok := g.Editing(); !ok || column != "name" {
		t.Fatalf("Enter did not edit the current cell: %q %v", column, ok)
	}
	_ = app.KeyDownWithModifiers(KeyEscape, Modifiers{})

	// A display-only column keeps Enter's row activation.
	_ = app.KeyDownWithModifiers(KeyLeft, Modifiers{})
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if activated != "r0" {
		t.Fatalf("Enter on a display cell did not activate the row: %q", activated)
	}
}

func TestDataGridEditFollowsVirtualizedScroll(t *testing.T) {
	app, g := newEditGrid(t, 500, 100, nil)
	if err := g.EditCell("r5", "name"); err != nil {
		t.Fatal(err)
	}
	editor := "grid::cell-editor"
	before, ok := app.Bounds(editor)
	if !ok {
		t.Fatal("editor is not mounted")
	}
	row := g.list.RowBounds(5)
	if row.H <= 0 {
		t.Fatalf("row 5 is not visible: %+v", row)
	}
	if before.Y != row.Y {
		t.Fatalf("editor is not over its row: %+v vs %+v", before, row)
	}

	if err := app.ScrollTo("grid::rows", 0, 20); err != nil {
		t.Fatal(err)
	}
	after, _ := app.Bounds(editor)
	row = g.list.RowBounds(5)
	if after.Y != row.Y || after.Y >= before.Y {
		t.Fatalf("editor did not scroll with the virtualised row: before %+v after %+v row %+v", before, after, row)
	}

	// The edit session survives scrolling and still commits.
	replaceText(app, t, editor, "scrolled")
	if err := app.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	stored := ""
	for _, row := range g.Visible() {
		if row.ID == "r5" {
			stored = row.Cells[1]
		}
	}
	if stored != "scrolled" {
		t.Fatalf("commit after scrolling stored %q", stored)
	}
}

func TestDataGridEditPageChangeClosesEditor(t *testing.T) {
	app, g := newEditGrid(t, 30, 10, nil)
	if err := g.EditCell("r0", "name"); err != nil {
		t.Fatal(err)
	}
	g.SetPage(1)
	if _, _, ok := g.Editing(); ok {
		t.Fatal("page change kept a detached editor open")
	}
	if _, ok := app.Lookup("grid::cell-editor"); ok {
		t.Fatal("page change left the editor mounted")
	}
}

func TestDataGridNumberEditorSteps(t *testing.T) {
	app, g := newEditGrid(t, 3, 10, nil)
	if err := g.EditCell("r0", "n"); err != nil {
		t.Fatal(err)
	}
	_ = app.KeyDownWithModifiers(KeyUp, Modifiers{})
	w, _ := app.Lookup("grid::cell-editor")
	if w.Text != "1" {
		t.Fatalf("Up did not step the number: %q", w.Text)
	}
	_ = app.KeyDownWithModifiers(KeyDown, Modifiers{Shift: true})
	if w.Text != "-9" {
		t.Fatalf("Shift+Down did not step by ten: %q", w.Text)
	}
	_ = app.KeyDownWithModifiers(KeyEnter, Modifiers{})
	if got := g.Visible()[0].Cells[2]; got != "-9" {
		t.Fatalf("number commit stored %q", got)
	}
}

func TestProjectedDataGridDoubleClickEditsPointedColumn(t *testing.T) {
	for _, transform := range []Transform{
		{X: 250, Y: 80},
		{X: 180, Y: 90, Rotation: .2, OriginX: .5, OriginY: .5},
		{X: 180, Y: 90, RotationY: .6, Perspective: 600, OriginX: .5, OriginY: .5},
	} {
		app, grid := newEditGrid(t, 4, 10, nil)
		bounds, _ := app.Bounds(grid.Root().ID)
		grid.Root().Transform = &transform
		row := grid.list.RowBounds(2)
		edges := grid.columnEdges(grid.contentWidth())
		x, y := transform.Point(bounds, row.X+(edges[0]+edges[1])/2-grid.list.Root().ScrollX, row.Y+row.H/2)
		for range 2 {
			app.PointerMove(x, y)
			app.PointerDown(x, y)
			app.PointerUp(x, y)
		}
		if rowID, columnID, ok := grid.Editing(); !ok || rowID != "r2" || columnID != "name" {
			t.Fatalf("projected double click edits %q/%q, active=%v", rowID, columnID, ok)
		}
	}
}
