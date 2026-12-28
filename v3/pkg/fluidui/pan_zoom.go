package fluidui

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

// PanZoomOptions configures a PanZoom. A zero Viewport starts at zoom 1.
type PanZoomOptions struct {
	ID, Parent       string
	Bounds           Rect
	Viewport         flow.Viewport
	MinZoom, MaxZoom float64 // Default to the flow canvas's.
	Background       FlowBackground
	BackgroundGap    float64
	// Paint draws over the background and under the content, in the canvas's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}

// PanZoom is an unbounded canvas for ordinary widgets, moved and scaled by a
// flow.Viewport. It is what Flow is to its nodes, for content that is a widget tree: a
// mouse wheel or a pinch zooms about the pointer, two fingers on a trackpad and dragging
// empty space pan, and the background follows. Flow and PanZoom share the viewport, what
// the wheel means, its curve and the background.
//
// Add the content as a child of Root and name it with SetContent. All methods belong on
// the UI goroutine.
type PanZoom struct {
	ui             *UI
	root, board    *Widget
	view           flow.Viewport
	minZoom        float64
	maxZoom        float64
	background     FlowBackground
	gap            float64
	contentID      string
	originX        float64
	originY        float64
	paint          func(*Renderer, Rect)
	onChange       func(flow.Viewport)
	gestures, grab bool
	panning        bool
	lastX, lastY   float64
}

func (ui *UI) AddPanZoom(options PanZoomOptions) (*PanZoom, error) {
	return addMounted[*PanZoom](ui, idNewPanZoom(options.ID, options))
}

func NewPanZoom(options PanZoomOptions) Element {
	return idNewPanZoom(placeholderID(), options)
}

// idNewPanZoom is NewPanZoom with the ID it is given.
func idNewPanZoom(id string, options PanZoomOptions) Element {
	if options.MinZoom == 0 {
		options.MinZoom = flowDefaultMinZoom
	}
	if options.MaxZoom == 0 {
		options.MaxZoom = flowDefaultMaxZoom
	}
	if options.Background == "" {
		options.Background = FlowBackgroundDots
	}
	if options.BackgroundGap == 0 {
		options.BackgroundGap = flowDefaultBackground
	}
	if !finite(options.MinZoom) || !finite(options.MaxZoom) || options.MinZoom <= 0 || options.MaxZoom < options.MinZoom {
		return failedElement(id, fmt.Errorf("pan and zoom limits must be finite and ordered"))
	}
	p := &PanZoom{ui: unmounted, minZoom: options.MinZoom, maxZoom: options.MaxZoom, background: options.Background, gap: options.BackgroundGap,
		paint: options.Paint, onChange: options.OnViewportChange, gestures: true}
	p.view = options.Viewport.Normalize(p.minZoom, p.maxZoom)
	board := idNewCustom(id+"::board", p.paintBoard)
	p.board = board.Widget
	root := idScrollArea(id, board)
	p.root = root.Widget
	p.root.Parent = options.Parent
	if options.Bounds != (Rect{}) {
		p.root.Bounds = options.Bounds
	}
	p.root.OnPointer = p.pointer
	p.setCursor(CursorGrab)
	p.root.component = &componentHooks{
		wheel: p.wheel, pointer: p.press, pinch: p.pinch, capturesWheel: func() bool { return p.gestures }, unscrolled: true, edgePan: p.edgePan,
		afterLayout: func(*UI, *Widget) { p.layout() },
	}
	return mounted(root, p, func(ui *UI) { p.ui = ui }, nil)
}

func (p *PanZoom) Root() *Widget { return p.root }

// Viewport is where the canvas is. A point on it maps to the widget's own coordinates
// with screen = point*Zoom + (X, Y).
func (p *PanZoom) Viewport() flow.Viewport { return p.view }

// SetViewport moves the canvas, within the zoom limits.
func (p *PanZoom) SetViewport(view flow.Viewport) {
	p.view = view.Normalize(p.minZoom, p.maxZoom)
	p.apply()
	if p.onChange != nil {
		p.onChange(p.view)
	}
}

// SetContent names the child that the viewport moves.
func (p *PanZoom) SetContent(id string) {
	p.contentID = id
	p.apply()
}

// ContentTransform is the transform the viewport gives the content, for a tree being
// built that is not registered yet.
func (p *PanZoom) ContentTransform() *Transform {
	return &Transform{X: p.view.X - p.originX*p.view.Zoom, Y: p.view.Y - p.originY*p.view.Zoom, ScaleX: p.view.Zoom, ScaleY: p.view.Zoom}
}

// SetContentOrigin names the point of the content, in its own pixels, that sits at the
// canvas's 0,0, for content with something around what the viewport is about.
func (p *PanZoom) SetContentOrigin(x, y float64) {
	p.originX, p.originY = x, y
	p.apply()
}

// SetGestures turns the wheel and dragging on or off. With them off the content has its
// own wheel, and the canvas stays where it is. It ends a pinch under way if set off.
func (p *PanZoom) SetGestures(on bool) {
	p.gestures = on
	if !on && p.ui != nil && p.ui.pinched == p.root {
		p.ui.pinched = nil
	}
}

// SetGrab makes a press anywhere on the canvas pan, over its content too: the usual
// meaning of holding Space. It ends a drag under way if set off.
func (p *PanZoom) SetGrab(on bool) {
	p.grab = on
	if !on {
		p.endPan()
	}
}

// SetBackground changes the pattern. FlowBackgroundNone leaves the canvas plain.
func (p *PanZoom) SetBackground(background FlowBackground) { p.background = background }

// ZoomAt zooms keeping the point at x, y in the widget's own coordinates where it is.
func (p *PanZoom) ZoomAt(x, y, zoom float64) { p.SetViewport(p.view.ZoomAt(x, y, zoom)) }

// ZoomBy zooms about the middle of the canvas.
func (p *PanZoom) ZoomBy(factor float64) {
	p.ZoomAt(p.root.Bounds.W/2, p.root.Bounds.H/2, clamp(p.view.Zoom*factor, p.minZoom, p.maxZoom))
}

// Fit centres a rectangle of the canvas, at no more than maxZoom. padding is the
// fraction of the canvas to leave clear on each side.
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64) {
	if maxZoom <= 0 || maxZoom > p.maxZoom {
		maxZoom = p.maxZoom
	}
	p.SetViewport(flow.GetViewportForBounds(bounds, p.root.Bounds.W, p.root.Bounds.H, p.minZoom, maxZoom, padding))
}

