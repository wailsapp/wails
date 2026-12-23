package constructor

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	wiringLines = "editor:wiring"      // the wires and nodes, under the frame's controls
	wiringPins  = "editor:wiring-pins" // the pins, over the design's hits
	// wiringPinsOrder paints the pins after everything else on the design.
	wiringPinsOrder = 1000
	wiringToggle    = "editor:wiring-toggle"
	wiringToggleW   = 122.
	wiringRest      = 180 * time.Millisecond // how long the pointer rests on a component to bring out its pins
	wireDragStart   = 4.                     // how far a press moves to be a drag
)

// wiringState is the graph as the canvas has it. None of it is kept with the design: it
// is worked out from the document, and goes when the graph is off.
type wiringState struct {
	layout    *wiringLayout
	links     []wireLink
	linksOf   wiringSource
	signature []float64
	size      fluidui.Rect
	lines     fluidui.CustomElementContext
	pins      fluidui.CustomElementContext
	hover     wiringHit
	inspected map[string]int // the wire a node's clicks last went to, by node
	restOn    string         // the component under the pointer
	restSince time.Time
	tray      string // the component the rest has brought pins out on
	inTray    bool   // the pointer is on the pins
	open      string // the component whose pins the pointer has brought out of their mark
	markOn    string // the component whose mark the pointer is on, which lights up: a click opens it
	saved     string // what the status bar said before a hover took it
	hinted    bool
	press     *pinPress
	drag      *wireDrag
}

// wiringSource is what the links were read from.
type wiringSource struct {
	revision uint64
	window   string
	path     string
	manifest *ViewManifest
}

// wiringOn says whether the project has the graph showing. It is on until turned off.
func (e *Editor) wiringOn() bool { return !e.wiringOff[e.frameKey()] }

func (e *Editor) wiringActive() bool {
	return e.wiringOn() && !e.Preview && e.stage == stageDesign && e.canvasRoot != ""
}

// setWiring is the toggle. It is a designer's setting, kept with the frame's and never
// with the design.
func (e *Editor) setWiring(on bool) {
	if on {
		delete(e.wiringOff, e.frameKey())
	} else {
		if e.wiringOff == nil {
			e.wiringOff = map[string]bool{}
		}
		e.wiringOff[e.frameKey()] = true
	}
	e.keepStages()
	e.syncFrameControls()
	e.sceneDirty, e.geometryDirty = true, true
}

// mountWiring adds what stays on the canvas: the lines, between the design and the
// frame's controls. It is hidden when off, when it is neither laid out nor painted.
func (e *Editor) mountWiring(host string) error {
	e.wiring.hover = noWiringHit
	element := fluidui.NewCustomElement(&wiringLinesElement{e}, fluidui.CustomElementOptions{}).ID(wiringLines)
	element.Widget.Parent = host
	element.Widget.Hidden = true
	element.Widget.PresentationBounds = func() fluidui.Rect { return e.wiring.size }
	element.Widget.HitTest = e.wiringLinesHit
	if err := e.UI.AddTree(element); err != nil {
		return err
	}
	e.widgets[wiringLines] = element.Widget
	return nil
}

// wiringLinks reads what the design wires up.
func (e *Editor) wiringLinks() []wireLink {
	var links []wireLink
	views := e.viewNames()
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		var issues []bindingIssue
		if e.manifest != nil {
			issues = bindingIssues(n, e.manifest, views, e.rowList(n.ID) != nil || n.Type == "list")
		}
		problem := func(field, name string) string {
			if i := slices.IndexFunc(issues, func(issue bindingIssue) bool { return issue.Field == field && issue.Name == name }); i >= 0 {
				return issues[i].Message
			}
			return ""
		}
		events, _ := n.Events()
		for _, name := range sortedKeys(events) {
			if events[name] != "" {
				links = append(links, wireLink{component: n.ID, entry: name, kind: wireExec, target: events[name], problem: problem("events", name)})
			}
		}
		links = append(links, e.rowLinks(n)...)
		bindings, _ := n.Bindings()
		for _, name := range sortedKeys(bindings) {
			binding := bindings[name]
			if binding.Source == "" {
				continue
			}
			link := wireLink{component: n.ID, entry: name, kind: wireRead, target: binding.Source, value: bindingKind(n, name), problem: problem("bindings", name)}
			if binding.Mode == viewdoc.BindingTwoWay {
				link.kind = wireBoth
			}
			if e.manifest != nil {
				if property, ok := e.manifest.property(binding.Source); ok {
					link.value = property.Type
				}
			}
			links = append(links, link)
		}
		return true
	})
	return links
}

