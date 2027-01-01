package constructor

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func handleCentre(t *testing.T, e *Editor, name string) (float64, float64) {
	t.Helper()
	e.Tick()
	b, ok := e.UI.Bounds("design-resize:" + name)
	if !ok {
		t.Fatalf("no %s handle", name)
	}
	return b.X + b.W/2, b.Y + b.H/2
}

func dragHandle(t *testing.T, e *Editor, name string, dx, dy float64) {
	t.Helper()
	x, y := handleCentre(t, e, name)
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+dx/2, y+dy/2)
	e.Tick()
	e.UI.PointerMove(x+dx, y+dy)
	e.Tick()
	e.UI.PointerUp(x+dx, y+dy)
	e.Tick()
	e.Tick()
}

func TestAResizeIsOneEditOfTheInspectorsProperties(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	before := len(e.Document.undo)
	start, _, ok := e.laidOut("heading")
	if !ok {
		t.Fatal("no heading")
	}
	dragHandle(t, e, "e", 40, 0)
	if len(e.Document.undo) != before+1 {
		t.Fatalf("%d edits", len(e.Document.undo)-before)
	}
	node := e.Document.Node("heading")
	if got := node.Style["width"]; !strings.HasSuffix(got, "px") {
		t.Fatalf("width %q", got)
	}
	if _, present := node.Style["height"]; present {
		t.Fatal("a sideways drag wrote the height")
	}
	if width, _, _ := e.laidOut("heading"); width <= start {
		t.Fatalf("still %v from %v", width, start)
	}
	if !e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	if _, present := e.Document.Node("heading").Style["width"]; present {
		t.Fatal("undo left the width")
	}
}

// A release can land further on than the last move the window saw.
func TestTheReleaseIsWhereTheDragEnds(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	start, _, ok := e.laidOut("heading")
	if !ok {
		t.Fatal("no heading")
	}
	x, y := handleCentre(t, e, "e")
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x-5, y)
	e.Tick()
	e.UI.PointerUp(x-60, y)
	e.Tick()
	e.Tick()
	if width, _, _ := e.laidOut("heading"); math.Abs(width-(start-60)) > 1 {
		t.Fatalf("width %v, from %v", width, start)
	}
}

func TestACornerWritesBothSizes(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	dragHandle(t, e, "se", 30, 20)
	node := e.Document.Node("heading")
	if node.Style["width"] == "" || node.Style["height"] == "" {
		t.Fatalf("style %v", node.Style)
	}
}

func TestAPressThatDoesNotMoveIsNoEdit(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	before := len(e.Document.undo)
	x, y := handleCentre(t, e, "e")
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
	if len(e.Document.undo) != before {
		t.Fatal("a click made an edit")
	}
}

func TestEscapeDropsAResize(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	before := len(e.Document.undo)
	x, y := handleCentre(t, e, "e")
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+50, y)
	e.Tick()
	if !e.resizing() {
		t.Fatal("no drag")
	}
	if tag, _ := e.UI.Lookup(resizeSizeTag); tag.Hidden {
		t.Fatal("the size is not shown while dragging")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyEscape, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	e.UI.PointerUp(x+50, y)
	e.Tick()
	if len(e.Document.undo) != before || e.Document.Node("heading").Style["width"] != "" {
		t.Fatal("Escape kept the resize")
	}
}

// Where the layout decides, the value is still written, and the status says what stuck.
func TestALayoutThatKeepsItsOwnSizeIsSaidPlainly(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	if err := e.Document.Update("heading", "limit", func(n *viewdoc.Node) {
		if n.Style == nil {
			n.Style = map[string]string{}
		}
		n.Style["max-width"] = "120px"
	}); err != nil {
		t.Fatal(err)
	}
	e.sceneDirty = true
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	x, y := handleCentre(t, e, "e")
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+200, y)
	e.Tick()
	e.Tick()
	if text := e.resizeText(); !strings.Contains(text, "set by the layout") {
		t.Fatalf("while dragging: %q", text)
	}
	e.UI.PointerUp(x+200, y)
	e.Tick()
	e.Tick()
	if e.Document.Node("heading").Style["width"] == "" {
		t.Fatal("the size was not written")
	}
	if !strings.Contains(e.Status, "the layout around it gives 120") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestAZoomedCanvasResizesInTheDesignsPixels(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	e.canvas.SetViewport(flow.Viewport{X: 40, Y: 60, Zoom: 2})
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	width, _, _ := e.laidOut("heading")
	dragHandle(t, e, "w", -40, 0)
	want := viewdocPixels(width + 20)
	if got := e.Document.Node("heading").Style["width"]; got != want {
		t.Fatalf("width %q, want %q", got, want)
	}
}

func viewdocPixels(v float64) string {
	node := &viewdoc.Node{}
	writeSize(node, styleField("width"), true, float64(int(v+.5)))
	return node.Style["width"]
}

func TestHandlesBelongToOneUnlockedComponent(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	if e.resizable() != "heading" {
		t.Fatalf("resizable %q", e.resizable())
	}
	e.Preview = true
	if e.resizable() != "" {
		t.Fatal("handles in Preview")
	}
	e.Preview = false
	e.selectNode("heading")
	e.stage = stageCode
	if e.resizable() != "" {
		t.Fatal("handles outside Design")
	}
	e.stage = stageDesign
	if err := e.Document.Update("heading", "lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	if e.resizable() != "" {
		t.Fatal("handles on a locked component")
	}
}

// A component with a size property of its own has that written, as the Inspector does.
func TestASizeOfItsOwnGoesToItsProperty(t *testing.T) {
	node := &viewdoc.Node{Type: "carousel"}
	spec, style := (&Editor{}).sizeProperty(node, "height")
	if style {
		t.Fatal("the carousel's height went to its style")
	}
	writeSize(node, spec, style, 300)
	if node.Props["height"] != "300px" {
		t.Fatalf("props %v", node.Props)
	}
}