// apply puts the content where the viewport has it at once. A pan or a zoom is the
// hand moving the surface: eased under the theme's layout motion, the content would trail
// the gesture, and what is drawn over it at the viewport's zoom would be the wrong size
// until it caught up.
func (p *PanZoom) apply() {
	if w := p.ui.byID[p.contentID]; w != nil {
		w.Transform = p.ContentTransform()
		w.TransformTransition = &Transition{}
	}
}

func (p *PanZoom) layout() {
	size := Rect{W: p.root.Bounds.W, H: p.root.Bounds.H}
	p.board.Bounds = size
}

func (p *PanZoom) paintBoard(r *Renderer, b Rect) {
	if p.background != FlowBackgroundNone {
		paintCanvasBackground(r, b, p.view, p.background, p.gap)
	}
	if p.paint != nil {
		p.paint(r, b)
	}
}

func (p *PanZoom) setCursor(cursor Cursor) { p.root.CursorOverride = &cursor }

func (p *PanZoom) local(x, y float64) (float64, float64) {
	b := p.ui.worldBounds(p.root)
	x, y = p.ui.inputPoint(p.root, x, y)
	return x - b.X, y - b.Y
}

func (p *PanZoom) wheel(ui *UI, _ *Widget, x, y, dx, dy float64) bool {
	if !p.gestures || dx == 0 && dy == 0 {
		return false
	}
	if dy == 0 || ui.wheelPans() {
		p.view.X, p.view.Y = p.view.X-dx, p.view.Y-dy
		p.SetViewport(p.view)
		return true
	}
	lx, ly := p.local(x, y)
	if zoom := clamp(flow.WheelZoom(p.view.Zoom, dy), p.minZoom, p.maxZoom); zoom != p.view.Zoom {
		p.ZoomAt(lx, ly, zoom)
	}
	return true
}