// rowLinks are the fields of its row that a component in a row template shows: in
// its text, its variant or its style. Each reads the list's rows.
func (e *Editor) rowLinks(n *viewdoc.Node) []wireLink {
	list := e.rowList(n.ID)
	if list == nil {
		return nil
	}
	bindings, _ := list.Bindings()
	rows := bindings["rows"].Source
	if rows == "" {
		return nil
	}
	_, fields := e.rowFields(list)
	var links []wireLink
	used := viewdoc.RowFieldsOf(n)
	for _, entry := range sortedKeys(used) {
		for _, field := range used[entry] {
			link := wireLink{component: n.ID, entry: entry, kind: wireRead, target: rows + "." + field, row: true}
			if i := slices.IndexFunc(fields, func(f ViewField) bool { return strings.EqualFold(f.Name, field) }); i >= 0 {
				link.value = fields[i].Type
			} else if fields != nil {
				link.problem = fmt.Sprintf("A row of %q has no field %q", rows, field)
			}
			links = append(links, link)
		}
	}
	return links
}

func bindingKind(n *viewdoc.Node, name string) string {
	for _, target := range viewdoc.BindingTargetsFor(n.Type) {
		if target.Name == name {
			return target.Kind
		}
	}
	return ""
}

// hiddenBy is what holds a component out of sight in another tab, slide or page, if anything.
func (e *Editor) hiddenBy(id string) string {
	holder := ""
	for at := id; ; {
		parent := e.Document.Parent(at)
		if parent == nil {
			return holder
		}
		if parent.Type == "tabs" || parent.Type == "carousel" || parent.Type == viewdoc.PagesType {
			panes := viewdoc.Panes(parent)
			if active := viewdoc.ActivePane(parent, viewdoc.NodeProps(parent), e.designPanes); slices.Contains(panes, e.Document.Node(at)) && (active < 0 || active >= len(panes) || panes[active].ID != at) {
				holder = parent.ID
			}
		}
		at = parent.ID
	}
}

// wireSourceOf finds where a component is, in the design's pixels. One that does not show
// is held by whatever does, so the graph says the same however the tabs are set.
func (e *Editor) wireSourceOf(id string, page, window fluidui.Rect, zoom float64) (wireSource, bool) {
	root := e.Document.CurrentWindow().Root.ID
	source := wireSource{root: id == root}
	at := id
	if holder := e.hiddenBy(id); holder != "" {
		at, source.hidden = holder, true
	}
	for at != root {
		b, ok := e.UI.Bounds(viewdoc.WidgetID(at))
		// A field with a label is the label and its control. A wire leaves level with the
		// middle of the control, as it does from a control with no label, and from the
		// field's edge, past a label beside the control.
		if control, labelled := e.UI.Bounds(viewdoc.WidgetID(at) + "::control"); ok && labelled && control.H > 0 {
			b.Y, b.H = control.Y, control.H
		}
		if ok {
			// Scrolled out of sight leaves no height. No width is only a component with
			// nothing to measure yet, which still has a place.
			if shown := e.clippedBounds(at, b); shown.H > 0 {
				source.box = fluidui.Rect{X: (shown.X - page.X) / zoom, Y: (shown.Y - page.Y) / zoom, W: shown.W / zoom, H: shown.H / zoom}
				return source, true
			}
		}
		parent := e.Document.Parent(at)
		if parent == nil {
			return wireSource{}, false
		}
		at, source.hidden = parent.ID, true
	}
	source.box = window
	return source, true
}

