package constructor

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func labelled(id, label string) *viewdoc.Node {
	return &viewdoc.Node{ID: id, Type: "button", Name: label, Props: map[string]any{"label": label}}
}

// besideFixture is two buttons down a page, with the Library showing Button.
func besideFixture(t *testing.T, nodes ...*viewdoc.Node) *Editor {
	t.Helper()
	e := editorWith(t, nodes...)
	e.UI.MeasureWidget = measureFixed
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.refresh()
	e.Tick()
	typeSearch(t, e, "button")
	return e
}

func ids(nodes []*viewdoc.Node) string {
	names := make([]string, len(nodes))
	for i, n := range nodes {
		names[i] = n.ID
	}
	return strings.Join(names, ",")
}

// wrapped returns the row now at index of the page.
func wrapped(t *testing.T, e *Editor, index int) *viewdoc.Node {
	t.Helper()
	row := e.Document.CurrentWindow().Root.Children[index]
	if row.Type != "row" {
		t.Fatalf("page holds %s; status %q", ids(e.Document.CurrentWindow().Root.Children), e.Status)
	}
	return row
}

func TestDroppingOnASiblingsEdgePutsThemSideBySide(t *testing.T) {
	for name, tc := range map[string]struct {
		x    func(fluidui.Rect) float64
		want func(added string) string
	}{
		"right edge": {
			x:    func(b fluidui.Rect) float64 { return b.X + b.W - 3 },
			want: func(added string) string { return "a," + added },
		},
		"left edge": {
			x:    func(b fluidui.Rect) float64 { return b.X + 3 },
			want: func(added string) string { return added + ",a" },
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
			steps := e.Document.History().Total
			b, _ := e.UI.Bounds("design-hit:a")
			dragTo(t, e, "palette:button", tc.x(b), b.Y+b.H/2)
			row := wrapped(t, e, 0)
			added := e.Document.Selected
			if e.Document.Node(added).Type != "button" {
				t.Fatalf("selected %s", added)
			}
			if got := ids(row.Children); got != tc.want(added) {
				t.Fatalf("row holds %s", got)
			}
			if got := ids(e.Document.CurrentWindow().Root.Children); got != row.ID+",b" {
				t.Fatalf("page holds %s", got)
			}
			if got := e.Document.History().Total; got != steps+1 {
				t.Fatalf("took %d Undo steps", got-steps)
			}
			assertShown(t, e, added)
			left, _ := e.UI.Bounds(viewdoc.WidgetID(row.Children[0].ID))
			right, _ := e.UI.Bounds(viewdoc.WidgetID(row.Children[1].ID))
			if left.Y != right.Y || left.X+left.W > right.X {
				t.Fatalf("not side by side: %+v and %+v", left, right)
			}
			editorClick(t, e, "editor:undo")
			if got := ids(e.Document.CurrentWindow().Root.Children); got != "a,b" {
				t.Fatalf("one Undo left %s", got)
			}
		})
	}
}

func TestDroppingJustPastAShortControlPutsThemSideBySide(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
	b, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "palette:button", b.X+b.W+24, b.Y+b.H/2)
	if got := wrapped(t, e, 0).Children[0].ID; got != "a" {
		t.Fatalf("first in the row is %s", got)
	}
}

func TestDraggingASiblingBesideAnotherMovesIt(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("x", "Other"), labelled("b", "Delete"))
	target, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "design-hit:b", target.X+target.W-3, target.Y+target.H/2)
	row := wrapped(t, e, 0)
	if got := ids(row.Children); got != "a,b" {
		t.Fatalf("row holds %s", got)
	}
	if got := ids(e.Document.CurrentWindow().Root.Children); got != row.ID+",x" {
		t.Fatalf("page holds %s", got)
	}
	if e.Document.Selected != "b" {
		t.Fatalf("selected %s", e.Document.Selected)
	}
	editorClick(t, e, "editor:undo")
	if got := ids(e.Document.CurrentWindow().Root.Children); got != "a,x,b" {
		t.Fatalf("one Undo left %s", got)
	}
}

