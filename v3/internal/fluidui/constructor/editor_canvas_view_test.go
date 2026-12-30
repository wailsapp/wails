package constructor

import (
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func canvasEditor(t *testing.T, size fluidui.Rect) *Editor {
	t.Helper()
	e := editorFixture(t)
	layoutEditor(t, e, size)
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestADesignOpensFittedAndUnclippedAtTheSmallWindow(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	view, _ := e.UI.Bounds(canvasScroll)
	page, ok := e.UI.Bounds(e.canvasRoot)
	if !ok {
		t.Fatal("no page")
	}
	if page.X < view.X || page.Y < view.Y || page.X+page.W > view.X+view.W || page.Y+page.H > view.Y+view.H {
		t.Fatalf("page %+v clipped by canvas %+v at %v", page, view, e.zoom)
	}
	if e.zoom > 1 {
		t.Fatalf("a fitted page was enlarged to %v", e.zoom)
	}
}

func TestPrimaryZeroFitsAndShiftGivesActualSize(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	press := func(key fluidui.Key, mods fluidui.Modifiers) {
		t.Helper()
		if err := e.UI.KeyDownWithModifiers(key, mods); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	e.canvas.SetViewport(flow.Viewport{X: -500, Y: 300, Zoom: 2.5})
	press(fluidui.Key0, fluidui.Modifiers{Meta: true})
	if !e.canvasFitted || e.zoom > 1 {
		t.Fatalf("fitted %v at %v", e.canvasFitted, e.zoom)
	}
	e.canvas.SetViewport(flow.Viewport{Zoom: .4})
	press(fluidui.Key0, fluidui.Modifiers{Meta: true, Shift: true})
	if e.zoom != 1 {
		t.Fatalf("actual size is %v", e.zoom)
	}
	press(fluidui.KeyEqual, fluidui.Modifiers{Meta: true})
	if e.zoom != zoomStep {
		t.Fatalf("zoom in reached %v", e.zoom)
	}
	press(fluidui.KeyMinus, fluidui.Modifiers{Meta: true})
	if math.Abs(e.zoom-1) > 1e-9 {
		t.Fatalf("zoom out reached %v", e.zoom)
	}
}

func TestWorkspaceKeysStayTheWorkspaces(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	if err := e.UI.KeyDownWithModifiers(fluidui.Key1, fluidui.Modifiers{Meta: true}); err != nil {
		t.Fatal(err)
	}
	if e.stage != stageDesign || e.zoom != e.canvas.Viewport().Zoom {
		t.Fatalf("stage %q", e.stage)
	}
}

func TestTheZoomControlSaysWhereTheCanvasIs(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	e.setCanvasZoom(1.37)
	w := e.widgets["editor:zoom"]
	if w.Choice != "137%" {
		t.Fatalf("says %q", w.Choice)
	}
	e.chooseZoom("50%")
	if e.zoom != .5 || w.Choice != "50%" {
		t.Fatalf("zoom %v says %q", e.zoom, w.Choice)
	}
	e.chooseZoom(zoomFitChoice)
	if !e.canvasFitted {
		t.Fatal("Fit did not fit")
	}
}

func TestAFittedCanvasFollowsTheWindowUntilItIsMoved(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	before := e.canvas.Viewport()
	layoutEditor(t, e, fluidui.Rect{W: 1100, H: 700})
	if e.canvas.Viewport() == before {
		t.Fatal("a fitted canvas stayed put")
	}
	moved := flow.Viewport{X: 7, Y: 9, Zoom: 1.5}
	e.canvas.SetViewport(moved)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if e.canvas.Viewport() != moved {
		t.Fatal("the person's place was lost")
	}
}

func TestHitsStayOnTheDesignAtEveryPlace(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	e.selectNode("heading")
	for _, view := range []flow.Viewport{{X: 20, Y: 40, Zoom: .5}, {X: 60, Y: 60, Zoom: 1}, {X: 30, Y: 80, Zoom: 2}} {
		e.canvas.SetViewport(view)
		e.Tick()
		design, _ := e.UI.Bounds(viewdoc.WidgetID("heading"))
		canvas, _ := e.UI.Bounds(canvasScroll)
		right := min(design.X+design.W, canvas.X+canvas.W) // the canvas clips what runs past it
		hit, _ := e.UI.Bounds("design-hit:heading")
		if math.Abs(design.X-hit.X) > 1 || math.Abs(design.Y-hit.Y) > 1 || math.Abs(right-(hit.X+hit.W)) > 1 {
			t.Fatalf("at %+v: hit %+v, design %+v", view, hit, design)
		}
		handle, _ := e.UI.Bounds("design-resize:sw") // the side that stays in view
		if math.Abs(handle.X+handle.W/2-design.X) > 1 || math.Abs(handle.Y+handle.H/2-(design.Y+design.H)) > 1 {
			t.Fatalf("at %+v: handle %+v, design %+v", view, handle, design)
		}
	}
}

func TestAResizeIsInDesignPixelsAtEveryZoom(t *testing.T) {
	for _, zoom := range []float64{.5, 1, 2} {
		e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
		e.selectNode("heading")
		e.canvas.SetViewport(flow.Viewport{X: 40, Y: 60, Zoom: zoom})
		e.Tick()
		width, _, _ := e.laidOut("heading")
		dragHandle(t, e, "w", 40*zoom, 0)
		got := e.Document.Node("heading").Style["width"]
		want := viewdocPixels(width - 40)
		if got != want {
			t.Fatalf("zoom %v: width %q, want %q", zoom, got, want)
		}
	}
}

func TestSpaceGrabsTheCanvasOverItsContent(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	b, _ := e.UI.Bounds("design-hit:heading")
	x, y := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerDown(x, y) // a click, which leaves the control focused
	e.UI.PointerUp(x, y)
	e.Tick()
	if e.Document.Selected != "heading" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeySpace, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	before := e.canvas.Viewport()
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+30, y+20)
	e.UI.PointerUp(x+30, y+20)
	e.UI.KeyUpWithModifiers(fluidui.KeySpace, fluidui.Modifiers{})
	after := e.canvas.Viewport()
	if after.X != before.X+30 || after.Y != before.Y+20 {
		t.Fatalf("view %+v from %+v", after, before)
	}
	if e.Document.Dirty() {
		t.Fatal("a grab moved the control")
	}
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+30, y)
	e.UI.PointerUp(x+30, y)
	if e.canvas.Viewport() != after {
		t.Fatal("still grabbing after Space went up")
	}
}

// A control the keyboard reached can still be picked up with Space.
func TestSpaceStillPicksUpWhatTheKeyboardReached(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	if !e.UI.FocusWidget("design-hit:heading") {
		t.Fatal("no control to reach")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeySpace, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, active := e.UI.DragState(); !active {
		t.Fatal("Space did not pick it up")
	}
	e.UI.KeyDown(fluidui.KeyEscape, false)
}

func TestSpaceInAFieldIsASpace(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeySpace, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	b, _ := e.UI.Bounds(e.canvasRoot)
	before := e.canvas.Viewport()
	e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.UI.PointerMove(b.X+b.W/2+30, b.Y+b.H/2)
	e.UI.PointerUp(b.X+b.W/2+30, b.Y+b.H/2)
	if e.canvas.Viewport() != before {
		t.Fatal("Space in a field grabbed the canvas")
	}
}

func TestPreviewIsFlatAndGivesTheCanvasBack(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	place := flow.Viewport{X: 50, Y: 70, Zoom: 1.5}
	e.canvas.SetViewport(place)
	e.pressButton("editor:preview")
	e.Tick()
	if !e.Preview || e.zoom > 1 {
		t.Fatalf("preview %v at %v", e.Preview, e.zoom)
	}
	before := e.canvas.Viewport()
	b, _ := e.UI.Bounds(canvasScroll)
	e.UI.PointerDown(b.X+b.W-10, b.Y+b.H-10)
	e.UI.PointerMove(b.X+b.W-60, b.Y+b.H-10)
	e.UI.PointerUp(b.X+b.W-60, b.Y+b.H-10)
	if e.canvas.Viewport() != before {
		t.Fatal("Preview panned")
	}
	e.pressButton("editor:preview")
	e.Tick()
	if e.canvas.Viewport() != place {
		t.Fatalf("back at %+v", e.canvas.Viewport())
	}
}

func TestTheShortcutsReadAsKeys(t *testing.T) {
	for _, command := range []AppCommand{{Key: fluidui.KeyEqual}, {Key: fluidui.KeyMinus}} {
		if text := command.shortcutText(); strings.Contains(text, "EQUAL") || strings.Contains(text, "MINUS") {
			t.Fatalf("shortcut %q", text)
		}
	}
}

// A control dropped past the end of a scrolling page has no place until it is laid out.
func TestWhatIsAddedIsBroughtIntoViewOnceLaidOut(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	root := e.Document.CurrentWindow().Root
	var id string
	for range 12 {
		added, err := e.Document.Add(root.ID, -1, "button")
		if err != nil {
			t.Fatal(err)
		}
		id = added
	}
	e.selectNode(id)
	e.refresh()
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	hit, ok := e.UI.Bounds("design-hit:" + id)
	if !ok || hit.H < 10 {
		t.Fatalf("the new control is out of view: %+v", hit)
	}
}

func TestAnEditLeavesAFittedCanvasZoomAlone(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1440, H: 900})
	// Somewhere a fit would not put it, still counted as fitted: only a refit moves it.
	held := flow.Viewport{X: 7, Y: 9, Zoom: .37}
	e.canvas.SetViewport(held)
	e.canvasFitted = true
	if _, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, "button"); err != nil {
		t.Fatal(err)
	}
	e.sceneDirty = true
	e.Tick()
	e.Tick()
	if got := e.canvas.Viewport(); got.Zoom != held.Zoom {
		t.Fatalf("an edit refitted the canvas to %+v from %+v", got, held)
	}
	layoutEditor(t, e, fluidui.Rect{W: 1100, H: 700})
	if e.canvas.Viewport() == held {
		t.Fatal("a resized window no longer refits a fitted canvas")
	}
}
