package constructor

import (
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	wireNodeText  = 11.
	wireLabelText = 10.
	wireFocusDim  = .4 // what is left of the rest while something is in focus
)

// wiringLinesElement paints the wires and nodes. It takes the pointer only where the
// lines are, by its HitTest, and everything else reaches the canvas beneath.
type wiringLinesElement struct{ e *Editor }

func (w *wiringLinesElement) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: w.e.wiring.size.W, Height: w.e.wiring.size.H}
}
func (*wiringLinesElement) Layout(fluidui.ElementSize) {}
func (w *wiringLinesElement) Paint(r *fluidui.Renderer, c fluidui.CustomPaintContext) {
	w.e.paintWiring(r, c.Bounds)
}

func (w *wiringLinesElement) HandleEvent(c fluidui.CustomElementContext, ev fluidui.CustomElementEvent) bool {
	e := w.e
	switch ev.Kind {
	case fluidui.CustomPointerLeave:
		if e.setWiringHover(noWiringHit) {
			c.Invalidate()
		}
	case fluidui.CustomPointer:
		hit := e.wiringHitAt(ev.Pointer.X, ev.Pointer.Y)
		switch ev.Pointer.Phase {
		case fluidui.PointerMove:
			if e.setWiringHover(hit) {
				c.Invalidate()
			}
		case fluidui.PointerRelease:
			if hit != noWiringHit && hit == e.wiring.hover {
				e.wiringClick(hit, ev.Modifiers)
				c.Invalidate()
			}
		}
	}
	return false
}

// wiringPinsElement is the pins. They have to be over the design's hits, so this is over
// them as well, and it stays out of the way by its HitTest as the lines do.
type wiringPinsElement struct{ e *Editor }

func (w *wiringPinsElement) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	shows := w.e.canvasShows()
	return fluidui.ElementSize{Width: shows.W, Height: shows.H}
}
func (*wiringPinsElement) Layout(fluidui.ElementSize) {}

// Removed lets go of a wire when the canvas is rebuilt under it, which takes the capture
// with it: nothing would end the drag otherwise.
func (w *wiringPinsElement) Removed() {
	w.e.wiring.press, w.e.wiring.drag, w.e.wiring.inTray, w.e.wiring.open, w.e.wiring.markOn = nil, nil, false, "", ""
}

func (w *wiringPinsElement) Paint(r *fluidui.Renderer, c fluidui.CustomPaintContext) {
	r.Clip(w.e.canvasShows(), 0, func() { w.e.paintPins(r) })
}

func (w *wiringPinsElement) HandleEvent(c fluidui.CustomElementContext, ev fluidui.CustomElementEvent) bool {
	e := w.e
	shows := e.canvasShows()
	x, y := ev.Pointer.X+shows.X, ev.Pointer.Y+shows.Y
	switch ev.Kind {
	case fluidui.CustomPointerEnter:
		e.wiring.inTray = true
	case fluidui.CustomPointerLeave:
		e.wiring.inTray, e.wiring.open, e.wiring.markOn = false, "", ""
		e.showWiringHint("")
	case fluidui.CustomPointer:
		e.pinPointer(ev.Pointer.Phase, x, y, ev.Modifiers)
	default:
		return false
	}
	c.Invalidate()
	return false
}

// mountWiringPins adds the pin layer with the canvas's hits, which is the only way to go
// over them. There is nothing to mount with the graph off, or in Preview, where a build
// of the canvas returns before this.
func (e *Editor) mountWiringPins() error {
	if !e.wiringOn() {
		return nil
	}
	element := fluidui.NewCustomElement(&wiringPinsElement{e}, fluidui.CustomElementOptions{}).ID(wiringPins)
	element.Widget.Parent = canvasMarks
	// Over everything else on the design, the selection's handles too, so the open pins
	// are never under anything. Its HitTest takes only the pins themselves.
	element.Widget.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Order: wiringPinsOrder}
	element.Widget.PresentationBounds = e.canvasShows
	element.Widget.HitTest = e.wiringPinsHit
	if err := e.UI.AddTree(element); err != nil {
		return err
	}
	e.overlays = append(e.overlays, wiringPins)
	return nil
}

func cutHitID(id string) (string, bool) {
	name, ok := strings.CutPrefix(id, "design-hit:")
	return strings.TrimSuffix(name, tabHeaderSuffix), ok
}

func fade(c color.NRGBA, alpha float64) color.NRGBA {
	c.A = uint8(float64(c.A) * max(0, min(1, alpha)))
	return c
}

// wireValueInk is a kind of value's colour, which a pin and its wire share, as in a
// Blueprint. Each is its own hue in both appearances, and none is the design's business.
func wireValueInk(kind string, dark bool) color.NRGBA {
	pick := func(light, night color.NRGBA) color.NRGBA {
		if dark {
			return night
		}
		return light
	}
	switch kind {
	case viewdoc.KindBool:
		return pick(color.NRGBA{200, 52, 58, 255}, color.NRGBA{244, 112, 112, 255})
	case viewdoc.KindString:
		return pick(color.NRGBA{190, 40, 160, 255}, color.NRGBA{238, 120, 218, 255})
	case viewdoc.KindNumber:
		return pick(color.NRGBA{26, 140, 74, 255}, color.NRGBA{92, 216, 134, 255})
	case viewdoc.KindList:
		return pick(color.NRGBA{196, 106, 12, 255}, color.NRGBA{246, 168, 76, 255})
	}
	return pick(color.NRGBA{30, 110, 200, 255}, color.NRGBA{104, 176, 250, 255}) // records
}

