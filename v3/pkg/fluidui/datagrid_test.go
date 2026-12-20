package fluidui

import (
	"fmt"
	"math"
	"testing"
)

func gridRows(n int) []DataGridRow {
	rows := make([]DataGridRow, n)
	for i := range rows {
		rows[i] = DataGridRow{ID: fmt.Sprintf("r%d", i), Cells: []string{fmt.Sprint(i), fmt.Sprintf("item-%03d", (i*37)%n), fmt.Sprint((i * 7) % 11)}}
	}
	return rows
}

func newGrid(t *testing.T, n int, o DataGridOptions) (*UI, *DataGrid) {
	t.Helper()
	app := NewUI()
	o.ID = "grid"
	o.Columns = []DataGridColumn{{ID: "index", Title: "#", Width: 40, Muted: true}, {ID: "name", Title: "name", Width: 100}, {ID: "n", Title: "n", Width: 50, Right: true}}
	o.Rows = gridRows(n)
	if o.Flex == nil {
		o.Flex = &FlexStyle{Width: Px(400), Height: Px(300)}
	}
	g, err := app.AddDataGrid(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	return app, g
}

func TestDataGridPagesSortsAndFilters(t *testing.T) {
	_, g := newGrid(t, 134, DataGridOptions{PageSize: 25})
	s := g.State()
	if s.Pages != 6 || s.Total != 134 || s.Matching != 134 || len(g.Visible()) != 25 {
		t.Fatalf("state %+v", s)
	}
	if g.summary.Text != "1–25 of 134" || g.pages.Text != "1 / 6" || !g.prev.Disabled || g.next.Disabled {
		t.Fatalf("footer %q %q prev disabled %v", g.summary.Text, g.pages.Text, g.prev.Disabled)
	}
	g.SetPage(5)
	if v := g.Visible(); len(v) != 9 || v[0].ID != "r125" || g.summary.Text != "126–134 of 134" || !g.next.Disabled {
		t.Fatalf("last page: %d rows, first %v, %q", len(v), v[0], g.summary.Text)
	}
	g.SetPage(99) // clamped
	if g.State().Page != 5 {
		t.Fatalf("page %d", g.State().Page)
	}
	g.SetPageSize(50) // keeps the first row of the page in view
	if s := g.State(); s.Pages != 3 || s.Page != 2 {
		t.Fatalf("after resize %+v", s)
	}

	// numbers sort as numbers, descending reverses
	g.SetPage(0)
	g.SetSort("n", false)
	v := g.Visible()
	if v[0].Cells[2] != "0" || v[len(v)-1].Cells[2] != "1" && v[len(v)-1].Cells[2] != "2" && v[len(v)-1].Cells[2] != "3" && v[len(v)-1].Cells[2] != "4" {
		t.Fatalf("ascending %v ... %v", v[0], v[len(v)-1])
	}
	g.SetSort("n", true)
	if g.Visible()[0].Cells[2] != "10" {
		t.Fatalf("descending starts at %v", g.Visible()[0])
	}
	g.SetSort("index", true)
	if g.Visible()[0].Cells[0] != "133" {
		t.Fatalf("by index: %v", g.Visible()[0])
	}
	g.SetSort("", false)
	if g.Visible()[0].ID != "r0" {
		t.Fatalf("given order: %v", g.Visible()[0])
	}

	// the filter matches any cell and goes back to the first page
	g.SetPage(2)
	g.SetFilter("ITEM-007")
	s = g.State()
	if s.Page != 0 || s.Matching < 1 || s.Matching > 3 || len(g.Visible()) != s.Matching {
		t.Fatalf("filtered %+v", s)
	}
	for _, r := range g.Visible() {
		if r.Cells[1] != "item-007" {
			t.Fatalf("row %v does not match", r)
		}
	}
	g.SetFilter("nothing like this")
	if g.summary.Text != "No match in 134 rows" || len(g.Visible()) != 0 || g.pages.Text != "1 / 1" {
		t.Fatalf("no match: %q %q", g.summary.Text, g.pages.Text)
	}
	g.SetFilter("")
	if g.State().Matching != 134 {
		t.Fatal("clearing the filter")
	}
}

func TestDataGridSelectionActivationAndPaging(t *testing.T) {
	var selected, activated []string
	app, g := newGrid(t, 60, DataGridOptions{PageSize: 10,
		OnSelect: func(id string) { selected = append(selected, id) }, OnActivate: func(id string) { activated = append(activated, id) }})
	// Select jumps to the page that holds the row, without calling OnSelect
	g.Select("r42")
	if g.State().Page != 4 || g.Selected() != "r42" || len(selected) != 0 {
		t.Fatalf("select: %+v %q %v", g.State(), g.Selected(), selected)
	}
	g.SetPage(0)
	if g.Selected() != "" {
		t.Fatalf("a selection on another page: %q", g.Selected())
	}
	// a click on a row selects it by ID
	b := g.list.RowBounds(3)
	app.PointerMove(b.X+30, b.Y+8)
	app.PointerDown(b.X+30, b.Y+8)
	app.PointerUp(b.X+30, b.Y+8)
	if g.Selected() != "r3" || len(selected) != 1 || selected[0] != "r3" {
		t.Fatalf("click: %q %v", g.Selected(), selected)
	}
	_ = app.Focus("grid::rows")
	app.KeyDown(KeyEnter, false)
	if len(activated) != 1 || activated[0] != "r3" {
		t.Fatalf("activate: %v", activated)
	}
	// the footer buttons turn pages
	press := func(w *Widget) {
		box, _ := app.Bounds(w.ID)
		x, y := box.X+box.W/2, box.Y+box.H/2
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		app.PointerUp(x, y)
	}
	press(g.next)
	if g.State().Page != 1 || g.pages.Text != "2 / 6" {
		t.Fatalf("next: %+v %q", g.State(), g.pages.Text)
	}
	// the size button cycles the choices
	press(g.sizeButton)
	if g.State().PageSize != 25 {
		t.Fatalf("page size %d (%q)", g.State().PageSize, g.sizeButton.Text)
	}
	// SetRows keeps the sort, the filter and the selection by ID
	g.SetSort("index", true)
	g.Select("r30")
	g.SetRows(gridRows(60))
	if g.State().SortColumn != "index" || !g.State().Descending || g.Selected() != "r30" {
		t.Fatalf("SetRows: %+v %q", g.State(), g.Selected())
	}
}

func TestDataGridHeaderClicksSort(t *testing.T) {
	app, g := newGrid(t, 30, DataGridOptions{PageSize: 10})
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r) // the header learns where its columns are
	h := g.header.Bounds
	click := func(x float64) {
		app.PointerMove(h.X+x, h.Y+8)
		app.PointerDown(h.X+x, h.Y+8)
		app.PointerUp(h.X+x, h.Y+8)
		app.Draw(r)
	}
	click(10) // the index column: ascending
	if s := g.State(); s.SortColumn != "index" || s.Descending {
		t.Fatalf("first click: %+v", s)
	}
	click(10) // descending
	if s := g.State(); !s.Descending || g.Visible()[0].Cells[0] != "29" {
		t.Fatalf("second click: %+v first %v", s, g.Visible()[0])
	}
	click(10) // and back to the given order
	if s := g.State(); s.SortColumn != "" || g.Visible()[0].ID != "r0" {
		t.Fatalf("third click: %+v", s)
	}
	click(h.W - 20) // the last column
	if g.State().SortColumn != "n" {
		t.Fatalf("last column: %+v", g.State())
	}
}