func TestStyleSizeWithNoPropertyOfItsOwn(t *testing.T) {
	spec, style := (&Editor{}).sizeProperty(&viewdoc.Node{Type: "no-such-type"}, "width")
	if !style || spec.Key != "width" {
		t.Fatalf("%+v %v", spec, style)
	}
}

func pageEditor(t *testing.T) (*Editor, string) {
	t.Helper()
	e := editorFixture(t)
	root := e.Document.CurrentWindow().Root.ID
	e.selectNode(root)
	e.Tick()
	if e.resizable() != root {
		t.Fatalf("resizable %q", e.resizable())
	}
	return e, root
}

// The page has handles, and they move what the Inspector's window size edits.
func TestResizingThePageResizesItsWindow(t *testing.T) {
	e, _ := pageEditor(t)
	window := e.Document.CurrentWindow()
	width, height := window.Width, window.Height
	before := len(e.Document.undo)
	dragHandle(t, e, "se", -40, -30)
	window = e.Document.CurrentWindow()
	if window.Width != width-40 || window.Height != height-30 {
		t.Fatalf("window %dx%d from %dx%d", window.Width, window.Height, width, height)
	}
	if len(e.Document.undo) != before+1 {
		t.Fatalf("%d edits", len(e.Document.undo)-before)
	}
	if e.Document.CurrentWindow().Root.Style["width"] != "" {
		t.Fatal("the page's own style was written")
	}
	if !e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	if window = e.Document.CurrentWindow(); window.Width != width || window.Height != height {
		t.Fatalf("undo left %dx%d", window.Width, window.Height)
	}
}

func TestTheWindowLabelFollowsThePage(t *testing.T) {
	e, _ := pageEditor(t)
	window := e.Document.CurrentWindow()
	x, y := handleCentre(t, e, "e")
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x-50, y)
	e.Tick()
	if got, _ := e.windowShown(); got != window.Width-50 {
		t.Fatalf("label says %d", got)
	}
	if tag, _ := e.UI.Lookup(resizeSizeTag); tag.Hidden {
		t.Fatal("no size tag")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyEscape, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	e.UI.PointerUp(x-50, y)
	e.Tick()
	if got, _ := e.windowShown(); got != window.Width {
		t.Fatalf("Escape left %d", got)
	}
	if e.Document.Dirty() {
		t.Fatal("Escape left an edit")
	}
}

func TestAWindowStopsAtItsMinimumAndTheMost(t *testing.T) {
	e, _ := pageEditor(t)
	window := e.Document.CurrentWindow()
	if window.Extra == nil {
		window.Extra = map[string]json.RawMessage{}
	}
	window.Extra["minWidth"] = json.RawMessage("500")
	dragHandle(t, e, "e", -400, 0)
	if got := e.Document.CurrentWindow().Width; got != 500 {
		t.Fatalf("width %d", got)
	}
	drag := &resizeDrag{x: 1, width: 16000, leastW: 8, mostW: maxEditorWindowDimension}
	e.followResize(drag, fluidui.PointerEvent{X: 9000})
	if drag.askedW != maxEditorWindowDimension {
		t.Fatalf("past the most: %v", drag.askedW)
	}
}

func TestALockedPageHasNoHandles(t *testing.T) {
	e, root := pageEditor(t)
	if err := e.Document.Update(root, "lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	if e.resizable() != "" {
		t.Fatal("handles on a locked page")
	}
}

func TestAWindowIsPulledByItsFrameWhateverIsSelected(t *testing.T) {
	e, page := pageEditor(t)
	e.chooseFrame(func(c *frameChoice) { c.Platform = string(fluidui.FrameMacOS) })
	e.Tick()
	e.selectNode("heading")
	e.Tick()
	body, _ := e.UI.Bounds(viewdoc.WidgetID(page))
	top, ok := e.UI.Bounds(windowEdgeID("n"))
	if !ok || top.Y+top.H/2 >= body.Y-1 {
		t.Fatalf("the top edge is at %v and the page starts at %v", top, body.Y)
	}
	start := e.Document.CurrentWindow().Width
	right, _ := e.UI.Bounds(windowEdgeID("e"))
	x, y := right.X+windowEdgeOut, right.Y+right.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+30, y)
	e.Tick()
	e.UI.PointerUp(x+30, y)
	e.Tick()
	if got := e.Document.CurrentWindow().Width; got <= start {
		t.Fatalf("the window is %d wide from %d", got, start)
	}
	if e.Document.Selected != "heading" {
		t.Fatalf("the selection went to %q", e.Document.Selected)
	}
}

func TestASelectionGoesUnderThePanelsRatherThanStoppingAtThem(t *testing.T) {
	e, page := pageEditor(t)
	e.canvas.SetViewport(flow.Viewport{X: 40, Y: 60, Zoom: 4})
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	shows := e.canvasShows()
	box := e.selectionBox(page)
	if box.X+box.W <= shows.X+shows.W {
		t.Fatalf("the window %+v fits in %+v, which tests nothing", box, shows)
	}
	right, ok := e.UI.Lookup("design-resize:e")
	if !ok || !right.Hidden {
		t.Fatalf("a handle under the Inspector can be taken hold of: %+v", right)
	}
	if edge, _ := e.UI.Lookup(windowEdgeID("e")); !edge.Hidden {
		t.Fatalf("the window's edge under the Inspector answers: %+v", edge.Bounds)
	}
	if left, _ := e.UI.Lookup(windowEdgeID("w")); left.Hidden {
		t.Fatal("the edge in view cannot be taken hold of")
	}
}
