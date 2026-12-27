package constructor

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	canvasLabelRoom  = 30.  // the design's pixels kept above the page for its label
	canvasLabelAbove = 24.  // how far above the page it is drawn
	canvasFitPadding = .05  // of the canvas, left clear on each side of a fitted page
	canvasRevealRoom = 24.  // kept around something brought into view
	zoomStep         = 1.25 // what Zoom In and Zoom Out move by
	zoomFitChoice    = "Fit"
)

var zoomChoices = []string{"25%", "50%", "75%", "100%", "150%", "200%"}

// mountCanvas makes the surface the design sits on: the toolkit's PanZoom, which it
// shares its viewport, wheel and dots with the flow canvas through.
func (e *Editor) mountCanvas(host string) error {
	canvas, err := e.UI.AddPanZoom(fluidui.PanZoomOptions{ID: canvasScroll, Parent: host, Bounds: fluidui.Rect{W: 4, H: 4}, Paint: e.paintBoard, OnViewportChange: e.canvasMoved})
	if err != nil {
		return err
	}
	root := canvas.Root()
	root.DropTypes, root.CanDrop = nodeDropTypes, e.canvasAccepts
	e.canvas, e.widgets[canvasScroll] = canvas, root
	firm(root)
	named(root, "Design canvas") // it takes focus for its keys, so a screen reader says what it is
	e.canvasFitted = true
	box := &fluidui.Widget{ID: canvasWindow, Parent: canvasScroll, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{}}
	if err := e.UI.Add(box); err != nil {
		return err
	}
	e.widgets[canvasWindow] = box
	canvas.SetContent(canvasWindow)
	return nil
}

// canvasMoved keeps everything laid over the canvas on what it belongs to.
func (e *Editor) canvasMoved(view flow.Viewport) {
	e.zoom = view.Zoom
	if !e.canvasFitting {
		e.canvasFitted = false
	}
	e.syncZoomChoice()
	if e.canvasRoot != "" {
		e.syncHits()
	}
}

// placeOnCanvas gives the frame's box its size and the page its place in it. The page
// stays where it would be with no frame, at the surface's 0,0, and the frame goes around it.
func (e *Editor) placeOnCanvas(page *fluidui.Widget) {
	width, height := e.canvasPage()
	outer := e.canvasFrame().Around(fluidui.Rect{W: float64(width), H: float64(height)}, 1)
	box := e.widgets[canvasWindow]
	box.Flex.Width, box.Flex.Height = fluidui.Px(outer.W), fluidui.Px(outer.H)
	e.canvas.SetContentOrigin(-outer.X, -outer.Y)
	page.Bounds.X, page.Bounds.Y = -outer.X, -outer.Y
	page.Flex.Position, page.Flex.Left, page.Flex.Top = fluidui.Absolute, fluidui.Px(-outer.X), fluidui.Px(-outer.Y)
}

// syncCanvasWindow gives what is in a desktop frame the window's corners. A page that runs
// past its window keeps what is below it on the canvas, where it can be reached, so it
// does without them.
func (e *Editor) syncCanvasWindow() {
	box := e.widgets[canvasWindow]
	if box == nil {
		return
	}
	_, height := e.canvasPage()
	outline := e.canvasFrame().Outline(e.zoom)
	box.ClipContent = outline.BorderWidth > 0 && e.canvasContentBottom() <= float64(height)+.5
	box.Surface = nil
	if box.ClipContent {
		box.Surface = &outline
	}
}

// paintBoard draws the frame around the page and labels it, just above it however far
// the canvas has moved. This is the surface's own paint, under the design, so the frame
// moves and scales with it and nothing in it can be hit.
func (e *Editor) paintBoard(r *fluidui.Renderer, b fluidui.Rect) {
	view := e.canvas.Viewport()
	width, height := e.canvasPage()
	page := fluidui.Rect{X: b.X + view.X, Y: b.Y + view.Y, W: float64(width) * view.Zoom, H: float64(height) * view.Zoom}
	frame := e.canvasFrame()
	r.WindowFrame(page, view.Zoom, frame)
	outer := frame.Around(page, view.Zoom)
	r.Text(fluidui.Rect{X: outer.X, Y: outer.Y - canvasLabelAbove, W: max(0, b.W), H: 20}, e.canvasLabel(), 11, 500, e.Theme.MutedForeground, false)
}

