package constructor

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	resizeSizeTag   = "design-resize:size"
	resizeMark      = 8.
	resizeReach     = 14.
	windowEdgeOut   = 7. // how far past a window's edge it can be taken hold of
	windowEdgeIn    = 3. // and how far in, which keeps clear of what is in the window
	resizeTagHeight = 22.
	smallestResize  = 8.
	layoutSlack     = 1.5 // a laid-out size this near what was asked is what was asked
)

// resizeHandles are the eight places a selected component can be pulled from. x and y
// say which way each one grows it.
var resizeHandles = []struct {
	name   string
	x, y   float64
	cursor fluidui.Cursor
}{
	{"nw", -1, -1, fluidui.CursorNWSEResize}, {"n", 0, -1, fluidui.CursorNSResize}, {"ne", 1, -1, fluidui.CursorNESWResize}, {"e", 1, 0, fluidui.CursorEWResize},
	{"se", 1, 1, fluidui.CursorNWSEResize}, {"s", 0, 1, fluidui.CursorNSResize}, {"sw", -1, 1, fluidui.CursorNESWResize}, {"w", -1, 0, fluidui.CursorEWResize},
}

// resizeDrag is a resize under way. Nothing reaches the document until it ends, so that
// a drag is one edit; the canvas widget alone follows the pointer.
type resizeDrag struct {
	id             string
	x, y           float64 // which way the handle grows it
	fromX, fromY   float64
	width, height  float64 // where it started, in the design's own pixels
	askedW, askedH float64
	moved          bool // a press with no movement is no edit, at any zoom
	leastW, leastH float64
	mostW, mostH   float64
}

// windowLeast is the smallest a window may be dragged to: what the view asks for in
// minWidth and minHeight, and otherwise as small as any other component.
func windowLeast(window *viewdoc.Window) (width, height float64) {
	limit := func(key string) float64 {
		var value float64
		if raw, ok := window.Extra[key]; ok && json.Unmarshal(raw, &value) == nil {
			return max(smallestResize, value)
		}
		return smallestResize
	}
	return limit("minWidth"), limit("minHeight")
}

func (e *Editor) resizing() bool { return e.resize != nil }

// windowShown is the window's size as it stands, a drag of the page included.
func (e *Editor) windowShown() (width, height int) {
	window := e.Document.CurrentWindow()
	width, height = window.Width, window.Height
	if drag := e.resize; drag != nil && e.Document.Parent(drag.id) == nil {
		if drag.x != 0 {
			width = int(drag.askedW)
		}
		if drag.y != 0 {
			height = int(drag.askedH)
		}
	}
	return width, height
}

// resizable is the node the handles belong to: one selected, unlocked component. For
// the page that means its window: see finishResize.
func (e *Editor) resizable() string {
	id := e.Document.Selected
	if e.Preview || !e.onCanvas() || e.start != nil || e.inline != nil || len(e.Document.SelectedIDs()) != 1 {
		return ""
	}
	if e.Document.Node(id) == nil || e.Document.IsLocked(id) {
		return ""
	}
	if _, device := e.frameDevice(); device && e.Document.Parent(id) == nil {
		return "" // the page is the device's size here, and the design keeps its own
	}
	if _, ok := e.UI.Bounds(viewdoc.WidgetID(id)); !ok {
		return ""
	}
	return id
}

// windowResizable is the page, when its window's edges can be pulled. A window answers at
// its edges as a real one does, whatever is selected in it.
func (e *Editor) windowResizable() string {
	if e.Preview || !e.onCanvas() || e.start != nil || e.inline != nil {
		return ""
	}
	id := e.Document.CurrentWindow().Root.ID
	if _, device := e.frameDevice(); device || e.Document.IsLocked(id) {
		return ""
	}
	if _, ok := e.UI.Bounds(viewdoc.WidgetID(id)); !ok {
		return ""
	}
	return id
}

// canvasShows is the part of the window the canvas is seen in. What is outside it has gone
// under the panels around it, and comes back as it is moved.
func (e *Editor) canvasShows() fluidui.Rect {
	viewport, visible := e.UI.Bounds("editor:canvas-scroll")
	host, hosted := e.UI.Bounds(e.Workspace.ContentID("canvas"))
	if !visible || !hosted {
		return fluidui.Rect{}
	}
	return intersection(viewport, host)
}

// windowBox is the window on screen, with its title bar.
func (e *Editor) windowBox(id string) fluidui.Rect {
	page, found := e.UI.Bounds(viewdoc.WidgetID(id))
	if !found {
		return fluidui.Rect{}
	}
	return e.canvasFrame().Around(page, e.canvas.Viewport().Zoom)
}