func (e *Editor) wireInk(kind wireKind, value, problem string) color.NRGBA {
	switch {
	case problem != "":
		return e.Theme.Destructive
	case kind == wireExec:
		return e.Theme.Foreground
	}
	return wireValueInk(value, e.Theme.Dark)
}

func (e *Editor) pinInk(pin wirePin) color.NRGBA {
	if pin.exec {
		return e.Theme.Foreground
	}
	return wireValueInk(pin.value, e.Theme.Dark)
}

// wirePoints maps a stretch of a wire onto the screen.
func wirePoints(points []flow.XYPosition, origin fluidui.Rect, zoom float64) [][2]float64 {
	screen := make([][2]float64, len(points))
	for i, p := range points {
		screen[i] = [2]float64{origin.X + p.X*zoom, origin.Y + p.Y*zoom}
	}
	return screen
}

func (e *Editor) strokeWire(r *fluidui.Renderer, points [][2]float64, kind wireKind, width float64, ink color.NRGBA, zoom float64) {
	if kind == wireRead {
		dash := max(3, 5*zoom)
		r.StrokeDashed(points, width, ink, []float64{dash, dash * .75}, 0)
		return
	}
	r.Stroke(points, width, ink)
}

// wireArrow is the head of a binding's wire, as large as an action's pin, which is the
// head of an event's: the same arrow on every wire.
func wireArrow(r *fluidui.Renderer, x, y, dx, zoom float64, ink color.NRGBA) {
	size := max(6, min(10, 8*zoom)) // an action node's pin, as paintNode draws it
	arrow := flow.Arrow(flow.XYPosition{X: x, Y: y}, flow.XYPosition{X: dx, Y: 0}, size*1.1, size*1.2)
	points := make([][2]float64, len(arrow))
	for i, p := range arrow {
		points[i] = [2]float64{p.X, p.Y}
	}
	r.Polygon(points, ink)
}

// paintPinMark draws a pin: a triangle for what runs, a circle for what holds a value,
// filled when something is wired to it, as a Blueprint's are.
func paintPinMark(r *fluidui.Renderer, x, y, size float64, exec, wired bool, ink, ground color.NRGBA) {
	if exec {
		shape := [][2]float64{{x - size*.45, y - size*.6}, {x + size*.65, y}, {x - size*.45, y + size*.6}}
		r.Polygon(shape, ink)
		if !wired {
			inner := [][2]float64{{x - size*.2, y - size*.3}, {x + size*.25, y}, {x - size*.2, y + size*.3}}
			r.Polygon(inner, ground)
		}
		return
	}
	box := fluidui.Rect{X: x - size/2, Y: y - size/2, W: size, H: size}
	r.Fill(box, size/2, ground)
	r.Border(box, size/2, max(1, size/5), ink)
	if wired {
		r.Fill(box.Inset(size/4), size/4, ink)
	}
}

// paintWiring draws the graph, with what is in focus on top of what is not.
func (e *Editor) paintWiring(r *fluidui.Renderer, b fluidui.Rect) {
	l := e.wiring.layout
	origin, ok := e.UI.Bounds(e.canvasRoot)
	if l == nil || !ok || len(l.wires) == 0 {
		return
	}
	zoom := e.canvas.Viewport().Zoom
	detail := wiringDetailFor(zoom, len(l.wires))
	wires, nodes, focused := e.wiringFocus()
	for pass := range 2 {
		for i := range l.wires {
			if wires[i] == (pass == 1) {
				e.paintWire(r, &l.wires[i], origin, zoom, detail, wires[i], focused)
			}
		}
	}
	e.paintMarkers(r, l, origin, zoom)
	if detail.names != namesNone {
		top := l.nodes[0].box
		r.Text(fluidui.Rect{X: origin.X + top.X*zoom, Y: origin.Y + top.Y*zoom - 18, W: 120, H: 16}, "Wired to", 11, 500, e.Theme.MutedForeground, false)
	}
	for i := range l.nodes {
		e.paintWireNode(r, &l.nodes[i], origin, zoom, detail, nodes[i], focused)
	}
	for _, hit := range []wiringHit{e.wiring.hover} {
		e.paintHoverOutline(r, l, hit)
	}
}