func TestDataGridCompare(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"2", "10", -1}, {"10", "2", 1}, {"abc", "ABD", -1}, {"5", "x", -1}, {"x", "5", 1}, {"1.5", "1.50", 0}, {"", "", 0}} {
		if got := compareCells(c.a, c.b); got != c.want {
			t.Errorf("compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDataGridSortKeys(t *testing.T) {
	_, g := newGrid(t, 0, DataGridOptions{})
	g.SetRows([]DataGridRow{
		{ID: "a", Cells: []string{"0", "a", "1.2 MB"}, SortKeys: []string{"", "", "1200000"}},
		{ID: "b", Cells: []string{"1", "b", "900 B"}, SortKeys: []string{"", "", "900"}},
		{ID: "c", Cells: []string{"2", "c", "12 kB"}, SortKeys: []string{"", "", "12000"}},
	})
	g.SetSort("n", false)
	var order []string
	for _, r := range g.Visible() {
		order = append(order, r.ID)
	}
	if fmt.Sprint(order) != "[b c a]" {
		t.Fatalf("sorted by the keys: %v", order)
	}
	g.SetSort("name", true) // a column without keys sorts by its text
	if g.Visible()[0].ID != "c" {
		t.Fatalf("by text: %v", g.Visible()[0])
	}
}

func TestDataGridColumnResizeEnforcesBoundsAndReports(t *testing.T) {
	var changes [][]DataGridColumnLayout
	app, g := newGrid(t, 20, DataGridOptions{PageSize: 10, OnColumnsChange: func(layout []DataGridColumnLayout) {
		changes = append(changes, layout)
	}})
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
	h := g.header.Bounds
	if len(g.edges) != 3 {
		t.Fatalf("edges %v", g.edges)
	}
	before := g.ColumnLayout()
	total := func(layout []DataGridColumnLayout) float64 {
		sum := 0.0
		for _, c := range layout {
			sum += c.Width
		}
		return sum
	}
	startTotal := total(before)

	edge := h.X + g.edges[0]
	app.PointerMove(edge, h.Y+8)
	app.PointerDown(edge, h.Y+8)
	app.PointerMove(edge+40, h.Y+8)
	app.PointerUp(edge+40, h.Y+8)

	after := g.ColumnLayout()
	if got := after[0].Width - before[0].Width; got < 39.9 || got > 40.1 {
		t.Fatalf("first column grew by %.2f: %+v -> %+v", got, before, after)
	}
	if math.Abs(total(after)-startTotal) > .01 {
		t.Fatalf("table width changed: %.2f -> %.2f", startTotal, total(after))
	}
	if len(changes) != 1 || changes[0][0].ID != after[0].ID || changes[0][0].Width != after[0].Width {
		t.Fatalf("callback changes %+v, layout %+v", changes, after)
	}

	// Dragging far left clamps to the minimum; dragging far right stops at the
	// maximum or when the neighbour reaches its own minimum.
	edges := g.edges
	edge = h.X + edges[0]
	app.PointerMove(edge, h.Y+8)
	app.PointerDown(edge, h.Y+8)
	app.PointerMove(edge-500, h.Y+8)
	app.PointerUp(edge-500, h.Y+8)
	if after = g.ColumnLayout(); after[0].Width < gridMinColumnWidth {
		t.Fatalf("minimum not enforced: %+v", after)
	}
	edges = g.edges
	edge = h.X + edges[0]
	app.PointerMove(edge, h.Y+8)
	app.PointerDown(edge, h.Y+8)
	app.PointerMove(edge+500, h.Y+8)
	app.PointerUp(edge+500, h.Y+8)
	after = g.ColumnLayout()
	if after[1].Width < gridMinColumnWidth {
		t.Fatalf("neighbour minimum not enforced: %+v", after)
	}
	if len(changes) != 3 {
		t.Fatalf("callback count %d: %+v", len(changes), changes)
	}

	// Explicit bounds narrow the legal range.
	app2 := NewUI()
	g2, err := app2.AddDataGrid(DataGridOptions{ID: "grid", Columns: []DataGridColumn{
		{ID: "a", Title: "a", Width: 100, MinWidth: 90, MaxWidth: 140},
		{ID: "b", Title: "b", Width: 100, MinWidth: 80},
		{ID: "c", Title: "c", Width: 100},
	}, Rows: gridRows(10), Flex: &FlexStyle{Width: Px(400), Height: Px(300)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := app2.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	app2.Draw(r)
	h2 := g2.header.Bounds
	edge = h2.X + g2.edges[0]
	app2.PointerMove(edge, h2.Y+8)
	app2.PointerDown(edge, h2.Y+8)
	app2.PointerMove(edge+500, h2.Y+8)
	app2.PointerUp(edge+500, h2.Y+8)
	if w := g2.ColumnLayout()[0].Width; w > 140.01 || w < 90 {
		t.Fatalf("max width not enforced: %.2f", w)
	}
	edges = g2.edges
	edge = h2.X + edges[0]
	app2.PointerMove(edge, h2.Y+8)
	app2.PointerDown(edge, h2.Y+8)
	app2.PointerMove(edge-500, h2.Y+8)
	app2.PointerUp(edge-500, h2.Y+8)
	if w := g2.ColumnLayout()[0].Width; w < 89.99 || w > 140.01 {
		t.Fatalf("min width not enforced: %.2f", w)
	}
}

func TestDataGridColumnReorderKeepsIdentityAndSort(t *testing.T) {
	var changes [][]DataGridColumnLayout
	app, g := newGrid(t, 30, DataGridOptions{PageSize: 10, OnColumnsChange: func(layout []DataGridColumnLayout) {
		changes = append(changes, layout)
	}})
	g.SetFilter("item")
	g.SetSort("name", false)
	sorted := g.Visible()[0].ID
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
	h := g.header.Bounds
	from := h.X + g.edges[0] - 10
	to := h.X + g.edges[2] - 10
	app.PointerMove(from, h.Y+8)
	app.PointerDown(from, h.Y+8)
	app.PointerMove(from+8, h.Y+8)
	app.PointerMove(to, h.Y+8)
	app.PointerUp(to, h.Y+8)

	layout := g.ColumnLayout()
	if got := fmt.Sprint([]string{layout[0].ID, layout[1].ID, layout[2].ID}); got != "[name n index]" {
		t.Fatalf("order %s", got)
	}
	if s := g.State(); s.SortColumn != "name" || s.Filter != "item" || g.Visible()[0].ID != sorted {
		t.Fatalf("sort/filter moved: %+v first %s want %s", s, g.Visible()[0].ID, sorted)
	}
	if len(changes) != 1 {
		t.Fatalf("callback count %d", len(changes))
	}

	// A plain click still sorts the column under the pointer.
	app.PointerMove(h.X+10, h.Y+8)
	app.PointerDown(h.X+10, h.Y+8)
	app.PointerUp(h.X+10, h.Y+8)
	if s := g.State(); s.SortColumn != "name" || !s.Descending {
		t.Fatalf("click after reorder: %+v", s)
	}
}

func TestDataGridColumnKeyboardAndRestore(t *testing.T) {
	var changes [][]DataGridColumnLayout
	app, g := newGrid(t, 10, DataGridOptions{PageSize: 10, OnColumnsChange: func(layout []DataGridColumnLayout) {
		changes = append(changes, layout)
	}})
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
	if err := app.Focus("grid::header"); err != nil {
		t.Fatal(err)
	}
	app.KeyDownWithModifiers(KeyRight, Modifiers{Alt: true})
	layout := g.ColumnLayout()
	if got := fmt.Sprint([]string{layout[0].ID, layout[1].ID, layout[2].ID}); got != "[name index n]" {
		t.Fatalf("keyboard order %s", got)
	}
	indexWidth := layout[1].Width
	app.KeyDownWithModifiers(KeyRight, Modifiers{Shift: true})
	layout = g.ColumnLayout()
	if layout[1].ID != "index" || layout[1].Width <= indexWidth {
		t.Fatalf("keyboard resize: %.2f -> %+v", indexWidth, layout)
	}
	app.KeyDown(KeyEnter, false)
	if s := g.State(); s.SortColumn != "index" || s.Descending {
		t.Fatalf("keyboard sort: %+v", s)
	}
	if len(changes) != 2 {
		t.Fatalf("callback count %d", len(changes))
	}

	// A host-supplied layout restores order and width and leaves the sort by ID.
	persisted := []DataGridColumnLayout{{ID: "n", Width: 80}, {ID: "index", Width: 60}, {ID: "name", Width: 200}}
	g.SetColumnLayout(persisted)
	app.Draw(r)
	layout = g.ColumnLayout()
	if got := fmt.Sprint([]string{layout[0].ID, layout[1].ID, layout[2].ID}); got != "[n index name]" {
		t.Fatalf("restored order %s", got)
	}
	if s := g.State(); s.SortColumn != "index" {
		t.Fatalf("restore changed the sort: %+v", s)
	}
	g.ResetColumnLayout()
	app.Draw(r)
	layout = g.ColumnLayout()
	if got := fmt.Sprint([]string{layout[0].ID, layout[1].ID, layout[2].ID}); got != "[index name n]" {
		t.Fatalf("reset order %s", got)
	}
}

func TestDataGridColumnRTLMirrorsPointerAndKeyboard(t *testing.T) {
	app, g := newGrid(t, 10, DataGridOptions{PageSize: 10, Direction: RightToLeft})
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	app.Draw(r)
	if !g.rtl() {
		t.Fatal("grid did not inherit RightToLeft")
	}
	if err := app.Focus("grid::header"); err != nil {
		t.Fatal(err)
	}
	// In RTL the first logical column is the rightmost one. Alt+Left moves it
	// towards the visual left, which is later in display order.
	app.KeyDownWithModifiers(KeyLeft, Modifiers{Alt: true})
	layout := g.ColumnLayout()
	if got := fmt.Sprint([]string{layout[0].ID, layout[1].ID, layout[2].ID}); got != "[name index n]" {
		t.Fatalf("rtl keyboard order %s", got)
	}
	app.Draw(r)

	// Its trailing separator is on the visual left; dragging farther left grows it.
	h := g.header.Bounds
	contentW := h.W - gridScrollbar
	edge := h.X + contentW - g.edges[0]
	before := g.ColumnLayout()[0].Width
	app.PointerMove(edge, h.Y+8)
	app.PointerDown(edge, h.Y+8)
	app.PointerMove(edge-24, h.Y+8)
	app.PointerUp(edge-24, h.Y+8)
	if got := g.ColumnLayout()[0].Width; got < before+23.9 || got > before+24.1 {
		t.Fatalf("rtl resize: %.2f -> %.2f", before, got)
	}
}