// wireMeasure sizes text as a node or label will draw it. Without a measurer it is
// what a mono font of this size comes to.
func (e *Editor) wireMeasure(size float64, weight int, family fluidui.FontFamily) func(string) float64 {
	return func(text string) float64 {
		if e.UI.MeasureWidget != nil {
			width, _ := e.UI.MeasureWidget(&fluidui.Widget{Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, FontFamily: family})
			return width
		}
		return float64(len(text)) * size * .6
	}
}

// syncWiring follows the design. It runs for every frame and every move of the canvas,
// so it does nothing at all when off, and only lays out when a component has moved
// in the design's own pixels. A pan or a zoom leaves all of that as it is.
func (e *Editor) syncWiring() {
	w := e.widgets[wiringLines]
	if w == nil {
		return
	}
	if !e.wiringActive() {
		if !w.Hidden {
			e.clearWiring(w)
		}
		return
	}
	w.Hidden = false
	page, ok := e.UI.Bounds(e.canvasRoot)
	zoom := e.canvas.Viewport().Zoom
	if !ok || zoom <= 0 {
		return
	}
	from := wiringSource{e.Document.Revision, e.Document.WindowID, e.Path, e.manifest}
	if from != e.wiring.linksOf {
		e.wiring.linksOf, e.wiring.links = from, e.wiringLinks()
		e.wiring.signature = nil
	}
	width, height := e.canvasPage()
	window := e.canvasFrame().Around(fluidui.Rect{W: float64(width), H: float64(height)}, 1)
	sources := make(map[string]wireSource, len(e.wiring.links))
	signature := make([]float64, 0, 5*len(e.wiring.links)+4)
	signature = append(signature, window.X, window.Y, window.W, window.H)
	for _, link := range e.wiring.links {
		if _, done := sources[link.component]; done {
			continue
		}
		if source, ok := e.wireSourceOf(link.component, page, window, zoom); ok {
			sources[link.component] = source
			hidden := 0.
			if source.hidden {
				hidden = 1
			}
			signature = append(signature, wireRound(source.box.X), wireRound(source.box.Y), wireRound(source.box.W), wireRound(source.box.H), hidden)
		}
	}
	if e.wiring.layout != nil && slices.Equal(signature, e.wiring.signature) {
		return
	}
	e.wiring.signature = signature
	e.wiring.layout = layoutWiring(window, sources, e.wiring.links, e.wireMeasure(wireNodeText, 500, fluidui.MonospaceFont), e.wireMeasure(wireLabelText, 600, fluidui.SansFont))
	e.wiring.hover = noWiringHit
	// The graph a page opens with is part of what has to be seen; one drawn later
	// leaves the zoom where the person has it.
	if e.canvasFitWiring && e.canvasFitted && !e.canvasFitting {
		e.canvasFitWiring = false
		if e.wiring.layout.reach != (fluidui.Rect{}) {
			e.fitCanvas()
		}
	}
}

func (e *Editor) clearWiring(w *fluidui.Widget) {
	w.Hidden = true
	e.wiring.layout, e.wiring.links, e.wiring.signature = nil, nil, nil
	e.wiring.linksOf = wiringSource{}
	e.wiring.hover, e.wiring.tray, e.wiring.restOn = noWiringHit, "", ""
	e.wiring.drag, e.wiring.press = nil, nil
	e.showWiringHint("")
	e.canvasFitWiring = false // the page opened with no graph to fit
}

// wireRound keeps a component shifting by a fraction of a pixel from laying it all out
// again, as it can as the canvas's transform comes back through the screen.
func wireRound(value float64) float64 { return float64(int64(value*2+.5)) / 2 }