func (e *Editor) paintWire(r *fluidui.Renderer, w *wireRoute, origin fluidui.Rect, zoom float64, d wiringDetail, focus, anyFocus bool) {
	line, inside := d.line, d.inside
	switch {
	case focus:
		line, inside = 1, .9
	case anyFocus:
		line, inside = line*wireFocusDim, inside*wireFocusDim
	}
	if w.hidden {
		line, inside = line*.6, inside*.6
	}
	link := w.links[0]
	ink := e.wireInk(link.kind, link.value, link.problem)
	width := max(1, min(3, 1.5*zoom))
	if link.kind == wireExec && (focus || d.labels > 0) {
		width = max(1.25, min(3.5, 2*zoom)) // heavier than data, until there are too many to carry that
	}
	in := wirePoints(w.points[:2], origin, zoom)
	out := wirePoints(w.points[1:], origin, zoom)
	pin := max(5, min(9, 7*zoom)) // the component's pin, where the wire starts
	marked := focus || zoom >= .45
	if inside > .02 {
		r.Stroke(in, width+2, fade(e.Theme.Background, inside*.7))
		e.strokeWire(r, in, link.kind, width, fade(ink, inside), zoom)
		if marked {
			// Beside the component, not across its edge and over what it draws.
			paintPinMark(r, in[0][0]+pin/2, in[0][1], pin, false, true, fade(ink, max(inside, .6)), fade(e.Theme.Card, max(inside, .6)))
		}
	}
	e.strokeWire(r, out, link.kind, width, fade(ink, line), zoom)
	// Every wire, an event's as a binding's, leaves a round pin on the component and
	// points into the round pin of what it is wired to in Go, its tip on the pin's edge.
	{
		tip := out[len(out)-1]
		wireArrow(r, tip[0]-max(6, min(10, 8*zoom))/2-1, tip[1], 1, zoom, fade(ink, line)) // the node's pin, as paintNode draws it
	}
	strength := d.labels
	if focus {
		strength = 1
	} else if !w.fits || anyFocus {
		strength = 0
	}
	if strength > .02 && (focus || zoom >= .4) {
		size := max(8, wireLabelText*zoom)
		box := fluidui.Rect{X: origin.X + w.label.X*zoom, Y: origin.Y + w.label.Y*zoom, W: w.label.W * zoom, H: w.label.H * zoom}
		box.W, box.H = max(box.W, 8+measured(r, w.text, size, 600)), max(box.H, size+4)
		box.Y = origin.Y + w.lane*zoom - box.H/2
		r.Fill(box, box.H/2, fade(e.Theme.Card, strength))
		r.Border(box, box.H/2, 1, fade(ink, strength*.5))
		r.Text(box, w.text, size, 600, fade(e.Theme.Foreground, strength), true)
	}
}

func measured(r *fluidui.Renderer, text string, size float64, weight int) float64 {
	width, _ := r.Measure(text, size, weight)
	return width
}

// nodeText fits a name to a node. Where there is room for less it gives up the model
// first, then the start of the rest, as the end is what tells two names apart.
func nodeText(r *fluidui.Renderer, name string, names nodeNames, size, width float64) string {
	if names == namesShort && measured(r, name, size, 500) > width {
		if i := strings.LastIndexByte(name, '.'); i >= 0 {
			name = name[i+1:]
		}
	}
	for runes := []rune(name); measured(r, name, size, 500) > width && len(runes) > 2; {
		runes = runes[1:]
		name = "…" + string(runes)
	}
	return name
}

func (e *Editor) paintWireNode(r *fluidui.Renderer, n *wireNode, origin fluidui.Rect, zoom float64, d wiringDetail, focus, anyFocus bool) {
	box := fluidui.Rect{X: origin.X + n.box.X*zoom, Y: origin.Y + n.box.Y*zoom, W: n.box.W * zoom, H: n.box.H * zoom}
	kind := wireRead
	if n.kind != goState {
		kind = wireExec
	}
	ink := e.wireInk(kind, n.value, n.problem)
	strength := 1.
	if anyFocus && !focus {
		strength = .55
	}
	// A pure node in a Blueprint is the compact one, and state here is that: a pill.
	radius := box.H / 2
	if n.kind != goState {
		radius = min(box.H/2, 5*zoom)
	}
	r.Fill(box, radius, fade(e.Theme.Card, max(strength, .85)))
	border := 1.
	if focus {
		border = 2
	}
	r.Border(box, radius, border, fade(ink, strength*.8))
	icon := lucide.Variable
	switch {
	case n.problem != "":
		icon = lucide.Unplug
	case n.kind == goAction:
		icon = lucide.Zap
	case n.kind == goView:
		icon = lucide.AppWindow
	}
	names := d.names
	if names == namesNone {
		if focus {
			e.paintNodeCallout(r, n, box, ink)
		}
		return
	}
	size := max(7.5, wireNodeText*zoom)
	glyph := max(9, 13*zoom)
	_ = r.DrawIcon(fluidui.Rect{X: box.X + 9*zoom, Y: box.Y + (box.H-glyph)/2, W: glyph, H: glyph}, icon, fluidui.IconOptions{Color: fade(ink, strength)})
	text := fluidui.Rect{X: box.X + 9*zoom + glyph + 5*zoom, Y: box.Y, W: box.W - 9*zoom - glyph - 11*zoom, H: box.H}
	r.WithFontFamily(fluidui.MonospaceFont, func() {
		r.Text(text, nodeText(r, n.name, names, size, text.W), size, 500, fade(e.Theme.Foreground, strength), false)
	})
	// Every node's pin is round, an action's as a property's: the wire's arrow says which
	// way it goes.
	paintPinMark(r, box.X, box.Y+box.H/2, max(6, min(10, 8*zoom)), false, true, fade(ink, strength), e.Theme.Card)
}