// selectionBox is what a selected component's outline and handles go around, all of it,
// whether or not it can be seen.
func (e *Editor) selectionBox(id string) fluidui.Rect {
	if id == e.Document.CurrentWindow().Root.ID {
		return e.windowBox(id)
	}
	bounds, found := e.UI.Bounds(viewdoc.WidgetID(id))
	if !found {
		return fluidui.Rect{}
	}
	return e.clippedBounds(id, bounds)
}

func windowEdgeID(name string) string { return "design-window:" + name }

// placeWindowEdge is where a window can be taken hold of: its corners, and between them a
// strip along each edge.
func placeWindowEdge(box fluidui.Rect, x, y float64) fluidui.Rect {
	if x != 0 && y != 0 {
		cx, cy := box.X+box.W*(x+1)/2, box.Y+box.H*(y+1)/2
		return fluidui.Rect{X: cx - resizeReach/2, Y: cy - resizeReach/2, W: resizeReach, H: resizeReach}
	}
	across := windowEdgeOut + windowEdgeIn
	if x != 0 {
		left := box.X - windowEdgeOut
		if x > 0 {
			left = box.X + box.W - windowEdgeIn
		}
		return fluidui.Rect{X: left, Y: box.Y + resizeReach/2, W: across, H: max(0, box.H-resizeReach)}
	}
	top := box.Y - windowEdgeOut
	if y > 0 {
		top = box.Y + box.H - windowEdgeIn
	}
	return fluidui.Rect{X: box.X + resizeReach/2, Y: top, W: max(0, box.W-resizeReach), H: across}
}

func (e *Editor) resizeHits() []*fluidui.Widget {
	hits := make([]*fluidui.Widget, 0, 2*len(resizeHandles)+1)
	// Under the handles, so that a selected component at the window's edge keeps its own.
	for _, handle := range resizeHandles {
		cursor := handle.cursor
		x, y := handle.x, handle.y
		id := windowEdgeID(handle.name)
		hits = append(hits, &fluidui.Widget{ID: id, Parent: canvasMarks, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute}, Kind: fluidui.CustomKind, CursorOverride: &cursor, Paint: func(*fluidui.Renderer, fluidui.Rect) {},
			OnPointer: func(ev fluidui.PointerEvent) bool { return e.resizePointer(id, ev, x, y) }})
	}
	for _, handle := range resizeHandles {
		cursor := handle.cursor
		x, y := handle.x, handle.y
		// Where the selection is in the frame being drawn, which a scroll in the design may
		// have moved since the marks were last put down.
		hits = append(hits, &fluidui.Widget{ID: "design-resize:" + handle.name, Parent: canvasMarks, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute}, Kind: fluidui.CustomKind, Tooltip: "Drag to resize", CursorOverride: &cursor,
			PresentationBounds: func() fluidui.Rect { return e.handleNow(x, y) },
			Paint:              e.paintResizeHandle, OnPointer: func(ev fluidui.PointerEvent) bool { return e.resizePointer("design-resize:"+handle.name, ev, x, y) }})
	}
	return append(hits, &fluidui.Widget{ID: resizeSizeTag, Parent: canvasMarks, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute}, Kind: fluidui.CustomKind, Hidden: true, Paint: e.paintResizeSize})
}

// syncResizeHits puts the handles on the edges of the selection, which is where the
// outline of the component is drawn. A window's are on the outside of its frame.
func (e *Editor) syncResizeHits() {
	root := e.windowResizable()
	window := fluidui.Rect{}
	if root != "" {
		window = e.windowBox(root)
	}
	id := e.resizable()
	box := fluidui.Rect{}
	if id != "" {
		box = e.selectionBox(id)
	}
	shows := e.canvasShows()
	// What is under a panel cannot be taken hold of, but a drag keeps what it took hold of.
	beyond := func(b fluidui.Rect) bool {
		seen := intersection(b, shows)
		return !e.resizing() && (seen.W <= 0 || seen.H <= 0)
	}
	for _, handle := range resizeHandles {
		w, ok := e.UI.Lookup(windowEdgeID(handle.name))
		if !ok {
			return
		}
		b := placeWindowEdge(window, handle.x, handle.y)
		w.Hidden = window.W <= 0 || window.H <= 0 || beyond(b)
		if !e.resizing() {
			b = intersection(b, shows)
		}
		placeMark(w, b)
	}
	for _, handle := range resizeHandles {
		w, ok := e.UI.Lookup("design-resize:" + handle.name)
		if !ok {
			return
		}
		b := handleBox(box, handle.x, handle.y)
		w.Hidden = box.W <= 0 || box.H <= 0 || beyond(b)
		placeMark(w, b)
	}
	tag, ok := e.UI.Lookup(resizeSizeTag)
	if !ok {
		return
	}
	if e.resizing() && e.resize.id == root {
		box = window
	}
	tag.Hidden = !e.resizing() || box.W <= 0
	if !tag.Hidden {
		width := 12 + 6.8*float64(len([]rune(e.resizeText())))
		y := box.Y + box.H + 10
		if view, ok := e.UI.Bounds(canvasScroll); ok {
			y = min(y, view.Y+view.H-resizeTagHeight-6)
		}
		// What the box says is wanted in view, wherever the box has gone.
		x := max(shows.X+6, min(box.X+(box.W-width)/2, shows.X+shows.W-width-6))
		placeMark(tag, fluidui.Rect{X: x, Y: y, W: width, H: resizeTagHeight})
	}
}