// tickWiring brings a component's pins out once the pointer has rested on it. It reports
// whether that changes the picture. Pins that came out as it passed would flicker
// across a whole design on the way to anywhere.
func (e *Editor) tickWiring(now time.Time) bool {
	if e.UI.Hovered() != wiringPins && e.wiring.drag == nil && e.wiring.press == nil && e.wiring.open+e.wiring.markOn != "" {
		// The pointer has left the pins, which go back into their mark.
		was := e.wiring.open
		e.wiring.open, e.wiring.markOn = "", ""
		return was != ""
	}
	if e.wiring.layout == nil || e.wiring.inTray || e.wiring.drag != nil {
		return false
	}
	on := hoveredComponent(e.UI.Hovered())
	if on == e.Document.CurrentWindow().Root.ID {
		on = "" // what is under everything is no reason to bring anything out
	}
	changed := false
	if on != e.wiring.restOn {
		e.wiring.restOn, e.wiring.restSince, e.wiring.tray = on, now, ""
		changed = true
	}
	if on != "" && e.wiring.tray != on && now.Sub(e.wiring.restSince) >= wiringRest {
		e.wiring.tray = on
		changed = true
	}
	return changed
}

// wiringWait is how long the rest has to go, for NextTick.
func (e *Editor) wiringWait(now time.Time) (time.Duration, bool) {
	if e.wiring.layout == nil || e.wiring.restOn == "" || e.wiring.tray == e.wiring.restOn {
		return 0, false
	}
	return max(wiringRest-now.Sub(e.wiring.restSince), time.Millisecond), true
}

func hoveredComponent(id string) string {
	name, ok := cutHitID(id)
	if !ok {
		return ""
	}
	return name
}

// wiringLinesHit is where the lines take the pointer: a node, or a wire, beside the window.
func (e *Editor) wiringLinesHit(x, y float64) bool {
	return e.wiringHitAt(x, y) != noWiringHit
}

func (e *Editor) wiringHitAt(x, y float64) wiringHit {
	l := e.wiring.layout
	page, ok := e.UI.Bounds(e.canvasRoot)
	view, shown := e.UI.Bounds(canvasScroll)
	if l == nil || !ok || !shown {
		return noWiringHit
	}
	zoom := e.canvas.Viewport().Zoom
	return l.hit((view.X+x-page.X)/zoom, (view.Y+y-page.Y)/zoom, 6/zoom, windowEdgeOut/zoom)
}

// setWiringHover says what the pointer is on, in the status bar too, which is the room
// there is for what a click would do.
func (e *Editor) setWiringHover(hit wiringHit) bool {
	if hit == e.wiring.hover {
		return false
	}
	e.wiring.hover = hit
	e.showWiringHint(e.wiringHint(hit))
	return true
}

func (e *Editor) showWiringHint(hint string) {
	if hint == "" {
		if e.wiring.hinted {
			e.Status, e.wiring.hinted = e.wiring.saved, false
		}
		return
	}
	if !e.wiring.hinted {
		e.wiring.saved, e.wiring.hinted = e.Status, true
	}
	e.Status = hint
}

func (e *Editor) wiringHint(hit wiringHit) string {
	l := e.wiring.layout
	switch {
	case l == nil:
		return ""
	case hit.node >= 0:
		node := l.nodes[hit.node]
		switch {
		case node.problem != "":
			return node.problem
		case node.kind == goAction && e.goCode():
			return fmt.Sprintf("%s · %s · Click to open its code", node.name, wiredBy(len(node.wires)))
		}
		return fmt.Sprintf("%s · %s · Click to go to its binding", node.name, wiredBy(len(node.wires)))
	case hit.wire >= 0:
		wire := l.wires[hit.wire]
		text := fmt.Sprintf("%s to %s · Click to select · Alt-click to remove", wire.text, l.nodes[wire.node].name)
		if wire.links[0].problem != "" {
			return wire.links[0].problem + " · Alt-click to remove"
		}
		return text
	}
	return ""
}

func wiredBy(count int) string {
	if count == 1 {
		return "1 connection"
	}
	return fmt.Sprintf("%d connections", count)
}

// wiringClick is a click on the lines.
func (e *Editor) wiringClick(hit wiringHit, mods fluidui.Modifiers) {
	l := e.wiring.layout
	switch {
	case l == nil:
	case hit.wire >= 0:
		wire := l.wires[hit.wire]
		if mods.Alt {
			e.cutWire(wire.links)
			return
		}
		e.selectNode(wire.component())
	case hit.node >= 0:
		node := l.nodes[hit.node]
		if node.kind == goAction && node.problem == "" && e.goCode() {
			e.openCode(node.name)
			return
		}
		e.inspectNodeWire(node)
	}
}