// paintNodeCallout names a node too small to hold its name, for what is in focus.
func (e *Editor) paintNodeCallout(r *fluidui.Renderer, n *wireNode, box fluidui.Rect, ink color.NRGBA) {
	r.WithFontFamily(fluidui.MonospaceFont, func() {
		width := measured(r, n.name, 11, 500) + 14
		chip := fluidui.Rect{X: box.X + box.W + 6, Y: box.Y + box.H/2 - 10, W: width, H: 20}
		r.Fill(chip, 5, e.Theme.Card)
		r.Border(chip, 5, 1, fade(ink, .8))
		r.Text(chip, n.name, 11, 500, e.Theme.Foreground, true)
	})
}

// paintMarkers marks a component whose visible is bound: of everything a design can bind,
// it is what makes a control not be there, which a static canvas cannot show.
func (e *Editor) paintMarkers(r *fluidui.Renderer, l *wiringLayout, origin fluidui.Rect, zoom float64) {
	if zoom < .3 {
		return
	}
	size := max(12, min(18, 16*zoom))
	for i := range l.wires {
		w := &l.wires[i]
		for _, link := range w.links {
			if link.entry != "visible" || w.hidden {
				continue
			}
			box := e.selectionBox(link.component)
			if box.H <= 0 {
				continue
			}
			chip := fluidui.Rect{X: box.X + box.W - size*.6, Y: box.Y - size*.4, W: size, H: size}
			r.Fill(chip, size/2, e.Theme.Card)
			r.Border(chip, size/2, 1, wireValueInk(viewdoc.KindBool, e.Theme.Dark))
			_ = r.DrawIcon(chip.Inset(size*.18), lucide.Eye, fluidui.IconOptions{Color: wireValueInk(viewdoc.KindBool, e.Theme.Dark)})
		}
	}
}

// paintHoverOutline ties a wire or node to its components while the pointer is on it.
func (e *Editor) paintHoverOutline(r *fluidui.Renderer, l *wiringLayout, hit wiringHit) {
	var wires []int
	switch {
	case hit.wire >= 0 && hit.wire < len(l.wires):
		wires = []int{hit.wire}
	case hit.node >= 0 && hit.node < len(l.nodes):
		wires = l.nodes[hit.node].wires
	}
	for _, i := range wires {
		w := &l.wires[i]
		link := w.links[0]
		if box := e.selectionBox(w.component()); box.H > 0 {
			r.Border(box, 3, 2, e.wireInk(link.kind, link.value, link.problem))
		}
	}
}

// pinPress is a press on a pin, which is a click until it moves.
type pinPress struct {
	pin    wirePin
	x, y   float64
	sx, sy float64 // where the pin is
	alt    bool
}

// wireDrag is a wire on its way to somewhere.
type wireDrag struct {
	from   wirePin
	sx, sy float64
	x, y   float64
	tray   string   // the component under it, whose pins are out
	marked []string // the components that can take it
	target *wirePin // what it is over that it could join
	note   string   // why not, or what to do
}

// pinRow is one row of a component's pins.
type pinRow struct {
	pin  wirePin
	box  fluidui.Rect
	x, y float64 // the pin itself
}

// pinTray is a component's pins beside it. It has a constant size on the screen, unlike
// everything else in the graph, because it is for aiming at. Until the pointer rests on
// it, or a wire is on its way, it is a mark the size of one pin, so that it is not over
// what is next to the component.
type pinTray struct {
	id     string
	open   bool
	wired  bool         // one of its pins is
	card   fluidui.Rect // the mark, or the pins once open
	bridge fluidui.Rect // the gap to the component, so that the way to the pins does not end them
	rows   []pinRow
}

const (
	pinRowH      = 19.
	pinMark      = 18. // the mark's side
	pinMarkLeast = 10.
	pinTrayIn    = 14. // from a component's edge, which keeps it clear of the resize handle
)

// placeTray puts the mark beside a component: to its right, its left, under it or over
// it, the first of those that is in the window, clear of the edges it is resized by, and
// on none of the others. With no such place it goes over the component's own end, as
// it does for a control as wide as its window. The bridge is the gap between the two.
func placeTray(box, window, shows fluidui.Rect, others []fluidui.Rect, size float64) (mark, bridge fluidui.Rect) {
	room := intersection(shows.Inset(4), window.Inset(windowEdgeIn))
	y := box.Y + (box.H-size)/2
	for _, place := range [][2]fluidui.Rect{
		{{X: box.X + box.W + pinTrayIn, Y: y, W: size, H: size}, {X: box.X + box.W, Y: y, W: pinTrayIn, H: size}},
		{{X: box.X - pinTrayIn - size, Y: y, W: size, H: size}, {X: box.X - pinTrayIn, Y: y, W: pinTrayIn, H: size}},
		{{X: box.X, Y: box.Y + box.H + pinTrayIn, W: size, H: size}, {X: box.X, Y: box.Y + box.H, W: size, H: pinTrayIn}},
		{{X: box.X, Y: box.Y - pinTrayIn - size, W: size, H: size}, {X: box.X, Y: box.Y - pinTrayIn, W: size, H: pinTrayIn}},
	} {
		mark, bridge = place[0], place[1]
		// Within the room by its edges: comparing it with its own intersection is off by
		// a rounding error for some places, which sent the mark under the control.
		within := mark.X >= room.X && mark.Y >= room.Y && mark.X+mark.W <= room.X+room.W && mark.Y+mark.H <= room.Y+room.H
		if within && !slices.ContainsFunc(others, func(other fluidui.Rect) bool { return overlaps(other, mark) || overlaps(other, bridge) }) {
			return mark, bridge
		}
	}
	// A component shorter than the mark has a smaller one, which stays off its neighbours.
	size = min(size, max(box.H, pinMarkLeast))
	mark = fluidui.Rect{X: box.X + box.W - size - 8, Y: box.Y + (box.H-size)/2, W: size, H: size} // in from its resize handle
	mark.X = max(shows.X+4, min(mark.X, shows.X+shows.W-size-4))
	mark.Y = max(shows.Y+4, min(mark.Y, shows.Y+shows.H-size-4))
	return mark, fluidui.Rect{}
}