// pinch zooms by a factor about a point, and moves that point with the fingers.
func (p *PanZoom) pinch(from, to flow.XYPosition, factor float64) {
	fromX, fromY := p.local(from.X, from.Y)
	toX, toY := p.local(to.X, to.Y)
	view := pinchedViewport(p.view, fromX, fromY, toX, toY, clamp(p.view.Zoom*factor, p.minZoom, p.maxZoom))
	if view.Normalize(p.minZoom, p.maxZoom) != p.view {
		p.SetViewport(view)
	}
}

// pinchedViewport is view at zoom, with what was at from now at to.
func pinchedViewport(view flow.Viewport, fromX, fromY, toX, toY, zoom float64) flow.Viewport {
	if zoom != view.Zoom { // else rounding could move it
		view = view.ZoomAt(fromX, fromY, zoom)
	}
	view.X += toX - fromX
	view.Y += toY - fromY
	return view
}

// Pinch is a trackpad's pinch at a point: factor is the size to multiply by. A host calls
// it for the gesture its platform reports. It goes to a PanZoom, Flow or Map under the
// point, and reports whether one took it.
func (ui *UI) Pinch(x, y, factor float64) bool {
	if !finite(x) || !finite(y) || !finite(factor) || factor <= 0 {
		return false
	}
	w := ui.pinchTarget(x, y)
	if w == nil {
		return false
	}
	ui.pinch(w, flow.XYPosition{X: x, Y: y}, flow.XYPosition{X: x, Y: y}, factor)
	return true
}

// pinchTarget is the widget at a point that a pinch zooms.
func (ui *UI) pinchTarget(x, y float64) *Widget {
	top := ui.hit(x, y)
	if w := ui.wheelSurface(top, x, y); w != nil && w.component.pinch != nil {
		return w
	}
	if top == nil {
		return nil
	}
	if (top.Kind == FlowKind || top.Kind == MapKind) && pinches(top) {
		return top
	}
	return nil
}

// pinches reports whether w zooms by a pinch as it is now.
func pinches(w *Widget) bool {
	if c := w.component; c != nil && c.pinch != nil {
		return c.capturesWheel != nil && c.capturesWheel()
	}
	switch w.Kind {
	case FlowKind:
		return w.Flow != nil && w.Flow.Interaction.ZoomOnScroll
	case MapKind:
		m := mapController(w)
		return m != nil && !m.closed && w.Map != nil && w.Map.Interaction.ZoomOnScroll
	}
	return false
}

// pinch zooms w by a factor about a point on the screen, and moves that point to another.
func (ui *UI) pinch(w *Widget, from, to flow.XYPosition, factor float64) {
	if w.component != nil && w.component.pinch != nil {
		w.component.pinch(from, to, factor)
		return
	}
	b := ui.worldBounds(w)
	fromX, fromY := ui.inputPoint(w, from.X, from.Y)
	toX, toY := ui.inputPoint(w, to.X, to.Y)
	fromX, fromY, toX, toY = fromX-b.X, fromY-b.Y, toX-b.X, toY-b.Y
	switch w.Kind {
	case FlowKind:
		w.Flow.owner.pinch(fromX, fromY, toX, toY, factor)
	case MapKind:
		mapController(w).pinch(geomap.Point{X: fromX, Y: fromY}, geomap.Point{X: toX, Y: toY}, factor)
	}
}

