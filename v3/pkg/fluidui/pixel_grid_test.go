package fluidui

import (
	"math"
	"strings"
	"testing"
)

func pixelGridFixture(t *testing.T, o PixelGridOptions) (*UI, *PixelGrid) {
	t.Helper()
	app := NewUI()
	if err := app.AddTree(FlexColumn("host").Fluid().Height(Px(320))); err != nil {
		t.Fatal(err)
	}
	o.ID, o.Parent = "pixels", "host"
	if o.Rows == 0 {
		o.Rows = 5
	}
	if o.Cols == 0 {
		o.Cols = 6
	}
	if o.Flex == nil {
		o.Flex = &FlexStyle{Grow: 1, MinWidth: Px(0), MinHeight: Px(0)}
	}
	grid, err := app.AddPixelGrid(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 320}); err != nil {
		t.Fatal(err)
	}
	return app, grid
}

func TestPixelGridValidationIsAtomic(t *testing.T) {
	bad := []PixelGridOptions{
		{},
		{ID: "pixels", Rows: 0, Cols: 4},
		{ID: "pixels", Rows: 4, Cols: -1},
		{ID: "pixels", Rows: 4, Cols: 4, CellSize: 1},
		{ID: "pixels", Rows: 4, Cols: 4, CellSize: math.Inf(1)},
		{ID: "pixels", Rows: 4, Cols: 4, Gap: -1},
		{ID: "pixels", Rows: 4, Cols: 4, Zoom: 9},
		{ID: "pixels", Rows: 4, Cols: 4, MinZoom: 4, MaxZoom: 1},
		{ID: "pixels", Rows: 4, Cols: 4, Cells: make([]PixelGridCell, 17)},
		{ID: "pixels", Rows: 4, Cols: 4, Cursor: &PixelGridPoint{Row: 4}},
		{ID: "pixels", Rows: 4, Cols: 4, Selection: &PixelGridRegion{MinRow: 1, MaxRow: 0, MinCol: 1, MaxCol: 2}},
	}
	for _, o := range bad {
		app := NewUI()
		if _, err := app.AddPixelGrid(o); err == nil {
			t.Fatalf("invalid options accepted: %+v", o)
		}
		if len(app.widgets) != 0 {
			t.Fatalf("invalid options registered widgets: %+v", o)
		}
	}

	app, grid := pixelGridFixture(t, PixelGridOptions{})
	if grid.Rows() != 5 || grid.Cols() != 6 || grid.Zoom() != 1 {
		t.Fatalf("defaults: %d×%d zoom %g", grid.Rows(), grid.Cols(), grid.Zoom())
	}
	if _, ok := app.Lookup("pixels"); !ok {
		t.Fatal("grid root missing")
	}
}