func overlaps(a, b fluidui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// openTray is the pins, out from their mark: away from the component, and on the canvas.
func openTray(mark, box, shows fluidui.Rect, width, height float64) fluidui.Rect {
	x := mark.X
	if mark.X+mark.W <= box.X {
		x = mark.X + mark.W - width
	}
	x = max(shows.X+4, min(x, shows.X+shows.W-width-4))
	y := max(shows.Y+4, min(mark.Y+(mark.H-height)/2, shows.Y+shows.H-height-4))
	return fluidui.Rect{X: x, Y: y, W: width, H: height}
}

// trayNeighbours is what a component's mark keeps off: every other component, but for
// those it is in, which are behind it, and those in it.
func (e *Editor) trayNeighbours(id string) []fluidui.Rect {
	var walk func(n *viewdoc.Node) ([]fluidui.Rect, bool)
	walk = func(n *viewdoc.Node) (boxes []fluidui.Rect, holds bool) {
		if n.ID == id {
			return nil, true
		}
		if e.hiddenBy(n.ID) != "" {
			return nil, false
		}
		for _, child := range n.Children {
			inner, held := walk(child)
			boxes, holds = append(boxes, inner...), holds || held
		}
		if box := e.selectionBox(n.ID); !holds && box.H > 0 {
			boxes = append(boxes, box)
		}
		return boxes, holds
	}
	boxes, _ := walk(e.Document.CurrentWindow().Root)
	return boxes
}

func (e *Editor) trayOf(id string, open bool) *pinTray {
	box := e.selectionBox(id)
	if box.H <= 0 {
		return nil
	}
	pins := e.componentPins(id)
	if len(pins) == 0 {
		return nil
	}
	shows := e.canvasShows()
	tray := &pinTray{id: id, open: open, wired: slices.ContainsFunc(pins, func(pin wirePin) bool { return pin.bound != "" })}
	tray.card, tray.bridge = placeTray(box, e.windowBox(e.Document.CurrentWindow().Root.ID), shows, e.trayNeighbours(id), pinMark)
	if !open {
		return tray
	}
	measure := e.wireMeasure(11, 500, fluidui.SansFont)
	width := 0.
	for _, pin := range pins {
		width = max(width, measure(pin.label()))
	}
	card := openTray(tray.card, box, shows, width+34, float64(len(pins))*pinRowH+6)
	tray.card = card
	for i, pin := range pins {
		row := fluidui.Rect{X: card.X, Y: card.Y + 3 + float64(i)*pinRowH, W: card.W, H: pinRowH}
		tray.rows = append(tray.rows, pinRow{pin: pin, box: row, x: card.X + card.W - 12, y: row.Y + row.H/2})
	}
	return tray
}

// shownTray is the pins that are out: on the selected component, or the one the pointer
// has rested on, or under a wire on the way to a component. Nothing else needs them.
// They are open under a wire, and once the pointer has rested on their mark.
func (e *Editor) shownTray() *pinTray {
	if e.wiring.layout == nil || e.Preview {
		return nil
	}
	if d := e.wiring.drag; d != nil {
		if d.tray == "" {
			return nil
		}
		return e.trayOf(d.tray, true)
	}
	if e.inline != nil || e.resizing() || e.drop.valid {
		return nil
	}
	if e.wiring.tray != "" {
		return e.trayOf(e.wiring.tray, e.wiring.open == e.wiring.tray)
	}
	selected := e.Document.SelectedIDs()
	if len(selected) == 1 && selected[0] != e.Document.CurrentWindow().Root.ID {
		return e.trayOf(selected[0], e.wiring.open == selected[0])
	}
	return nil
}

// overMark is the pointer on the pins' mark, which lights up under it. A click opens
// the pins: they never come out as the pointer passes, over whatever is on its way.
func (e *Editor) overMark(x, y float64, press bool) (opened bool) {
	tray := e.shownTray()
	switch on := tray != nil && !tray.open && tray.card.Contains(x, y); {
	case !on:
		e.wiring.markOn = ""
	case press:
		e.wiring.open, e.wiring.markOn = tray.id, ""
		return true
	default:
		e.wiring.markOn = tray.id
	}
	return false
}

// nodePinAt is the node with its pin at a point on the screen.
func (e *Editor) nodePinAt(x, y float64) int {
	l := e.wiring.layout
	origin, ok := e.UI.Bounds(e.canvasRoot)
	if l == nil || !ok {
		return -1
	}
	zoom := e.canvas.Viewport().Zoom
	for i := range l.nodes {
		pin := l.nodes[i].pin()
		if math.Hypot(origin.X+pin.X*zoom-x, origin.Y+pin.Y*zoom-y) <= 9 {
			return i
		}
	}
	return -1
}

func (e *Editor) wiringPinsHit(x, y float64) bool {
	shows := e.canvasShows()
	x, y = x+shows.X, y+shows.Y
	if tray := e.shownTray(); tray != nil && (tray.card.Contains(x, y) || tray.bridge.Contains(x, y) && !e.onResizeHandle(x, y)) {
		return true
	}
	return e.nodePinAt(x, y) >= 0
}

// onResizeHandle is a point on one of the selection's handles, which the bridge from a
// component to its mark crosses, and which a press there has to be left to.
func (e *Editor) onResizeHandle(x, y float64) bool {
	for _, handle := range resizeHandles {
		if e.handleNow(handle.x, handle.y).Contains(x, y) {
			return true
		}
	}
	return false
}

// pinAt finds the pin a press takes hold of.
func (e *Editor) pinAt(x, y float64) (wirePin, float64, float64, bool) {
	if tray := e.shownTray(); tray != nil {
		for _, row := range tray.rows {
			if row.box.Contains(x, y) {
				return row.pin, row.x, row.y, true
			}
		}
	}
	if i := e.nodePinAt(x, y); i >= 0 {
		node := e.wiring.layout.nodes[i]
		origin, _ := e.UI.Bounds(e.canvasRoot)
		zoom := e.canvas.Viewport().Zoom
		return goPin(node), origin.X + node.pin().X*zoom, origin.Y + node.pin().Y*zoom, true
	}
	return wirePin{}, 0, 0, false
}

// pinPointer is the pointer on a pin: a press and a release is a click, and a press
// that moves is a wire.
func (e *Editor) pinPointer(phase fluidui.PointerPhase, x, y float64, mods fluidui.Modifiers) {
	w := &e.wiring
	switch phase {
	case fluidui.PointerPress:
		if e.overMark(x, y, true) {
			return // the press that brings the pins out is not one on the pin now under it
		}
		if pin, sx, sy, ok := e.pinAt(x, y); ok {
			w.press = &pinPress{pin: pin, x: x, y: y, sx: sx, sy: sy, alt: mods.Alt}
		}
	case fluidui.PointerMove:
		if w.drag != nil {
			e.moveWireDrag(x, y)
			return
		}
		if w.press != nil && math.Hypot(x-w.press.x, y-w.press.y) >= wireDragStart {
			e.startWireDrag(*w.press)
			e.moveWireDrag(x, y)
			return
		}
		e.overMark(x, y, false)
		if pin, _, _, ok := e.pinAt(x, y); ok {
			e.showWiringHint(e.pinHint(pin))
		} else {
			e.showWiringHint("")
		}
	case fluidui.PointerRelease:
		press, drag := w.press, w.drag
		w.press, w.drag = nil, nil
		switch {
		case drag != nil:
			e.dropWire(drag)
		case press != nil:
			e.clickPin(press)
		}
		e.showWiringHint("")
	case fluidui.PointerCancel:
		w.press, w.drag = nil, nil
	}
}

func (e *Editor) pinHint(pin wirePin) string {
	switch {
	case pin.component == "":
		return pin.name + " · Drag onto a component's pin"
	case pin.bound != "":
		return pin.label() + " · " + pin.bound + " · Click to go to it · Alt-click to remove · Drag to rewire"
	case pin.exec:
		return pin.label() + " · Drag to an action, or anywhere else for a list"
	}
	return pin.label() + " · " + valueWord(pin.value) + " · Drag to a property, or anywhere else for a list"
}

// clickPin goes to a pin's row in the Inspector, or with Alt removes its wire.
func (e *Editor) clickPin(press *pinPress) {
	pin := press.pin
	if pin.component == "" {
		return
	}
	link := wireLink{component: pin.component, entry: pin.name, kind: wireRead, target: pin.bound}
	if pin.exec {
		link.kind = wireExec
	}
	if press.alt {
		if pin.bound != "" {
			e.cutWire([]wireLink{link})
		}
		return
	}
	e.inspectBinding(link)
}

func (e *Editor) startWireDrag(press pinPress) {
	d := &wireDrag{from: press.pin, sx: press.sx, sy: press.sy, x: press.x, y: press.y}
	e.wiring.press, e.wiring.drag, e.wiring.tray = nil, d, ""
	if press.pin.component != "" {
		return
	}
	// From Go: every component that can take it says so.
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		for _, pin := range e.componentPins(n.ID) {
			if e.pinRefused(pin, press.pin) == "" {
				d.marked = append(d.marked, n.ID)
				break
			}
		}
		return true
	})
}