// handleBox is where the handle that grows a box x and y way is taken hold of.
func handleBox(box fluidui.Rect, x, y float64) fluidui.Rect {
	cx, cy := box.X+box.W*(x+1)/2, box.Y+box.H*(y+1)/2
	return fluidui.Rect{X: cx - resizeReach/2, Y: cy - resizeReach/2, W: resizeReach, H: resizeReach}
}

// handleNow is that handle on the selection as it is now.
func (e *Editor) handleNow(x, y float64) fluidui.Rect {
	id := e.resizable()
	if id == "" {
		return fluidui.Rect{}
	}
	return handleBox(e.selectionBox(id), x, y)
}

func (e *Editor) paintResizeHandle(r *fluidui.Renderer, b fluidui.Rect) {
	mark := fluidui.Rect{X: b.X + (b.W-resizeMark)/2, Y: b.Y + (b.H-resizeMark)/2, W: resizeMark, H: resizeMark}
	r.Clip(e.canvasShows(), 0, func() {
		r.Fill(mark, 2, color.NRGBA{255, 255, 255, 255})
		r.Border(mark, 2, 1.5, editorAccent())
	})
}

// laidOut is the size the canvas gives the component now, in the design's own pixels.
func (e *Editor) laidOut(id string) (width, height float64, ok bool) {
	b, ok := e.UI.Bounds(viewdoc.WidgetID(id))
	if !ok {
		return 0, 0, false
	}
	return b.W / e.zoom, b.H / e.zoom, true
}

// resizeText says the size, and when the layout has not given what the drag asks, whose
// decision that was.
func (e *Editor) resizeText() string {
	drag := e.resize
	width, height, ok := e.laidOut(drag.id)
	if !ok {
		return ""
	}
	text := fmt.Sprintf("%.0f × %.0f", width, height)
	if drag.x != 0 && math.Abs(width-drag.askedW) > layoutSlack || drag.y != 0 && math.Abs(height-drag.askedH) > layoutSlack {
		text += "  ·  set by the layout"
	}
	return text
}

func (e *Editor) paintResizeSize(r *fluidui.Renderer, b fluidui.Rect) {
	if !e.resizing() {
		return
	}
	r.Fill(b, 4, editorAccent())
	r.Text(fluidui.Rect{X: b.X + 6, Y: b.Y + 3, W: b.W - 8, H: b.H - 6}, e.resizeText(), 11, 600, color.NRGBA{255, 255, 255, 255}, false)
}

func (e *Editor) resizePointer(hit string, ev fluidui.PointerEvent, x, y float64) bool {
	// An event's position is from the widget's corner, and a handle moves with the drag.
	if w, ok := e.UI.Lookup(hit); ok {
		ev.X, ev.Y = ev.X+w.Bounds.X, ev.Y+w.Bounds.Y
	}
	switch ev.Phase {
	case fluidui.PointerPress:
		id := e.resizable()
		if strings.HasPrefix(hit, "design-window:") {
			id = e.windowResizable()
		}
		width, height, ok := e.laidOut(id)
		if id == "" || !ok {
			return false
		}
		e.resize = &resizeDrag{id: id, x: x, y: y, fromX: ev.X, fromY: ev.Y, width: width, height: height, askedW: width, askedH: height,
			leastW: smallestResize, leastH: smallestResize, mostW: maxEditorWindowDimension, mostH: maxEditorWindowDimension}
		if e.Document.Parent(id) == nil {
			e.resize.leastW, e.resize.leastH = windowLeast(e.Document.CurrentWindow())
			e.canvasFitted = false // the page stays where it is, under the pointer
		}
	case fluidui.PointerMove:
		if drag := e.resize; drag != nil {
			e.followResize(drag, ev)
			e.previewResize(drag)
		}
	case fluidui.PointerRelease:
		// The pointer can be let go further on than it was last seen moving.
		if drag := e.resize; drag != nil {
			e.followResize(drag, ev)
		}
		e.finishResize()
	case fluidui.PointerCancel:
		e.cancelResize()
	}
	return true
}

