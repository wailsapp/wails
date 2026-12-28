package fluidui

import (
	"math"
	"reflect"
	"strconv"
	"testing"
)

func tableFixture(t *testing.T) (*UI, *DataTable) {
	t.Helper()
	ui := NewUI()
	table, err := ui.AddDataTable(DataTableOptions{ID: "people", Selectable: true, PageSize: 2,
		Columns: []DataTableColumn{{ID: "name", Label: "Name", Width: 180, Sortable: true, Filterable: true}, {ID: "age", Label: "Age", Width: 100, Right: true, Sortable: true, Compare: func(a, b string) int { x, _ := strconv.Atoi(a); y, _ := strconv.Atoi(b); return x - y }}},
		Rows:    []DataTableRow{{ID: "c", Cells: map[string]string{"name": "Carol", "age": "10"}}, {ID: "a", Cells: map[string]string{"name": "Alice", "age": "2"}}, {ID: "b", Cells: map[string]string{"name": "Bob", "age": "2"}}, {ID: "d", Cells: map[string]string{"name": "Dora", "age": "30"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 600, 500)
	return ui, table
}

func clickTableWidget(t *testing.T, ui *UI, w *Widget) {
	t.Helper()
	b, ok := ui.Bounds(w.ID)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("unavailable control %s: %+v", w.ID, b)
	}
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
}

func expectTableRows(t *testing.T, table *DataTable, want ...string) {
	t.Helper()
	var got []string
	for _, row := range table.VisibleRows() {
		got = append(got, row.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("visible rows %v, want %v", got, want)
	}
}

func TestDataTableRealControlsSortFilterAndPage(t *testing.T) {
	ui, table := tableFixture(t)
	var changes []DataTableState
	table.onChange = func(state DataTableState) { changes = append(changes, state) }
	count := len(ui.widgets)
	clickTableWidget(t, ui, table.headers[0])
	expectTableRows(t, table, "a", "b")
	clickTableWidget(t, ui, table.headers[0])
	expectTableRows(t, table, "d", "c")
	clickTableWidget(t, ui, table.headers[0])
	expectTableRows(t, table, "c", "a")
	clickTableWidget(t, ui, table.headers[1])
	expectTableRows(t, table, "a", "b") // numeric comparator; equal ages retain source order
	clickTableWidget(t, ui, table.next)
	expectTableRows(t, table, "c", "d")
	if table.State().Page != 1 || !table.next.Disabled || table.previous.Disabled {
		t.Fatal("pagination controls are stale")
	}
	clickTableWidget(t, ui, table.previous)
	if err := ui.Focus(table.filter.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("aL")
	expectTableRows(t, table, "a")
	if state := table.State(); state.Filter != "aL" || state.Page != 0 || state.FilteredRows != 1 {
		t.Fatalf("filter state %+v", state)
	}
	if len(ui.widgets) != count {
		t.Fatal("sort/filter/page recreated retained widgets")
	}
	if len(changes) != 7 {
		t.Fatalf("got %d callbacks, want 7", len(changes))
	}
	table.SetFilter("2")
	expectTableRows(t, table) // global search is restricted to Filterable columns
	table.SetFilter("")
	if err := table.SetColumnFilter("age", "2"); err != nil {
		t.Fatal(err)
	}
	expectTableRows(t, table, "a", "b")
	if table.State().PageCount != 1 || table.State().ColumnFilters["age"] != "2" {
		t.Fatal("column filter did not update pagination")
	}
}

func TestDataTableSelectionVisibilityAndSnapshots(t *testing.T) {
	ui, table := tableFixture(t)
	clickTableWidget(t, ui, table.slots[0].selection)
	clickTableWidget(t, ui, table.next)
	clickTableWidget(t, ui, table.selectAll)
	if got := table.State().SelectedIDs; !reflect.DeepEqual(got, []string{"c", "b", "d"}) {
		t.Fatalf("selected rows %v", got)
	}
	table.SetFilter("Carol")
	if !table.slots[0].selection.Checked {
		t.Fatal("selection followed a slot instead of the row ID")
	}
	if err := table.SetColumnFilter("name", "ar"); err != nil {
		t.Fatal(err)
	}
	state := table.State()
	state.SelectedIDs[0] = "changed"
	state.ColumnFilters["name"] = "changed"
	rows := table.VisibleRows()
	rows[0].Cells["name"] = "changed"
	if table.State().SelectedIDs[0] != "c" || table.State().ColumnFilters["name"] != "ar" || table.VisibleRows()[0].Cells["name"] != "Carol" {
		t.Fatal("snapshot aliases internal state")
	}
	clickTableWidget(t, ui, table.columnsMenu)
	ui.KeyDown(KeyEnter, false) // first checkable menu option hides Name
	if !reflect.DeepEqual(table.State().HiddenColumns, []string{"name"}) || !table.headers[0].Hidden || !table.slots[0].cells[0].Hidden {
		t.Fatalf("column menu did not hide cells: %+v", table.State())
	}
	if err := table.SetColumnVisible("age", false); err == nil {
		t.Fatal("hid the final visible column")
	}
	if err := table.SetColumnVisible("name", true); err != nil {
		t.Fatal(err)
	}
	if err := table.SetRows([]DataTableRow{{ID: "b", Cells: map[string]string{"name": "Bob", "age": "2"}}}); err != nil {
		t.Fatal(err)
	}
	if got := table.State().SelectedIDs; !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("removed rows retained selection %v", got)
	}
	if table.State().Page != 0 || table.State().PageCount != 0 {
		t.Fatalf("empty filtered page %+v", table.State())
	}
}

func TestDataTableValidationAndAtomicGrowth(t *testing.T) {
	valid := DataTableOptions{ID: "table", Columns: []DataTableColumn{{ID: "a"}}, Rows: []DataTableRow{{ID: "one", Cells: map[string]string{"a": "one"}}}}
	for _, edit := range []func(*DataTableOptions){
		func(o *DataTableOptions) { o.ID = "" },
		func(o *DataTableOptions) { o.PageSize = -1 },
		func(o *DataTableOptions) { o.Columns = nil },
		func(o *DataTableOptions) { o.Columns = []DataTableColumn{{ID: "a"}, {ID: "a"}} },
		func(o *DataTableOptions) { o.Columns = []DataTableColumn{{ID: "a", Width: math.NaN()}} },
		func(o *DataTableOptions) { o.Rows = []DataTableRow{{ID: "one"}, {ID: "one"}} },
		func(o *DataTableOptions) {
			o.Rows = []DataTableRow{{ID: "one", Cells: map[string]string{"unknown": "x"}}}
		},
	} {
		opts := valid
		edit(&opts)
		ui := NewUI()
		if _, err := ui.AddDataTable(opts); err == nil {
			t.Fatalf("accepted invalid table: %+v", opts)
		}
		if len(ui.widgets) != 0 {
			t.Fatal("invalid table left partial widgets")
		}
	}
	ui := NewUI()
	collision := &Widget{ID: "table::header", Kind: TextKind, Text: "existing"}
	addWidget(t, ui, collision)
	if _, err := ui.AddDataTable(valid); err == nil {
		t.Fatal("accepted generated ID collision")
	}
	if len(ui.widgets) != 1 || ui.widgets[0] != collision {
		t.Fatal("constructor rollback damaged existing widgets")
	}
	ui, table := tableFixture(t)
	before := table.State()
	for _, action := range []func() error{
		func() error { return table.SetRows([]DataTableRow{{ID: "x"}, {ID: "x"}}) },
		func() error { return table.SetSort(DataTableSort{Column: "missing"}) },
		func() error { return table.SetPage(99) },
		func() error { return table.SetPageSize(0) },
		func() error { return table.SetColumnFilter("missing", "x") },
		func() error { return table.SetColumnVisible("missing", true) },
		func() error { return table.SetRowSelected("missing", true) },
	} {
		if err := action(); err == nil {
			t.Fatal("invalid controller operation succeeded")
		}
		if !reflect.DeepEqual(table.State(), before) {
			t.Fatal("invalid operation mutated state")
		}
	}
	// Fail after one new slot and part of another were added. Rollback must
	// preserve the original two row slots and the unrelated colliding widget.
	addWidget(t, ui, &Widget{ID: "people::row-3::cell-1", Kind: TextKind})
	count := len(ui.widgets)
	if err := table.SetPageSize(4); err == nil {
		t.Fatal("accepted row slot ID collision")
	}
	if len(ui.widgets) != count || !reflect.DeepEqual(table.State(), before) {
		t.Fatal("failed growth left partial widgets or state")
	}
	if err := ui.Remove("people::row-3::cell-1"); err != nil {
		t.Fatal(err)
	}
	if err := table.SetPageSize(4); err != nil {
		t.Fatal(err)
	}
	expectTableRows(t, table, "c", "a", "b", "d")
}

func TestDataTableCopiesInputsAndPageSizeControl(t *testing.T) {
	columns := []DataTableColumn{{ID: "label", Label: "Label"}}
	rows := []DataTableRow{{ID: "row", Cells: map[string]string{"label": "Original"}}}
	ui := NewUI()
	table, err := ui.AddDataTable(DataTableOptions{ID: "copy", Columns: columns, Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	columns[0].Label = "Changed"
	rows[0].Cells["label"] = "Changed"
	if table.headers[0].Text != "Label" || table.VisibleRows()[0].Cells["label"] != "Original" {
		t.Fatal("table aliases caller data")
	}
	layoutAt(t, ui, 600, 400)
	clickTableWidget(t, ui, table.pageSizeControl)
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyEnter, false)
	if table.State().PageSize != 5 {
		t.Fatalf("page size select did not update controller: %d", table.State().PageSize)
	}
}

func TestRetainedTableResponsiveScrollAndGPUPaint(t *testing.T) {
	for _, theme := range []Theme{NeutralDark(), NeutralLight()} {
		ui := NewUI()
		table, err := ui.AddTable(TableOptions{ID: "invoices", Columns: []TableColumn{{Label: "Invoice", Width: 220}, {Label: "Amount", Width: 160, Right: true}}, Rows: [][]string{{"INV-001", "$100.00"}, {"INV-002", "$45.00"}}})
		if err != nil {
			t.Fatal(err)
		}
		r, gpu := gpuRoutingRenderer(t, 640, 480, 1, theme)
		ui.MeasureWidget = r.MeasureWidget
		layoutAt(t, ui, 640, 480)
		wide, _ := ui.Bounds(table.table.headers[0].ID)
		layoutAt(t, ui, 260, 480)
		viewport, _ := ui.Bounds(table.table.viewport.ID)
		if viewport.W > 260 || table.table.content.Bounds.W < 380 {
			t.Fatalf("table does not constrain viewport and overflow columns: viewport %+v content %+v", viewport, table.table.content.Bounds)
		}
		if err := ui.ScrollTo(table.table.viewport.ID, 100, 0); err != nil {
			t.Fatal(err)
		}
		if table.table.viewport.ScrollX == 0 {
			t.Fatal("narrow table cannot scroll horizontally")
		}
		layoutAt(t, ui, 640, 480)
		again, _ := ui.Bounds(table.table.headers[0].ID)
		if wide != again || table.table.viewport.ScrollX != 0 {
			t.Fatalf("responsive layout retained stale scroll/width: %+v != %+v", wide, again)
		}
		ui.Draw(r)
		assertOnlyGPUStorage(t, r)
		if gpu.texts < 6 || gpu.bitmaps != 0 {
			t.Fatalf("table did not paint native GPU text: texts=%d bitmaps=%d", gpu.texts, gpu.bitmaps)
		}
		if err := table.SetRows([][]string{{"NEW", "$2"}, {"NEW2", "$3"}, {"NEW3", "$4"}}); err != nil {
			t.Fatal(err)
		}
		if len(table.table.VisibleRows()) != 3 {
			t.Fatal("plain table truncated changed rows")
		}
		if err := table.SetRows([][]string{{"too", "many", "cells"}}); err == nil {
			t.Fatal("accepted excess table cells")
		}
	}
}

func TestDataTableFooterWrapsAtNarrowWidths(t *testing.T) {
	ui, table := tableFixture(t)
	layoutAt(t, ui, 270, 500)
	for _, w := range []*Widget{table.filter, table.columnsMenu, table.summary, table.pageSizeControl, table.previous, table.next} {
		b, _ := ui.Bounds(w.ID)
		if b.X < 0 || b.X+b.W > 270 {
			t.Fatalf("control %s escapes narrow table: %+v", w.ID, b)
		}
	}
	if table.next.Bounds.Y <= table.summary.Bounds.Y {
		t.Fatal("pagination did not wrap below summary at narrow width")
	}
}

func TestDataTableStaleControllerCannotMutateReplacement(t *testing.T) {
	ui, table := tableFixture(t)
	before := table.State()
	if err := ui.Remove(table.Root().ID); err != nil {
		t.Fatal(err)
	}
	replacement, err := ui.AddDataTable(DataTableOptions{ID: "people", Columns: []DataTableColumn{{ID: "name"}}, Rows: []DataTableRow{{ID: "new", Cells: map[string]string{"name": "Replacement"}}}})
	if err != nil {
		t.Fatal(err)
	}
	count := len(ui.widgets)
	for _, action := range []func() error{
		func() error { return table.SetPageSize(100) },
		func() error { return table.SetRows([]DataTableRow{{ID: "old"}}) },
		func() error { return table.SetRowSelected("c", true) },
		func() error { return table.SetColumnVisible("name", false) },
	} {
		if err := action(); err == nil {
			t.Fatal("removed table accepted mutation")
		}
	}
	table.SetFilter("stale")
	table.SelectPage(true)
	if !reflect.DeepEqual(table.State(), before) || len(ui.widgets) != count || replacement.VisibleRows()[0].Cells["name"] != "Replacement" {
		t.Fatal("stale table mutated itself or its replacement")
	}
}