// componentAt is the innermost component showing at a point on the screen.
func (e *Editor) componentAt(x, y float64) string {
	found := ""
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		if e.hiddenBy(n.ID) != "" {
			return false
		}
		if b, ok := e.UI.Bounds(viewdoc.WidgetID(n.ID)); ok && e.clippedBounds(n.ID, b).Contains(x, y) {
			found = n.ID
			return true
		}
		return n.ID == e.Document.CurrentWindow().Root.ID
	})
	return found
}

// moveWireDrag works out what a wire is over and whether it could join it.
func (e *Editor) moveWireDrag(x, y float64) {
	d := e.wiring.drag
	d.x, d.y, d.target, d.note = x, y, nil, ""
	if d.from.component != "" {
		d.tray = d.from.component // what it came from stays out, so that it comes from something
		e.wireOverGo(d, x, y)
	} else {
		d.tray = ""
		e.wireOverComponent(d, x, y)
	}
	if d.target != nil {
		d.note = e.pinRefused(d.from, *d.target)
	}
}

// wireOverGo is a wire from a component, which is after a node.
func (e *Editor) wireOverGo(d *wireDrag, x, y float64) {
	l := e.wiring.layout
	origin, ok := e.UI.Bounds(e.canvasRoot)
	if l == nil || !ok {
		return
	}
	zoom := e.canvas.Viewport().Zoom
	for i := range l.nodes {
		box := l.nodes[i].box
		if (fluidui.Rect{X: origin.X + box.X*zoom, Y: origin.Y + box.Y*zoom, W: box.W * zoom, H: box.H * zoom}).Inset(-6).Contains(x, y) {
			pin := goPin(l.nodes[i])
			d.target = &pin
			return
		}
	}
	root := e.Document.CurrentWindow().Root.ID
	if at := e.componentAt(x, y); at != "" && at != root && at != d.from.component {
		d.note = pinsRefuse(d.from, wirePin{component: at})
	}
}