func TestPixelGridKeyboardSelection(t *testing.T) {
	var selected []PixelGridSelection
	app, grid := pixelGridFixture(t, PixelGridOptions{
		OnSelect: func(s PixelGridSelection) { selected = append(selected, s) },
	})
	if !app.FocusWidget("pixels") {
		t.Fatal("custom grid did not take focus")
	}
	app.KeyDown(KeyRight, false)
	app.KeyDown(KeyDown, false)
	if grid.Cursor() != (PixelGridPoint{Row: 1, Col: 1}) {
		t.Fatalf("cursor %+v", grid.Cursor())
	}
	if grid.Selection() != (PixelGridRegion{1, 1, 1, 1}) {
		t.Fatalf("collapsed selection %+v", grid.Selection())
	}
	app.KeyDown(KeyRight, true)
	app.KeyDown(KeyDown, true)
	if grid.Cursor() != (PixelGridPoint{Row: 2, Col: 2}) {
		t.Fatalf("extended cursor %+v", grid.Cursor())
	}
	if grid.Selection() != (PixelGridRegion{1, 1, 2, 2}) {
		t.Fatalf("extended selection %+v", grid.Selection())
	}
	app.KeyDown(KeyHome, false)
	if grid.Cursor() != (PixelGridPoint{Row: 2, Col: 0}) || grid.Selection() != (PixelGridRegion{2, 0, 2, 0}) {
		t.Fatalf("Home: %+v %+v", grid.Cursor(), grid.Selection())
	}
	app.KeyDown(KeyEnd, false)
	if grid.Cursor() != (PixelGridPoint{Row: 2, Col: 5}) {
		t.Fatalf("End: %+v", grid.Cursor())
	}
	app.KeyDown(KeyPageDown, false)
	if grid.Cursor().Row != 4 {
		t.Fatalf("PageDown: %+v", grid.Cursor())
	}
	app.KeyDown(KeyHome, false)
	app.KeyDown(KeyDown, false)
	app.KeyDown(KeyNumpadAdd, false)
	if got := grid.Zoom(); math.Abs(got-1.25) > 1e-9 {
		t.Fatalf("zoom %g", got)
	}
	app.KeyDown(KeyNumpad0, false)
	if grid.Zoom() != 1 {
		t.Fatalf("zoom reset %g", grid.Zoom())
	}
	if len(selected) == 0 {
		t.Fatal("OnSelect was never called")
	}

	// Ctrl/Cmd navigation reaches grid corners.
	app.KeyDownWithModifiers(KeyEnd, Modifiers{Control: true})
	if grid.Cursor() != (PixelGridPoint{Row: 4, Col: 5}) {
		t.Fatalf("Ctrl+End: %+v", grid.Cursor())
	}
	app.KeyDownWithModifiers(KeyHome, Modifiers{Control: true})
	if grid.Cursor() != (PixelGridPoint{}) {
		t.Fatalf("Ctrl+Home: %+v", grid.Cursor())
	}
	app.KeyDown(KeyEscape, false)
	if grid.Selection().CellCount() != 1 {
		t.Fatalf("Escape left a selection: %+v", grid.Selection())
	}
}

func TestPixelGridApplicationControlledEdits(t *testing.T) {
	var edits []PixelGridEdit
	reject := false
	app, grid := pixelGridFixture(t, PixelGridOptions{
		Rows: 2, Cols: 2,
		OnEdit: func(e PixelGridEdit) (PixelGridCell, bool) {
			edits = append(edits, e)
			if reject {
				return PixelGridCell{}, false
			}
			return e.Cell, true
		},
	})
	if !app.FocusWidget("pixels") {
		t.Fatal("focus")
	}
	app.TextInput("A")
	cell, _ := grid.Cell(0, 0)
	if cell.Text != "A" {
		t.Fatalf("typed cell %+v", cell)
	}
	if grid.Cursor() != (PixelGridPoint{Row: 0, Col: 1}) {
		t.Fatalf("text edit did not advance: %+v", grid.Cursor())
	}
	app.TextInput("BC")
	cell, _ = grid.Cell(0, 1)
	if cell.Text != "BC" || grid.Cursor() != (PixelGridPoint{Row: 0, Col: 1}) {
		t.Fatalf("multi-character text: %+v cursor %+v", cell, grid.Cursor())
	}
	reject = true
	app.TextInput("Z")
	cell, _ = grid.Cell(0, 1)
	if cell.Text != "BC" {
		t.Fatalf("rejected edit changed the cell: %+v", cell)
	}
	reject = false
	app.KeyDown(KeyDelete, false)
	cell, _ = grid.Cell(0, 1)
	if cell != (PixelGridCell{}) || edits[len(edits)-1].Kind != PixelGridClear {
		t.Fatalf("clear edit: %+v %+v", cell, edits[len(edits)-1])
	}

	ink := RGB(0x112233)
	grid.SetInk(ink)
	grid.SelectAll()
	app.KeyDown(KeySpace, false)
	for _, cell := range grid.Cells() {
		if cell.Color != ink {
			t.Fatalf("paint left %+v, want %v", cell, ink)
		}
	}
	if edits[len(edits)-1].Kind != PixelGridPaint || edits[len(edits)-1].Ink != ink {
		t.Fatalf("paint edit was not reported: %+v", edits[len(edits)-1])
	}

	// Application writes bypass OnEdit.
	if err := grid.SetCell(1, 1, PixelGridCell{Text: "x", Color: ink}); err != nil {
		t.Fatal(err)
	}
	if err := grid.SetCells([]PixelGridCell{{Text: "only"}}); err != nil {
		t.Fatal(err)
	}
	if cell, _ := grid.Cell(0, 0); cell.Text != "only" {
		t.Fatalf("SetCells did not replace: %+v", cell)
	}
	if err := grid.SetCells(make([]PixelGridCell, 5)); err == nil {
		t.Fatal("oversized cell buffer accepted")
	}
	if err := grid.SetCell(2, 0, PixelGridCell{}); err == nil {
		t.Fatal("out-of-range SetCell accepted")
	}
}