// fitCanvas shows the whole page, no bigger than it is, so that a design is never
// clipped however small the window.
func (e *Editor) fitCanvas() {
	root := e.canvas.Root()
	if root.Bounds.W <= 4 || root.Bounds.H <= 4 {
		e.canvasFitted = true // when it has a size
		return
	}
	width, shown := e.canvasPage()
	height := max(float64(shown), e.canvasContentBottom())
	frame := e.canvasFrame().Around(fluidui.Rect{W: float64(width), H: height}, 1)
	fit := e.wiringReach(flow.Rect{X: frame.X, Y: frame.Y, Width: frame.W, Height: frame.H})
	outer := fluidui.Rect{X: fit.X, Y: fit.Y, W: fit.Width, H: fit.Height}
	room := canvasLabelRoom
	if !e.Preview {
		// The frame's selectors keep a band at the top, and the label has to clear it.
		clear := frameMargin*2 + frameControlH - root.Bounds.H*canvasFitPadding
		zoom := min(1, root.Bounds.W*(1-2*canvasFitPadding)/outer.W, root.Bounds.H*(1-2*canvasFitPadding)/(outer.H+room))
		room += max(0, clear) / zoom
	}
	e.canvasFitting = true
	e.canvas.Fit(flow.Rect{X: outer.X, Y: outer.Y - room, Width: outer.W, Height: outer.H + room}, 1, canvasFitPadding)
	e.canvasFitting = false
	e.canvasFitted = true
}

// setCanvasZoom zooms about the middle of the canvas.
func (e *Editor) setCanvasZoom(zoom float64) {
	b := e.canvas.Root().Bounds
	e.canvas.ZoomAt(b.W/2, b.H/2, zoom)
}

// syncZoomChoice says the zoom in the navbar, however it got there.
func (e *Editor) syncZoomChoice() {
	w := e.widgets["editor:zoom"]
	if w == nil {
		return
	}
	w.Choice = fmt.Sprintf("%.0f%%", e.zoom*100)
	w.Options = zoomOptions(w.Choice)
}

// zoomOptions has the usual zooms, and the one the canvas is at if it is another.
func zoomOptions(current string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	if !slices.Contains(zoomChoices, current) {
		options = append(options, fluidui.SelectOption{Value: current, Label: current})
	}
	for _, choice := range zoomChoices {
		options = append(options, fluidui.SelectOption{Value: choice, Label: choice})
	}
	return append(options, fluidui.SelectOption{Value: zoomFitChoice, Label: "Fit to view"})
}

func (e *Editor) chooseZoom(choice string) {
	if choice == zoomFitChoice {
		e.fitCanvas()
		e.syncZoomChoice()
		return
	}
	if percent, err := strconv.ParseFloat(strings.TrimSuffix(choice, "%"), 64); err == nil {
		e.setCanvasZoom(percent / 100)
	}
}

// syncCanvasMode follows Preview, which is the running look of the window: flat, and
// where it was left when Preview ends.
func (e *Editor) syncCanvasMode() {
	if e.canvasPreview == e.Preview {
		return
	}
	e.canvasPreview = e.Preview
	e.canvas.SetGestures(!e.Preview)
	if e.Preview {
		e.canvas.SetBackground(fluidui.FlowBackgroundNone)
		e.canvasDesignView, e.canvasDesignFitted = e.canvas.Viewport(), e.canvasFitted
		e.fitCanvas()
		return
	}
	e.canvas.SetBackground(fluidui.FlowBackgroundDots)
	if e.canvasDesignFitted {
		e.fitCanvas()
		return
	}
	e.canvas.SetViewport(e.canvasDesignView)
}

// revealOnCanvas moves the canvas as little as shows what is on it.
func (e *Editor) revealOnCanvas(b fluidui.Rect) {
	view, ok := e.UI.Bounds(canvasScroll)
	if !ok || view.W <= 4 {
		return
	}
	room := view.Inset(canvasRevealRoom)
	dx, dy := revealDelta(b.X, b.W, room.X, room.W), revealDelta(b.Y, b.H, room.Y, room.H)
	if dx != 0 || dy != 0 {
		next := e.canvas.Viewport()
		next.X, next.Y = next.X-dx, next.Y-dy
		e.canvas.SetViewport(next)
	}
}

// canvasKey is what the keyboard does to the canvas, from anywhere in Design.
func (e *Editor) canvasKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if !(mods.Meta || mods.Control) || !e.onCanvas() || e.start != nil || e.Preview {
		return false
	}
	switch {
	case (key == fluidui.Key0 || key == fluidui.KeyNumpad0) && mods.Shift:
		e.setCanvasZoom(1)
	case key == fluidui.Key0 || key == fluidui.KeyNumpad0:
		e.fitCanvas()
		e.syncZoomChoice()
	case key == fluidui.KeyEqual || key == fluidui.KeyNumpadAdd:
		e.setCanvasZoom(e.zoom * zoomStep)
	case key == fluidui.KeyMinus || key == fluidui.KeyNumpadSubtract:
		e.setCanvasZoom(e.zoom / zoomStep)
	default:
		return false
	}
	return true
}

func (e *Editor) keyReleased(key fluidui.Key, _ fluidui.Modifiers) {
	if key == fluidui.KeySpace {
		e.canvas.SetGrab(false)
	}
}