// wireOverComponent is a wire from a node, which is after a pin.
func (e *Editor) wireOverComponent(d *wireDrag, x, y float64) {
	at := e.componentAt(x, y)
	if at == "" {
		return
	}
	d.tray = at
	tray := e.trayOf(at, true)
	if tray == nil {
		d.note = "This component has no pins"
		return
	}
	if tray.card.Contains(x, y) {
		for i, row := range tray.rows {
			if row.box.Contains(x, y) {
				d.target = &tray.rows[i].pin
				return
			}
		}
	}
	var fitting []wirePin
	reason := ""
	for _, row := range tray.rows {
		if refusal := e.pinRefused(row.pin, d.from); refusal == "" {
			fitting = append(fitting, row.pin)
		} else if reason == "" {
			reason = refusal
		}
	}
	switch len(fitting) {
	case 0:
		d.note = reason
	case 1:
		d.target = &fitting[0]
	default:
		d.note = "Drop on a pin: this component has several that fit"
	}
}

func (e *Editor) dropWire(d *wireDrag) {
	e.moveWireDragTo(d)
	switch {
	case d.target != nil && d.note == "":
		e.joinPins(d.from, *d.target)
	case d.note != "":
		e.Status = d.note
	case d.from.component != "":
		e.requestQuick(d.from.component, d.from.name, d.from.exec, fluidui.Rect{X: d.x, Y: d.y, W: 1, H: 1})
	default:
		e.Status = "Drop on a component's pin"
	}
}

func (e *Editor) moveWireDragTo(d *wireDrag) {
	e.wiring.drag = d
	e.moveWireDrag(d.x, d.y)
	e.wiring.drag = nil
}

// cancelWireDrag is Escape: the wire goes, and nothing changes.
func (e *Editor) cancelWireDrag() bool {
	if e.wiring.drag == nil {
		return false
	}
	e.wiring.drag, e.wiring.press = nil, nil
	e.showWiringHint("")
	return true
}

func (e *Editor) paintPins(r *fluidui.Renderer) {
	d := e.wiring.drag
	if d != nil {
		e.paintDragMarks(r, d)
	}
	if tray := e.shownTray(); tray != nil {
		e.paintTray(r, tray, d)
	}
	if d != nil {
		e.paintDragWire(r, d)
	}
}

// paintDragMarks shows where a wire can go: all of it, as a Blueprint does.
func (e *Editor) paintDragMarks(r *fluidui.Renderer, d *wireDrag) {
	if d.from.component == "" {
		for _, id := range d.marked {
			if box := e.selectionBox(id); box.H > 0 {
				ink := e.pinInk(d.from)
				r.Border(box, 3, 1, fade(ink, .55))
				paintPinMark(r, box.X+box.W, box.Y+box.H/2, 9, d.from.exec, false, ink, e.Theme.Card)
			}
		}
		return
	}
	l := e.wiring.layout
	origin, ok := e.UI.Bounds(e.canvasRoot)
	if l == nil || !ok {
		return
	}
	zoom := e.canvas.Viewport().Zoom
	for i := range l.nodes {
		if e.pinRefused(d.from, goPin(l.nodes[i])) != "" {
			continue
		}
		box := l.nodes[i].box
		ring := fluidui.Rect{X: origin.X + box.X*zoom, Y: origin.Y + box.Y*zoom, W: box.W * zoom, H: box.H * zoom}.Inset(-3)
		r.Border(ring, ring.H/2, 2, e.pinInk(d.from))
	}
}