// inspectNodeWire goes to a node's binding in the Inspector, and to the next of them on
// the next click.
func (e *Editor) inspectNodeWire(node wireNode) {
	if e.wiring.inspected == nil {
		e.wiring.inspected = map[string]int{}
	}
	wire := e.wiring.layout.wires[node.wires[e.wiring.inspected[node.key]%len(node.wires)]]
	e.wiring.inspected[node.key]++
	e.inspectBinding(wire.links[0])
}

// inspectBinding selects a component and puts the Inspector on an entry.
func (e *Editor) inspectBinding(link wireLink) {
	e.selectNode(link.component)
	e.inspectorTab = "Properties"
	e.inspectorFocus = "inspector:binding:" + link.entry
	switch {
	case link.kind == wireExec:
		e.inspectorFocus = "inspector:event:" + link.entry
	case link.row && slices.Contains(rowLookTargets(e.nodeType(link.component)), link.entry):
		e.inspectorFocus = "inspector:rowlook:" + link.entry
	case link.row:
		e.inspectorFocus = "inspector:rowfield"
	}
	e.inspectorDirty = true
}

// nodeType is the type of a component of the design, if it is there.
func (e *Editor) nodeType(id string) string {
	if node := e.Document.Node(id); node != nil {
		return node.Type
	}
	return ""
}

// cutWire removes entries as the Inspector does, each an edit that can be undone.
func (e *Editor) cutWire(links []wireLink) {
	for _, link := range links {
		if e.Document.IsLocked(link.component) {
			e.Status = "That component is locked. Unlock it in the Inspector"
			return
		}
		switch {
		case link.row && slices.Contains(rowLookTargets(e.nodeType(link.component)), link.entry):
			e.setRowLook(link.component, link.entry, "")
		case link.row:
			e.Status = "A row's text comes from its fields: change it in the Inspector"
			return
		case link.kind == wireExec:
			e.report(e.Document.SetEvent(link.component, link.entry, ""))
		default:
			e.report(e.applyBinding(link.component, link.entry, "", ""))
		}
	}
	e.inspectorDirty = true
	e.setWiringHover(noWiringHit)
	e.Status = "Removed " + routeText(links)
}

// componentPins lists what a component can wire: just what the Inspector and its menu
// offer it, so a pin is never there for something they would refuse.
func (e *Editor) componentPins(id string) []wirePin {
	node := e.Document.Node(id)
	if node == nil || e.manifest == nil && !e.goCode() {
		return nil
	}
	var pins []wirePin
	events, _ := node.Events()
	seen := map[string]bool{}
	for _, event := range viewdoc.EventTargetsFor(node.Type) {
		if !seen[event.Name] {
			seen[event.Name] = true
			pins = append(pins, wirePin{component: id, name: event.Name, exec: true, bound: events[event.Name]})
		}
	}
	clear(seen)
	bindings, _ := node.Bindings()
	for _, target := range e.inspectorTargets(node) {
		if !seen[target.Name] && e.offersStructs(node, target, bindings) {
			seen[target.Name] = true
			pins = append(pins, wirePin{component: id, name: target.Name, value: target.Kind, twoWay: target.TwoWay, bound: bindings[target.Name].Source})
		}
	}
	return pins
}

// goPin is the end of a wire on a node.
func goPin(node wireNode) wirePin {
	return wirePin{name: node.name, exec: node.kind != goState, value: node.value, view: node.kind == goView}
}