func TestDroppingARowBesideAControlKeepsIDsApart(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"))
	typeSearch(t, e, "row")
	b, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "palette:row", b.X+b.W-3, b.Y+b.H/2)
	row := wrapped(t, e, 0)
	if len(row.Children) != 2 || row.Children[1].Type != "row" || row.Children[1].ID == row.ID {
		t.Fatalf("row %s holds %s", row.ID, ids(row.Children))
	}
}

func TestTheMiddleOfAControlStillPlacesAboveOrBelow(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
	b, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "palette:button", b.X+b.W/2, b.Y+b.H-3)
	root := e.Document.CurrentWindow().Root
	if got := ids(root.Children); got != "a,"+e.Document.Selected+",b" {
		t.Fatalf("page holds %s", got)
	}
}

func TestAnEdgeInARowIsARowSlot(t *testing.T) {
	e := besideFixture(t, &viewdoc.Node{ID: "r", Type: "row", Children: []*viewdoc.Node{labelled("a", "Add"), labelled("b", "Delete")}})
	b, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "palette:button", b.X+b.W-3, b.Y+b.H/2)
	row := e.Document.Node("r")
	if got := ids(row.Children); got != "a,"+e.Document.Selected+",b" {
		t.Fatalf("row holds %s", got)
	}
	if got := ids(e.Document.CurrentWindow().Root.Children); got != "r" {
		t.Fatalf("a row was wrapped in a row: %s", got)
	}
}

func TestAContainersInsetStillDropsInsideIt(t *testing.T) {
	e := besideFixture(t, &viewdoc.Node{ID: "c", Type: "card", Props: map[string]any{"padding": "24px"}, Children: []*viewdoc.Node{labelled("a", "Add")}})
	b, _ := e.UI.Bounds("design-hit:c")
	dragTo(t, e, "palette:button", b.X+10, b.Y+b.H/2)
	if got := ids(e.Document.Node("c").Children); got != "a,"+e.Document.Selected {
		t.Fatalf("card holds %s; status %q", got, e.Status)
	}
}

func TestADraggedControlIsNotPlacedBesideItself(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
	b, _ := e.UI.Bounds("design-hit:a")
	e.Status = "ready"
	dragTo(t, e, "design-hit:a", b.X+b.W-2, b.Y+b.H/2)
	if got := ids(e.Document.CurrentWindow().Root.Children); got != "a,b" {
		t.Fatalf("page holds %s", got)
	}
	if e.Status != "ready" {
		t.Fatalf("a drag that went nowhere says %q", e.Status)
	}
}

func TestLayersOffersNoSideBySide(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
	chooseLibraryView(t, e, "Layers")
	layer, _ := e.layerBounds("a")
	dragTo(t, e, "design-hit:b", layer.X+layer.W-3, layer.Y+4)
	if got := ids(e.Document.CurrentWindow().Root.Children); got != "b,a" {
		t.Fatalf("a layer's edge means nothing about layout: page holds %s", got)
	}
}

func TestTheDropShowsWhichSideBeforeItLands(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"), labelled("b", "Delete"))
	source, _ := e.UI.Bounds("palette:button")
	b, _ := e.UI.Bounds("design-hit:a")
	x, y := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+10, y)
	e.UI.PointerMove(b.X+b.W-3, b.Y+b.H/2)
	if !e.drop.valid || e.drop.beside != "a" || e.drop.before {
		t.Fatalf("drop %+v", e.drop)
	}
	if bar := e.drop.bounds; bar.H != b.H || bar.W > 4 || bar.X < b.X+b.W-4 {
		t.Fatalf("the indicator is not an edge of %+v: %+v", b, bar)
	}
	e.UI.PointerMove(b.X+3, b.Y+b.H/2)
	if !e.drop.valid || e.drop.beside != "a" || !e.drop.before {
		t.Fatalf("drop %+v", e.drop)
	}
	if bar := e.drop.bounds; bar.X > b.X {
		t.Fatalf("the indicator is not at the left of %+v: %+v", b, bar)
	}
	e.UI.CancelDrag()
}

