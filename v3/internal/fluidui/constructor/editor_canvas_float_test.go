package constructor

import (
	"math"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// floatedEditor has the Library floating over the page, already where it was put.
func floatedEditor(t *testing.T) (*Editor, fluidui.Rect) {
	t.Helper()
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	return e, floatPanel(t, e, "library", fluidui.Rect{X: 300, Y: 180, W: 360, H: 420})
}

// floatPanel floats a panel with nothing moving, and says where its content is.
func floatPanel(t *testing.T, e *Editor, panel string, at fluidui.Rect) fluidui.Rect {
	t.Helper()
	e.Workspace.Transition = fluidui.Transition{}
	if err := e.Workspace.Float(panel, at); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	return editorBounds(t, e, e.Workspace.ContentID(panel))
}

func middle(b fluidui.Rect) (float64, float64) { return b.X + b.W/2, b.Y + b.H/2 }

// hoverAt is what the pointer is on there.
func hoverAt(e *Editor, x, y float64) string {
	e.UI.PointerMove(x, y)
	return e.UI.Hovered()
}

func TestAFloatingPanelsControlsTakeThePointerOverTheCanvas(t *testing.T) {
	e, _ := floatedEditor(t)
	search := editorBounds(t, e, "editor:search")
	x, y := middle(search)
	page := e.Document.Selected
	if got, ok := cutHitID(hoverAt(e, x, y)); ok {
		t.Fatalf("the design's %q has the pointer over the Library's search", got)
	}
	if !withinHit(e, x, y) {
		t.Fatal("the page does not lie under the search, so this shows nothing")
	}
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
	if e.UI.Focused() != "editor:search" {
		t.Fatalf("the click reached %q", e.UI.Focused())
	}
	if e.Document.Selected != page {
		t.Fatalf("the click selected %q under the panel", e.Document.Selected)
	}
}

// withinHit says whether a shown design hit lies under a point.
func withinHit(e *Editor, x, y float64) bool {
	return slices.ContainsFunc(e.hits, func(w *fluidui.Widget) bool {
		b, ok := e.UI.Bounds(w.ID)
		return ok && !w.Hidden && b.Contains(x, y)
	})
}

func TestTheCanvasAnswersBesideAFloatingPanel(t *testing.T) {
	e, panel := floatedEditor(t)
	x, y := panel.X+panel.W+24, panel.Y+60
	got, ok := cutHitID(hoverAt(e, x, y))
	if !ok {
		t.Fatalf("%q has the pointer beside the panel", e.UI.Hovered())
	}
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
	if e.Document.Selected != got {
		t.Fatalf("selected %q, not %q", e.Document.Selected, got)
	}
}

func TestNoPointOfAFloatingPanelReachesTheCanvas(t *testing.T) {
	skipSlow(t)
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	at := fluidui.Rect{X: 300, Y: 180, W: 360, H: 420}
	floatPanel(t, e, "library", at)
	workspace := editorBounds(t, e, "workspace")
	float := fluidui.Rect{X: workspace.X + at.X, Y: workspace.Y + at.Y, W: at.W, H: at.H}
	for x := float.X + .5; x < float.X+float.W; x += 3 {
		for y := float.Y + .5; y < float.Y+float.H; y += 3 {
			if got, ok := cutHitID(hoverAt(e, x, y)); ok {
				t.Fatalf("the design's %q has the pointer at %v,%v on the panel %+v", got, x, y, float)
			}
		}
	}
}

func TestHandlesUnderAFloatingPanelStayPutAndCovered(t *testing.T) {
	e, panel := floatedEditor(t)
	id := "preferences"
	e.selectNodeWithModifiers(id, fluidui.Modifiers{})
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	selection := editorBounds(t, e, "design-hit:"+id)
	hit := false
	for _, handle := range resizeHandles {
		name := "design-resize:" + handle.name
		b := editorBounds(t, e, name)
		cx, cy := selection.X+selection.W*(handle.x+1)/2, selection.Y+selection.H*(handle.y+1)/2
		x, y := middle(b)
		if math.Abs(x-cx) > .01 || math.Abs(y-cy) > .01 {
			t.Fatalf("%s is at %.1f,%.1f, not on the selection at %.1f,%.1f", name, x, y, cx, cy)
		}
		if panel.Contains(x, y) {
			hit = true
			if got := hoverAt(e, x, y); got == name {
				t.Fatalf("%s has the pointer through the panel", name)
			}
		} else if e.canvasShows().Contains(x, y) && !panelFrame(e).Contains(x, y) {
			if got := hoverAt(e, x, y); got != name {
				t.Fatalf("%q is over %s beside the panel", got, name)
			}
		}
	}
	if !hit {
		t.Fatalf("no handle of %+v under the panel %+v", selection, panel)
	}
}

// panelFrame is the Library's float, a little past its content.
func panelFrame(e *Editor) fluidui.Rect {
	b, _ := e.UI.Bounds(e.Workspace.ContentID("library"))
	return fluidui.Rect{X: b.X - 12, Y: b.Y - 40, W: b.W + 24, H: b.H + 52}
}

func TestAHandleBesideAFloatingPanelStillResizes(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	floatPanel(t, e, "library", fluidui.Rect{X: 8, Y: 8, W: 100, H: 100})
	id := e.Document.CurrentWindow().Root.Children[0].ID
	e.selectNodeWithModifiers(id, fluidui.Modifiers{})
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	before := editorBounds(t, e, "design-hit:"+id)
	dragHandle(t, e, "s", 0, 20)
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if after := editorBounds(t, e, "design-hit:"+id); after.H <= before.H {
		t.Fatalf("still %v tall, from %v", after.H, before.H)
	}
}

func TestAMarkOnTheCanvasFollowsTheCanvasIntoAFloat(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	canvas := floatPanel(t, e, "canvas", fluidui.Rect{X: 120, Y: 60, W: 900, H: 640})
	id := e.Document.CurrentWindow().Root.Children[0].ID
	design := editorBounds(t, e, viewdoc.WidgetID(id))
	hit := editorBounds(t, e, "design-hit:"+id)
	if want := intersection(design, canvas); hit != want {
		t.Fatalf("the hit is at %+v, and the control it is for shows at %+v", hit, want)
	}
	x, y := middle(hit)
	if got, ok := cutHitID(hoverAt(e, x, y)); !ok || got != id {
		t.Fatalf("%q has the pointer on the floating canvas", e.UI.Hovered())
	}

	// A second float over the first takes the pointer, and the canvas has what is left.
	over := floatPanel(t, e, "library", fluidui.Rect{X: 160, Y: 120, W: 300, H: 300})
	x, y = middle(over)
	if _, ok := cutHitID(hoverAt(e, x, y)); ok || !withinHit(e, x, y) {
		t.Fatalf("%q has the pointer on the panel over the floating canvas", e.UI.Hovered())
	}
}

func TestACanvasThatHasComeOutOfHidingKeepsItsMarks(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	e.Workspace.Transition = fluidui.Transition{}
	if err := e.Workspace.SetAutoHide("canvas", true); err != nil {
		t.Fatal(err)
	}
	if err := e.Workspace.Activate("canvas"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	id := e.Document.CurrentWindow().Root.Children[0].ID
	x, y := middle(editorBounds(t, e, "design-hit:"+id))
	if got, ok := cutHitID(hoverAt(e, x, y)); !ok || got != id {
		t.Fatalf("%q has the pointer on the canvas that came out", e.UI.Hovered())
	}
}

func TestAnAutoHiddenPanelThatHasComeOutIsOverTheCanvas(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 640, H: 800})
	e.Workspace.Transition = fluidui.Transition{}
	if err := e.Workspace.SetAutoHide("inspector", true); err != nil {
		t.Fatal(err)
	}
	if err := e.Workspace.SetAutoHide("library", true); err != nil {
		t.Fatal(err)
	}
	if err := e.Workspace.Activate("library"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	panel := editorBounds(t, e, e.Workspace.ContentID("library"))
	page := editorBounds(t, e, e.canvasRoot)
	x, y := panel.X+panel.W-8, page.Y+40
	if !withinHit(e, x, y) || !panel.Contains(x, y) {
		t.Fatalf("the page %+v does not lie under the panel %+v, so this shows nothing", page, panel)
	}
	if got, ok := cutHitID(hoverAt(e, x, y)); ok {
		t.Fatalf("the design's %q has the pointer on the panel that came out", got)
	}
}

func TestADialogAndAPopoverAreOverTheCanvas(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	id := e.Document.CurrentWindow().Root.Children[0].ID
	hit := editorBounds(t, e, "design-hit:"+id)
	x, y := middle(hit)
	popover := &fluidui.Widget{ID: "test:popover", Kind: fluidui.PopoverKind, Bounds: fluidui.Rect{X: x - 60, Y: y - 40, W: 120, H: 80}}
	if err := e.UI.Add(popover); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.OpenOverlay(popover.ID); err != nil {
		t.Fatal(err)
	}
	if got := hoverAt(e, x, y); got != popover.ID {
		t.Fatalf("%q has the pointer on the popover", got)
	}
	if err := e.UI.CloseOverlay(popover.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.OpenOverlay("editor:project-dialog"); err != nil {
		t.Fatal(err)
	}
	if _, ok := cutHitID(hoverAt(e, x, y)); ok {
		t.Fatalf("%q has the pointer behind a dialog", e.UI.Hovered())
	}
}

// TestPanelsPaintOverWhatIsOnTheCanvas records what paints, in the order it does. The
// marks have to come after the design and before anything in a panel over them.
func TestPanelsPaintOverWhatIsOnTheCanvas(t *testing.T) {
	e, panel := floatedEditor(t)
	id := e.Document.CurrentWindow().Root.Children[0].ID
	e.selectNodeWithModifiers(id, fluidui.Modifiers{})
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()

	var painted []string
	note := func(name string, w *fluidui.Widget) {
		paint := w.Paint
		w.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
			painted = append(painted, name)
			paint(r, b)
		}
	}
	lookup := func(name string) *fluidui.Widget {
		w, ok := e.UI.Lookup(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		return w
	}
	note("handle", lookup("design-resize:se"))
	note("edge", lookup("design-window:n"))
	note("hit", lookup("design-hit:"+id))
	note("board", lookup("editor:canvas-background"))
	over := &fluidui.Widget{ID: "test:over", Parent: e.Workspace.ContentID("library"), Kind: fluidui.CustomKind, Bounds: fluidui.Rect{W: panel.W, H: panel.H}, Paint: func(*fluidui.Renderer, fluidui.Rect) {
		painted = append(painted, "panel")
	}}
	if err := e.UI.Add(over); err != nil {
		t.Fatal(err)
	}
	r, err := testrender.New(1280, 800, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.UI.Draw(r)

	last := func(name string) int {
		i := slices.Index(painted, name)
		if i < 0 {
			t.Fatalf("%s did not paint: %v", name, painted)
		}
		return i
	}
	for _, mark := range []string{"hit", "edge", "handle"} {
		if last(mark) < last("board") {
			t.Fatalf("%s painted under the canvas: %v", mark, painted)
		}
		if last(mark) > last("panel") {
			t.Fatalf("%s painted over the floating panel: %v", mark, painted)
		}
	}
}

func TestPinsAreOnTheCanvasToo(t *testing.T) {
	e, _, _ := wiringEditor(t)
	if w, ok := e.UI.Lookup(wiringPins); !ok || w.Parent != canvasMarks {
		t.Fatal("the pins are not on the canvas's layer")
	}
	node := e.wiring.layout.nodes[0]
	origin := editorBounds(t, e, e.canvasRoot)
	pin := node.pin()
	x, y := origin.X+pin.X*e.zoom, origin.Y+pin.Y*e.zoom
	if got := hoverAt(e, x, y); got != wiringPins {
		t.Fatalf("%q has the pointer on a node's pin", got)
	}
	shows := e.canvasShows()
	at := fluidui.Rect{X: x - shows.X - 120, Y: y - shows.Y - 160, W: 240, H: 320}
	floatPanel(t, e, "inspector", at)
	settleWiring(t, e)
	if pin := e.wiring.layout.nodes[0].pin(); pin != node.pin() {
		// The Inspector leaving gives the canvas more room: put the panel on the pin again.
		origin = editorBounds(t, e, e.canvasRoot)
		x, y = origin.X+pin.X*e.zoom, origin.Y+pin.Y*e.zoom
	}
	if got := hoverAt(e, x, y); got == wiringPins {
		t.Fatal("a pin has the pointer through a floating panel")
	}
}

func TestInlineEditingGoesUnderAFloatingPanel(t *testing.T) {
	e, _ := floatedEditor(t)
	if w, ok := e.UI.Lookup(canvasMarks); !ok || w.Parent != e.Workspace.ContentID("canvas") {
		t.Fatal("the layer is not in the canvas's panel")
	}
	e.beginInline("heading", "design-hit:heading")
	w, ok := e.UI.Lookup(inlineField)
	if !ok || w.Parent != canvasMarks {
		t.Fatal("the field is not on the canvas's layer")
	}
	got, want := editorBounds(t, e, inlineField), e.inlineBounds("design-hit:heading")
	// The same place, to within a rounding of the layout's arithmetic.
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	if !near(got.X, want.X) || !near(got.Y, want.Y) || !near(got.W, want.W) || !near(got.H, want.H) {
		t.Fatalf("the field is at %+v, and belongs at %+v", got, want)
	}
}

func TestADropOnAFloatingPanelStaysOutOfTheDesignBeneathIt(t *testing.T) {
	e := dropFixture(t)
	panel := floatPanel(t, e, "inspector", fluidui.Rect{X: 500, Y: 180, W: 360, H: 420})
	x, y := middle(panel)
	if !withinHit(e, x, y) {
		t.Fatal("the page does not lie under the panel, so this shows nothing")
	}
	count := func() (n int) {
		e.Document.CurrentWindow().Root.Walk(func(*viewdoc.Node) bool { n++; return true })
		return n
	}
	before := count()
	dragTo(t, e, "palette:button", x, y)
	if count() != before {
		t.Fatal("a drop on the panel went into the design under it")
	}
	if e.Status != "Not added: drop on the canvas, or on a layer" {
		t.Fatalf("the status says %q", e.Status)
	}

	// Beside the panel the same drop is the design's.
	dragTo(t, e, "palette:button", panel.X+panel.W+24, panel.Y+60)
	if count() != before+1 {
		t.Fatalf("a drop beside the panel did not land: %q", e.Status)
	}
}

// A design's title bar moves its window when it runs. On the canvas it is a component
// like any other, and no press anywhere there moves Constructor's window.
func TestATitleBarOnTheCanvasLeavesConstructorsWindowAlone(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	e.setWiring(false) // (the pins' layer would hide what this is looking for)
	if _, err := e.Document.Add("page", 0, "titlebar"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	shows := e.canvasShows()
	for x := shows.X; x < shows.X+shows.W; x += 4 {
		for y := shows.Y; y < shows.Y+shows.H; y += 4 {
			if e.UI.WindowDragAt(uihost.Key{}, x, y) {
				t.Fatalf("a press at %v,%v on the canvas moves the window", x, y)
			}
		}
	}
}