// pinRefused says why these two cannot join in this project, or nothing if they can.
func (e *Editor) pinRefused(a, b wirePin) string {
	if refusal := pinsRefuse(a, b); refusal != "" {
		return refusal
	}
	pin, target := a, b
	if pin.component == "" {
		pin, target = b, a
	}
	node := e.Document.Node(pin.component)
	if node == nil {
		return "That component has gone"
	}
	if e.Document.IsLocked(pin.component) {
		return fmt.Sprintf("%s is locked. Unlock it in the Inspector", nodeLabel(node))
	}
	if pin.exec {
		names := e.actionsFor(pin.component)
		if pin.name == "click" {
			names = append(names, e.viewActions()...)
		}
		if !slices.Contains(names, target.name) {
			if e.manifest != nil && e.manifest.ActionArgs[target.name] != "" {
				return fmt.Sprintf("%s takes a %s, and only a row of a list gives it one", target.name, e.manifest.ActionArgs[target.name])
			}
			return fmt.Sprintf("%s is not in %s", target.name, viewdoc.ViewManifestFile)
		}
		return ""
	}
	targets := e.inspectorTargets(node)
	i := slices.IndexFunc(targets, func(t viewdoc.BindingTarget) bool { return t.Name == pin.name })
	if i < 0 {
		return fmt.Sprintf("%s cannot bind %s", nodeLabel(node), pin.name)
	}
	if !slices.Contains(e.propertiesFor(pin.component, targets[i]), target.name) {
		if pin.name == "selected" {
			return fmt.Sprintf("%s is not what this list's rows are made of", target.name)
		}
		return fmt.Sprintf("%s does not fit %s", target.name, pin.name)
	}
	return ""
}

// joinPins makes a wire: the same edit the Inspector's dropdown makes, undone the same
// way, and shown there at once. A pin holds one wire, so this replaces what it had.
func (e *Editor) joinPins(a, b wirePin) {
	if refusal := e.pinRefused(a, b); refusal != "" {
		e.Status = refusal
		return
	}
	pin, target := a, b
	if pin.component == "" {
		pin, target = b, a
	}
	if pin.bound == target.name {
		return
	}
	if pin.exec {
		if err := e.Document.SetEvent(pin.component, pin.name, target.name); err != nil {
			e.report(err)
			return
		}
		e.Status = fmt.Sprintf("%s runs %s", pin.label(), target.name)
	} else {
		node := e.Document.Node(pin.component)
		bindings, _ := node.Bindings()
		targets := e.inspectorTargets(node)
		i := slices.IndexFunc(targets, func(t viewdoc.BindingTarget) bool { return t.Name == pin.name })
		if err := e.applyBinding(pin.component, pin.name, target.name, nextBindingMode(targets[i], bindings[pin.name])); err != nil {
			e.report(err)
			return
		}
		e.Status = fmt.Sprintf("%s is bound to %s", pin.name, target.name)
	}
	e.inspectorDirty = true
}

// wireSelectionFocus is what is in focus: the selection's wires, and what the pointer is on.
func (e *Editor) wiringFocus() ([]bool, []bool, bool) {
	l := e.wiring.layout
	wires, nodes := make([]bool, len(l.wires)), make([]bool, len(l.nodes))
	selected := e.Document.SelectedIDs()
	page := e.Document.CurrentWindow().Root.ID
	any := false
	mark := func(i int) { wires[i], nodes[l.wires[i].node], any = true, true, true }
	for i := range l.wires {
		component := l.wires[i].component()
		switch {
		case component == page && slices.Contains(selected, page), component == e.wiring.restOn:
			// The page is selected whenever nothing else is, and the pointer crosses
			// components on its way anywhere. Neither is a reason to quieten the rest.
			wires[i], nodes[l.wires[i].node] = true, true
		case slices.Contains(selected, component):
			mark(i)
		}
	}
	if e.wiring.hover.wire >= 0 && e.wiring.hover.wire < len(l.wires) {
		mark(e.wiring.hover.wire)
	}
	if e.wiring.hover.node >= 0 && e.wiring.hover.node < len(l.nodes) {
		nodes[e.wiring.hover.node], any = true, true
		for _, i := range l.nodes[e.wiring.hover.node].wires {
			mark(i)
		}
	}
	return wires, nodes, any
}

// wiringReach is the graph beside the window, for fitting the canvas to.
func (e *Editor) wiringReach(outer flow.Rect) flow.Rect {
	if e.Preview || e.wiring.layout == nil || len(e.wiring.layout.nodes) == 0 {
		return outer
	}
	reach := e.wiring.layout.reach
	return outer.Union(flow.Rect{X: reach.X, Y: reach.Y, Width: reach.W, Height: reach.H})
}