// followResize works out the size the pointer now asks for.
func (e *Editor) followResize(drag *resizeDrag, ev fluidui.PointerEvent) {
	drag.moved = drag.moved || ev.X != drag.fromX || ev.Y != drag.fromY
	if drag.x != 0 {
		drag.askedW = math.Round(min(drag.mostW, max(drag.leastW, drag.width+drag.x*(ev.X-drag.fromX)/e.zoom)))
	}
	if drag.y != 0 {
		drag.askedH = math.Round(min(drag.mostH, max(drag.leastH, drag.height+drag.y*(ev.Y-drag.fromY)/e.zoom)))
	}
}

// previewResize moves the canvas alone, which is rebuilt from the document as the drag
// ends either way.
func (e *Editor) previewResize(drag *resizeDrag) {
	w, ok := e.UI.Lookup(viewdoc.WidgetID(drag.id))
	if !ok {
		return
	}
	if drag.x != 0 {
		w.Bounds.W = drag.askedW
	}
	if drag.y != 0 {
		w.Bounds.H = drag.askedH
	}
	if w.Flex != nil {
		if drag.x != 0 {
			w.Flex.Width = fluidui.Px(drag.askedW)
		}
		if drag.y != 0 {
			w.Flex.Height = fluidui.Px(drag.askedH)
		}
	}
	e.geometryDirty = true
}

// sizeProperty is what the Inspector edits for a size: a component's own property where
// it has one, and otherwise its style.
func (e *Editor) sizeProperty(n *viewdoc.Node, key string) (viewdoc.PropertySpec, bool) {
	for _, spec := range e.offeredProps(n.Type) {
		if spec.Key == key && (spec.Type == "number" || spec.Type == "css") {
			return spec, false
		}
	}
	return styleField(key), true
}

func writeSize(n *viewdoc.Node, spec viewdoc.PropertySpec, style bool, size float64) {
	if spec.Min != nil {
		size = max(size, *spec.Min)
	}
	if spec.Max != nil {
		size = min(size, *spec.Max)
	}
	if style {
		if n.Style == nil {
			n.Style = map[string]string{}
		}
		n.Style[spec.Key] = fmt.Sprintf("%gpx", size)
		return
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	if spec.Type == "number" {
		n.Props[spec.Key] = size
	} else {
		n.Props[spec.Key] = fmt.Sprintf("%gpx", size)
	}
}

// finishResize makes the drag one edit. A press that moved nothing is no edit.
func (e *Editor) finishResize() {
	drag := e.resize
	e.resize = nil
	if drag == nil {
		return
	}
	changedX := drag.moved && drag.x != 0 && drag.askedW != drag.width
	changedY := drag.moved && drag.y != 0 && drag.askedH != drag.height
	node := e.Document.Node(drag.id)
	if node == nil || !changedX && !changedY {
		e.sceneDirty = true
		return
	}
	if e.Document.Parent(drag.id) == nil {
		// The page is as big as its window, so that is what changes.
		window := e.Document.CurrentWindow()
		width, height := window.Width, window.Height
		if changedX {
			width = int(drag.askedW)
		}
		if changedY {
			height = int(drag.askedH)
		}
		e.report(e.Document.SetWindowSize(window.ID, "Resize window", width, height))
		e.inspectorDirty, e.sceneDirty = true, true
		return
	}
	width, widthStyle := e.sizeProperty(node, "width")
	height, heightStyle := e.sizeProperty(node, "height")
	err := e.Document.Update(drag.id, "Resize "+node.Name, func(n *viewdoc.Node) {
		if changedX {
			writeSize(n, width, widthStyle, drag.askedW)
		}
		if changedY {
			writeSize(n, height, heightStyle, drag.askedH)
		}
	})
	e.report(err)
	if err == nil {
		e.inspectorDirty = true
		e.resized = &resizeDrag{id: drag.id, x: drag.x, y: drag.y, askedW: drag.askedW, askedH: drag.askedH}
	}
	e.sceneDirty = true
}

// cancelResize drops the drag: the document never changed, so rebuilding the canvas is
// all there is to undo.
func (e *Editor) cancelResize() {
	if e.resize != nil {
		e.resize = nil
		e.sceneDirty = true
	}
}

// noteResizeResult says when the layout kept a size other than the one dragged to, so
// that a size that seems not to have taken is not a mystery. The value is still written,
// and applies as soon as the layout lets it.
func (e *Editor) noteResizeResult() {
	done := e.resized
	if done == nil {
		return
	}
	e.resized = nil
	width, height, ok := e.laidOut(done.id)
	if !ok {
		return
	}
	if done.x != 0 && math.Abs(width-done.askedW) > layoutSlack {
		e.Status = fmt.Sprintf("Width set to %.0f, but the layout around it gives %.0f", done.askedW, width)
	} else if done.y != 0 && math.Abs(height-done.askedH) > layoutSlack {
		e.Status = fmt.Sprintf("Height set to %.0f, but the layout around it gives %.0f", done.askedH, height)
	}
}