func TestPixelGridPointerSelectionInspectionAndActivation(t *testing.T) {
	var inspected []struct {
		p    PixelGridPoint
		cell PixelGridCell
		ok   bool
	}
	activations := 0
	app, grid := pixelGridFixture(t, PixelGridOptions{
		Rows: 4, Cols: 4, CellSize: 20,
		Cells: []PixelGridCell{{Text: "a"}, {Text: "b"}, {Text: "c"}, {Text: "d"}},
		OnInspect: func(p PixelGridPoint, c PixelGridCell, ok bool) {
			inspected = append(inspected, struct {
				p    PixelGridPoint
				cell PixelGridCell
				ok   bool
			}{p, c, ok})
		},
		OnActivate: func(PixelGridSelection) { activations++ },
	})
	// 4×4 at 20px is 80×80, centered in the 400×320 body.
	first := grid.CellBounds(PixelGridPoint{Row: 2, Col: 1})
	if first.X != 180 || first.Y != 160 || first.W != 20 || first.H != 20 {
		t.Fatalf("centered cell bounds %+v", first)
	}
	x, y := first.X+first.W/2, first.Y+first.H/2
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if grid.Cursor() != (PixelGridPoint{Row: 2, Col: 1}) {
		t.Fatalf("pointer cursor %+v", grid.Cursor())
	}
	if app.Focused() != "pixels" {
		t.Fatalf("pointer did not focus the grid: %q", app.Focused())
	}

	// Drag extends the selection from the press cell.
	second := grid.CellBounds(PixelGridPoint{Row: 3, Col: 3})
	app.PointerDown(first.X+2, first.Y+2)
	app.PointerMove(second.X+2, second.Y+2)
	app.PointerUp(second.X+2, second.Y+2)
	if grid.Selection() != (PixelGridRegion{2, 1, 3, 3}) {
		t.Fatalf("drag selection %+v", grid.Selection())
	}

	// Double-click activates the cell.
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if activations != 1 {
		t.Fatalf("activations %d", activations)
	}

	// Hover inspection reports the hovered cell and clears when leaving.
	app.PointerMove(second.X+2, second.Y+2)
	if len(inspected) == 0 || !inspected[len(inspected)-1].ok || inspected[len(inspected)-1].p != (PixelGridPoint{Row: 3, Col: 3}) {
		t.Fatalf("hover inspection %+v", inspected)
	}
	app.PointerMove(4, 4)
	if len(inspected) < 2 || inspected[len(inspected)-1].ok {
		t.Fatalf("hover leave was not reported: %+v", inspected)
	}
}

func TestPixelGridZoomAndCrispPitch(t *testing.T) {
	var zooms []float64
	app, grid := pixelGridFixture(t, PixelGridOptions{
		Rows: 3, Cols: 3, CellSize: 15.4, Zoom: 1, MinZoom: .5, MaxZoom: 4,
		OnZoom: func(z float64) { zooms = append(zooms, z) },
	})
	if b := grid.CellBounds(PixelGridPoint{}); b.W != 15 {
		t.Fatalf("fractional pitch was not snapped: %+v", b)
	}
	if err := grid.SetZoom(1.5); err != nil {
		t.Fatal(err)
	}
	if b := grid.CellBounds(PixelGridPoint{}); b.W != 23 {
		t.Fatalf("zoomed pitch %+v", b)
	}
	if err := grid.SetZoom(9); err == nil {
		t.Fatal("out-of-range zoom accepted")
	}
	if err := grid.ZoomBy(100); err != nil {
		t.Fatal(err)
	}
	if grid.Zoom() != 4 {
		t.Fatalf("ZoomBy did not clamp: %g", grid.Zoom())
	}
	if err := grid.ZoomBy(0); err == nil {
		t.Fatal("zero zoom factor accepted")
	}
	if len(zooms) != 2 {
		t.Fatalf("OnZoom calls %v", zooms)
	}
	if err := app.Layout(Rect{W: 400, H: 40}); err != nil {
		t.Fatal(err)
	}
}