func TestSideBySideSavesAsAValidProject(t *testing.T) {
	e := besideFixture(t, labelled("a", "Add"))
	b, _ := e.UI.Bounds("design-hit:a")
	dragTo(t, e, "palette:button", b.X+b.W-3, b.Y+b.H/2)
	data, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	var project viewdoc.Project
	if err := json.Unmarshal(data, &project); err != nil {
		t.Fatal(err)
	}
	if err := viewdoc.CheckProject(&project); err != nil {
		t.Fatal(err)
	}
}

// TestADropBetweenTwoControlsGoesIntoThatGap: the room between two controls of a
// stack draws a drop into it, rather than sending it to the end of the stack.
func TestADropBetweenTwoControlsGoesIntoThatGap(t *testing.T) {
	e := besideFixture(t, &viewdoc.Node{ID: "c", Type: "column", Props: map[string]any{"gap": "40px"}, Children: []*viewdoc.Node{labelled("a", "Add"), labelled("b", "Bin"), labelled("z", "Zap")}})
	a, _ := e.UI.Bounds(viewdoc.WidgetID("a"))
	b, _ := e.UI.Bounds(viewdoc.WidgetID("b"))
	if b.Y-(a.Y+a.H) < 8 {
		t.Fatalf("no room between the controls: %+v %+v", a, b)
	}
	dragTo(t, e, "palette:button", a.X+a.W/2, (a.Y+a.H+b.Y)/2)
	if got := ids(e.Document.Node("c").Children); got != "a,"+e.Document.Selected+",b,z" {
		t.Fatalf("column holds %s; status %q", got, e.Status)
	}
}

// TestMovingAControlIntoAGapPutsItThere: a control already on the page is drawn into
// the gap it is dropped in, as a new one from the Library is.
func TestMovingAControlIntoAGapPutsItThere(t *testing.T) {
	e := besideFixture(t, &viewdoc.Node{ID: "c", Type: "column", Props: map[string]any{"gap": "40px"}, Children: []*viewdoc.Node{labelled("a", "Add"), labelled("b", "Bin"), labelled("z", "Zap")}})
	a, _ := e.UI.Bounds(viewdoc.WidgetID("a"))
	b, _ := e.UI.Bounds(viewdoc.WidgetID("b"))
	dragTo(t, e, "design-hit:z", a.X+a.W/2, (a.Y+a.H+b.Y)/2)
	if got := ids(e.Document.Node("c").Children); got != "a,z,b" {
		t.Fatalf("column holds %s; status %q", got, e.Status)
	}
}

// TestADropBesideAControlIsNotDrawnIntoAGap: the magnet is the gap and a little round
// it; the room beside a short control, level with it, is still a drop at the end.
func TestADropBesideAControlIsNotDrawnIntoAGap(t *testing.T) {
	wide := &viewdoc.Node{ID: "h", Type: "heading", Props: map[string]any{"text": "A heading wide enough to leave room beside the buttons under it"}}
	e := besideFixture(t, &viewdoc.Node{ID: "c", Type: "column", Props: map[string]any{"gap": "40px"}, Children: []*viewdoc.Node{wide, labelled("a", "Add"), labelled("b", "Bin")}})
	h, _ := e.UI.Bounds(viewdoc.WidgetID("h"))
	a, _ := e.UI.Bounds(viewdoc.WidgetID("a"))
	if h.X+h.W-(a.X+a.W) < besideReach+40 {
		t.Skipf("no room beside the button: heading %+v, button %+v", h, a)
	}
	dragTo(t, e, "palette:button", h.X+h.W-10, a.Y+a.H/2)
	if got := ids(e.Document.Node("c").Children); got != "h,a,b,"+e.Document.Selected {
		t.Fatalf("column holds %s; status %q", got, e.Status)
	}
}