// press takes a grabbing press before anything over the surface can have it.
func (p *PanZoom) press(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	if phase != pointerDown || !p.grab || !p.gestures || !p.ui.containsPoint(p.root, x, y) || !p.ui.pointVisible(p.root, x, y) {
		return false
	}
	p.ui.captured = p.root.ID
	p.lastX, p.lastY = p.local(x, y)
	p.panning = true
	p.setCursor(CursorGrabbing)
	return true
}

// pointer pans for a press that reached the surface itself: its empty space.
func (p *PanZoom) pointer(event PointerEvent) bool {
	if !p.gestures {
		return false
	}
	switch event.Phase {
	case PointerPress:
		p.lastX, p.lastY = event.X, event.Y
		p.panning = true
		p.setCursor(CursorGrabbing)
	case PointerMove:
		if p.panning {
			p.view.X += event.X - p.lastX
			p.view.Y += event.Y - p.lastY
			p.lastX, p.lastY = event.X, event.Y
			p.SetViewport(p.view)
		}
	case PointerRelease, PointerCancel:
		p.endPan()
	}
	return true
}

// edgePan brings more of the surface into view under a drag held near its edge.
func (p *PanZoom) edgePan(dx, dy float64) bool {
	if !p.gestures || dx == 0 && dy == 0 {
		return false
	}
	p.view.X -= dx
	p.view.Y -= dy
	p.SetViewport(p.view)
	return true
}

func (p *PanZoom) endPan() {
	p.panning = false
	p.setCursor(CursorGrab)
}

// canvasDots is where the dots of a dotted background fall in a surface of bounds b, on
// whole pixels of a display of this scale, so that they stay sharp as it moves. The gap
// doubles and halves to keep the pattern even at any zoom. It stops at limit dots.
func canvasDots(b Rect, view flow.Viewport, gap, scale float64, limit int) []Rect {
	step := canvasStep(gap, view.Zoom)
	if step == 0 {
		return nil
	}
	startX, startY := canvasStart(view.X, step), canvasStart(view.Y, step)
	radius := clamp(1.1*view.Zoom, .7, 2.2)
	size := max(1, math.Round(2*radius*scale)) / scale
	dots := make([]Rect, 0, min(limit, 1024))
	for x := startX; x < b.W; x += step {
		for y := startY; y < b.H; y += step {
			if len(dots) == limit {
				return dots
			}
			dots = append(dots, Rect{
				X: math.Round((b.X+x-radius)*scale) / scale, Y: math.Round((b.Y+y-radius)*scale) / scale, W: size, H: size,
			})
		}
	}
	return dots
}

func canvasStep(gap, zoom float64) float64 {
	step := gap * zoom
	for step > 0 && step < 10 {
		step *= 2
	}
	for step > 96 {
		step /= 2
	}
	if step < 5 || !finite(step) {
		return 0
	}
	return step
}

func canvasStart(offset, step float64) float64 {
	start := math.Mod(offset, step)
	if start < 0 {
		start += step
	}
	return start
}

// paintCanvasBackground is the pattern behind a Flow and a PanZoom.
func paintCanvasBackground(r *Renderer, b Rect, view flow.Viewport, background FlowBackground, gap float64) {
	if background == FlowBackgroundLines {
		step := canvasStep(gap, view.Zoom)
		if step == 0 {
			return
		}
		ink := flowWithAlpha(r.Theme.Border, .5)
		count := 0
		for x := canvasStart(view.X, step); x < b.W && count < 800; x, count = x+step, count+1 {
			r.Fill(Rect{X: b.X + x, Y: b.Y, W: 1, H: b.H}, 0, ink)
		}
		for y := canvasStart(view.Y, step); y < b.H && count < 1600; y, count = y+step, count+1 {
			r.Fill(Rect{X: b.X, Y: b.Y + y, W: b.W, H: 1}, 0, ink)
		}
		return
	}
	ink := flowWithAlpha(r.Theme.Border, .72)
	for _, dot := range canvasDots(b, view, gap, max(1, r.Scale()), 8000) {
		r.Fill(dot, dot.W/2, ink)
	}
}