func (e *Editor) paintTray(r *fluidui.Renderer, tray *pinTray, d *wireDrag) {
	if !tray.open {
		box := tray.card
		fill, border, ink := e.Theme.Card, e.Theme.Border, e.Theme.Foreground
		if e.wiring.markOn == tray.id { // under the pointer: a click opens it
			fill, border, ink = e.Theme.Primary, e.Theme.Primary, e.Theme.PrimaryForeground
		}
		r.Shadow(box, box.H/2, 6, fade(color.NRGBA{A: 255}, .14))
		r.Fill(box, box.H/2, fill)
		r.Border(box, box.H/2, 1, border)
		paintPinMark(r, box.X+box.W/2, box.Y+box.H/2, box.W*.45, false, tray.wired, ink, fill)
		return
	}
	r.Shadow(tray.card, 6, 12, fade(color.NRGBA{A: 255}, .18))
	r.Fill(tray.card, 6, e.Theme.Card)
	r.Border(tray.card, 6, 1, e.Theme.Border)
	for _, row := range tray.rows {
		pin := row.pin
		ink := e.pinInk(pin)
		strength := 1.
		if d != nil && d.from.component == "" && e.pinRefused(pin, d.from) != "" {
			strength = .35
		}
		if d != nil && d.target != nil && d.target.component == pin.component && d.target.name == pin.name {
			r.Fill(row.box.Inset(1), 4, fade(ink, .18))
		}
		r.Text(fluidui.Rect{X: row.box.X + 8, Y: row.box.Y, W: row.box.W - 26, H: row.box.H}, pin.label(), 11, 500, fade(e.Theme.Foreground, strength), false)
		paintPinMark(r, row.x, row.y, 9, pin.exec, pin.bound != "", fade(ink, strength), e.Theme.Card)
		e.paintStitch(r, tray, row)
	}
}

// paintStitch joins a wired pin to its wire, so the tray reads as the end of the line.
func (e *Editor) paintStitch(r *fluidui.Renderer, tray *pinTray, row pinRow) {
	l := e.wiring.layout
	origin, ok := e.UI.Bounds(e.canvasRoot)
	if l == nil || !ok || row.pin.bound == "" {
		return
	}
	zoom := e.canvas.Viewport().Zoom
	for i := range l.wires {
		w := &l.wires[i]
		if w.component() != row.pin.component {
			continue
		}
		for _, link := range w.links {
			if link.entry != row.pin.name || (link.kind == wireExec) != row.pin.exec {
				continue
			}
			end := wirePoints(w.points[1:2], origin, zoom)[0]
			if end[0] <= row.x+12 {
				return
			}
			stop := flow.XYPosition{X: min(end[0], row.x+56), Y: end[1]}
			curve := flow.GetBezierPath(flow.BezierPathParams{SourceX: row.x + 5, SourceY: row.y, SourcePosition: flow.PositionRight, TargetX: stop.X, TargetY: stop.Y, TargetPosition: flow.PositionLeft})
			points := make([][2]float64, len(curve.Points))
			for j, p := range curve.Points {
				points[j] = [2]float64{p.X, p.Y}
			}
			e.strokeWire(r, points, link.kind, 1.5, e.wireInk(link.kind, link.value, link.problem), 1)
			return
		}
	}
}

// paintDragWire is the wire on the pointer, and what it would do there.
func (e *Editor) paintDragWire(r *fluidui.Renderer, d *wireDrag) {
	ink := e.pinInk(d.from)
	refused := d.note != "" && d.target != nil
	if refused {
		ink = e.Theme.Destructive
	}
	side, end := flow.PositionRight, flow.PositionLeft
	if d.from.component == "" {
		side, end = flow.PositionLeft, flow.PositionRight
	}
	curve := flow.GetBezierPath(flow.BezierPathParams{SourceX: d.sx, SourceY: d.sy, SourcePosition: side, TargetX: d.x, TargetY: d.y, TargetPosition: end})
	points := make([][2]float64, len(curve.Points))
	for i, p := range curve.Points {
		points[i] = [2]float64{p.X, p.Y}
	}
	r.Stroke(points, 4, fade(e.Theme.Background, .6))
	r.Stroke(points, 2, ink)
	r.Fill(fluidui.Rect{X: d.x - 4, Y: d.y - 4, W: 8, H: 8}, 4, ink)
	text := d.note
	switch {
	case text != "":
	case d.target != nil:
		text = "Connect to " + d.target.label()
	case d.from.component != "":
		text = "Drop for a list of what fits"
	}
	if text == "" {
		return
	}
	shows := e.canvasShows()
	width := measured(r, text, 11, 500) + 16
	chip := fluidui.Rect{X: max(shows.X+4, min(d.x+12, shows.X+shows.W-width-4)), Y: max(shows.Y+4, d.y-30), W: width, H: 22}
	r.Fill(chip, 5, e.Theme.Card)
	border := e.Theme.Border
	if d.note != "" {
		border = e.Theme.Destructive
	}
	r.Border(chip, 5, 1, border)
	r.Text(chip, text, 11, 500, e.Theme.Foreground, true)
}