func TestPixelGridAccessibilityAndPaint(t *testing.T) {
	app, grid := pixelGridFixture(t, PixelGridOptions{
		Rows: 2, Cols: 2, CellSize: 20, Label: "Sprite",
		Cells: []PixelGridCell{{Color: RGB(0x102030)}, {Text: "R"}, {Color: RGB(0xf0f0f0)}, {Text: "B"}},
	})
	var node AccessibilityNode
	for _, n := range app.AccessibilityTree() {
		if n.WidgetID == "pixels" {
			node = n
		}
	}
	if node.ID == 0 || node.Role != AccessibilityGroup || !strings.Contains(node.Name, "Sprite, row 1, column 1") {
		t.Fatalf("accessibility node %+v", node)
	}
	if !app.FocusWidget("pixels") {
		t.Fatal("focus")
	}
	app.KeyDown(KeyRight, false)
	for _, n := range app.AccessibilityTree() {
		if n.WidgetID == "pixels" {
			node = n
		}
	}
	if !strings.Contains(node.Name, "row 1, column 2") {
		t.Fatalf("accessible name did not follow the cursor: %q", node.Name)
	}
	grid.SelectAll()
	for _, n := range app.AccessibilityTree() {
		if n.WidgetID == "pixels" {
			node = n
		}
	}
	if !strings.Contains(node.Name, "selected") {
		t.Fatalf("accessible name did not describe the selection: %q", node.Name)
	}

	r, backend := gpuRoutingRenderer(t, 400, 320, 1, NeutralLight())
	grid.paint(r, grid.root, app.worldBounds(grid.root))
	if backend.fills < 4 {
		t.Fatalf("paint emitted %d fills", backend.fills)
	}
	if backend.texts != 2 {
		t.Fatalf("paint emitted %d cell texts, want 2", backend.texts)
	}
}

func TestPixelGridSetSelectionAndPointResolution(t *testing.T) {
	app, grid := pixelGridFixture(t, PixelGridOptions{Rows: 4, Cols: 4})
	if err := grid.SetSelection(PixelGridRegion{3, 3, 1, 1}); err != nil {
		t.Fatal(err)
	}
	if grid.Selection() != (PixelGridRegion{1, 1, 3, 3}) || grid.Cursor() != (PixelGridPoint{Row: 3, Col: 3}) {
		t.Fatalf("normalized selection %+v cursor %+v", grid.Selection(), grid.Cursor())
	}
	if err := grid.SetSelection(PixelGridRegion{0, 0, 4, 4}); err == nil {
		t.Fatal("out-of-range selection accepted")
	}
	if err := grid.SetCursor(PixelGridPoint{Row: -1, Col: 0}); err == nil {
		t.Fatal("out-of-range cursor accepted")
	}
	b := grid.CellBounds(PixelGridPoint{Row: 1, Col: 2})
	p, cell, ok := grid.CellAt(b.X+b.W/2, b.Y+b.H/2)
	if !ok || p != (PixelGridPoint{Row: 1, Col: 2}) || cell != (PixelGridCell{}) {
		t.Fatalf("CellAt %+v %+v %v", p, cell, ok)
	}
	if _, ok := grid.PointAt(0, 0); ok {
		t.Fatal("margin around a centered grid resolved to a cell")
	}
	if _, _, ok := grid.CellAt(-1, -1); ok {
		t.Fatal("outside point resolved to a cell")
	}
	app.PointerMove(1, 1) // hit an empty root position without panicking
}
