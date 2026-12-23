package constructor

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// The canvas's graph shows how a design is wired to Go, as a Blueprint shows how a
// graph is wired: typed pins, and curved wires between them. It only ever joins a
// component to an action or a property. What happens next is Go's, so it has no logic of
// its own, and it keeps nothing: every wire is an entry in a node's events or bindings.
//
// This file works in the design's own pixels with the window at its place on the canvas,
// and knows nothing of the screen, so it can be tested as arithmetic.

// wireKind is what a wire carries.
type wireKind int

const (
	wireExec wireKind = iota // an event, running an action
	wireRead                 // one-way: Go's value reaches the component
	wireBoth                 // two-way: the component writes it back too
)

// goKind is what a node beside the window stands for.
type goKind int

const (
	goAction goKind = iota
	goState
	goView // open:settings, which needs no Go
)

// wireLink is one entry of a node's events or bindings.
type wireLink struct {
	component string
	entry     string // the event, or the property it binds
	kind      wireKind
	target    string // the action or property it names
	value     string // the kind of value, for a binding
	problem   string // why the running application would reject it
	// row marks a field of a list's row that a component in its row template shows,
	// as {row.status} in a badge's text or variant. Its target is the rows and the
	// field, as notes.list.title.
	row bool
}

func (l wireLink) goKind() goKind {
	if l.kind != wireExec {
		return goState
	}
	if _, opens := viewdoc.OpenedView(l.target); opens {
		return goView
	}
	return goAction
}

func (l wireLink) nodeKey() string { return fmt.Sprintf("%d:%s", l.goKind(), l.target) }

// wireLabel is what a wire says: OnClick for an event, the property's own name for data.
func wireLabel(link wireLink) string {
	if link.kind == wireExec {
		return eventPinLabel(link.entry)
	}
	return link.entry
}

func eventPinLabel(event string) string { return "On" + capitalized(event) }

// wireSource is a component as the layout sees it. box is the part of it that shows, and
// hidden means it does not show at all, as in another tab, so box is what holds it.
type wireSource struct {
	box    fluidui.Rect
	hidden bool
	root   bool
}

// wireNode is a name beside the window, which any number of wires share.
type wireNode struct {
	key, name string
	kind      goKind
	value     string
	problem   string
	box       fluidui.Rect
	wires     []int
}

// pin is where its wires arrive.
func (n wireNode) pin() flow.XYPosition {
	return flow.XYPosition{X: n.box.X, Y: n.box.Y + n.box.H/2}
}

// wireRoute is one line, from a component's edge to a node. It carries every entry that
// goes the same way, so OnClick and OnSubmit to one action are one line with both names.
type wireRoute struct {
	links  []wireLink
	node   int
	lane   float64
	points []flow.XYPosition // the first segment is what is inside the window
	label  fluidui.Rect
	text   string
	fits   bool // the label has room when there is no reason to force it
	hidden bool
	root   bool
}

func (w wireRoute) kind() wireKind    { return w.links[0].kind }
func (w wireRoute) component() string { return w.links[0].component }

// wiringLayout is the graph, laid out.
type wiringLayout struct {
	window fluidui.Rect
	nodes  []wireNode // top to bottom
	wires  []wireRoute
	reach  fluidui.Rect // the graph beside the window, for fitting it to the canvas
}

const (
	wireLaneGap   = 16. // what wires leaving a component's edge would like between them
	wireLaneInset = 3.  // how close to a component's top and bottom one can leave
	wireLaneLeast = 3.  // what they keep however tight it gets
	wireLabelGap  = 10.
	wireLabelH    = 15.
	wireLabelPad  = 6.
	wireLabelMax  = 104.
	wireNodeH     = 26.
	wireNodeGap   = 8.
	wireNodeMin   = 96.
	wireNodeMax   = 190.
	wireNodePad   = 40. // what a node has besides its name: its icon, pin and insets
	wireMargin    = 16.
	wireRootLane  = 22. // from the top of a page, whose middle is nothing in particular
)

// wireCurveRun is the room the curves have, which grows with what crosses it.
func wireCurveRun(nodes int) float64 { return min(140, max(64, 48+float64(nodes)*6)) }

// packColumn places items in their order, as near as it can to where each wants to be,
// with at least pitch between them. Items that crowd each other settle around the
// middle of what they want, rather than all being pushed the same way.
func packColumn(want []float64, pitch float64) []float64 {
	type block struct {
		sum   float64
		count int
	}
	blocks := make([]block, 0, len(want))
	for i, y := range want {
		blocks = append(blocks, block{y - float64(i)*pitch, 1})
		for n := len(blocks); n > 1 && blocks[n-2].sum/float64(blocks[n-2].count) > blocks[n-1].sum/float64(blocks[n-1].count); n = len(blocks) {
			blocks[n-2].sum += blocks[n-1].sum
			blocks[n-2].count += blocks[n-1].count
			blocks = blocks[:n-1]
		}
	}
	placed := make([]float64, 0, len(want))
	for _, b := range blocks {
		for range b.count {
			placed = append(placed, b.sum/float64(b.count)+float64(len(placed))*pitch)
		}
	}
	return placed
}

// layoutWiring lays the graph out beside window. measure gives a name's width in a
// node's text and label says the same of a wire's.
func layoutWiring(window fluidui.Rect, sources map[string]wireSource, links []wireLink, measure, label func(string) float64) *wiringLayout {
	l := &wiringLayout{window: window}
	byRoute, byNode := map[string]int{}, map[string]int{}
	for _, link := range links {
		source, ok := sources[link.component]
		if !ok {
			continue
		}
		n, known := byNode[link.nodeKey()]
		if !known {
			n = len(l.nodes)
			byNode[link.nodeKey()] = n
			l.nodes = append(l.nodes, wireNode{key: link.nodeKey(), name: link.target, kind: link.goKind(), value: link.value})
		}
		if l.nodes[n].problem == "" {
			l.nodes[n].problem = link.problem
		}
		route := fmt.Sprintf("%s\x00%d", link.component, n) + fmt.Sprint(link.kind)
		if i, ok := byRoute[route]; ok {
			l.wires[i].links = append(l.wires[i].links, link)
			continue
		}
		byRoute[route] = len(l.wires)
		l.nodes[n].wires = append(l.nodes[n].wires, len(l.wires))
		l.wires = append(l.wires, wireRoute{links: []wireLink{link}, node: n, hidden: source.hidden, root: source.root})
	}
	if len(l.wires) == 0 {
		return l
	}
	wanted := func(w *wireRoute) float64 {
		source := sources[w.component()]
		if source.root {
			return source.box.Y + wireRootLane
		}
		return source.box.Y + source.box.H/2
	}
	for i := range l.wires {
		l.wires[i].lane = wanted(&l.wires[i])
	}
	order := l.orderNodes()
	rank := make([]int, len(l.nodes))
	for at, n := range order {
		rank[n] = at
	}

	// Lanes: wires leaving at the same height spread out, in the order of their nodes,
	// and stay on their components.
	sorted := make([]int, len(l.wires))
	for i := range sorted {
		sorted[i] = i
	}
	slices.SortStableFunc(sorted, func(a, b int) int {
		return cmp.Or(cmp.Compare(l.wires[a].lane, l.wires[b].lane), cmp.Compare(rank[l.wires[a].node], rank[l.wires[b].node]), cmp.Compare(l.wires[a].component(), l.wires[b].component()))
	})
	want := make([]float64, len(sorted))
	for at, i := range sorted {
		want[at] = l.wires[i].lane
	}
	for at, y := range packColumn(want, wireLaneGap) {
		i := sorted[at]
		box := sources[l.wires[i].component()].box
		if !l.wires[i].root {
			y = max(box.Y+min(wireLaneInset, box.H/2), min(box.Y+box.H-min(wireLaneInset, box.H/2), y))
		}
		if at > 0 {
			y = max(y, l.wires[sorted[at-1]].lane+wireLaneLeast)
		}
		l.wires[i].lane = y
	}

	// Nodes: a tidy column, each as near as it can be to what it serves.
	width := wireNodeMin
	labelZone := 0.
	for i := range l.wires {
		w := &l.wires[i]
		w.text = routeText(w.links)
		labelZone = max(labelZone, min(wireLabelMax, label(w.text)+2*wireLabelPad))
	}
	sized := make([]wireNode, len(l.nodes))
	want = make([]float64, len(order))
	for at, n := range order {
		sum := 0.
		for _, w := range l.nodes[n].wires {
			sum += l.wires[w].lane
		}
		want[at] = sum / float64(len(l.nodes[n].wires))
		width = min(wireNodeMax, max(width, measure(l.nodes[n].name)+wireNodePad))
	}
	x := window.X + window.W + wireLabelGap + labelZone + 6
	nodeX := x + wireCurveRun(len(order))
	remap := make([]int, len(l.nodes))
	for at, y := range packColumn(want, wireNodeH+wireNodeGap) {
		n := l.nodes[order[at]]
		n.box = fluidui.Rect{X: nodeX, Y: y - wireNodeH/2, W: width, H: wireNodeH}
		sized[at] = n
		remap[order[at]] = at
	}
	l.nodes = sized

	// Wires: straight out of the window, where they keep the labels in a column, then a
	// curve to the node.
	for i := range l.wires {
		w := &l.wires[i]
		w.node = remap[w.node]
		source := sources[w.component()]
		node := l.nodes[w.node]
		start := flow.XYPosition{X: source.box.X + source.box.W, Y: w.lane}
		edge := flow.XYPosition{X: window.X + window.W, Y: w.lane}
		if start.X > edge.X {
			start.X = edge.X
		}
		pin := node.pin()
		curve := flow.GetBezierPath(flow.BezierPathParams{SourceX: x, SourceY: w.lane, SourcePosition: flow.PositionRight, TargetX: pin.X, TargetY: pin.Y, TargetPosition: flow.PositionLeft})
		w.points = append([]flow.XYPosition{start, edge}, curve.Points...)
		w.label = fluidui.Rect{X: edge.X + wireLabelGap, Y: w.lane - wireLabelH/2, W: min(wireLabelMax, label(w.text)+2*wireLabelPad), H: wireLabelH}
	}

	// A label that would sit on the one above gives way. Forcing one is safe: it is drawn
	// over the others, and only for what is in focus.
	last := math.Inf(-1)
	for _, i := range sorted {
		if w := &l.wires[i]; w.lane-last >= wireLabelH {
			w.fits, last = true, w.lane
		}
	}
	l.reach = fluidui.Rect{X: window.X + window.W, Y: l.nodes[0].box.Y, W: nodeX + width + wireMargin - window.X - window.W}
	l.reach.H = l.nodes[len(l.nodes)-1].box.Y + wireNodeH - l.reach.Y
	return l
}

// routeText names what a wire carries, once each.
func routeText(links []wireLink) string {
	names := make([]string, 0, len(links))
	for _, link := range links {
		if name := wireLabel(link); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

// orderNodes is the column's order, by the height of what each node serves, then with
// neighbours swapped wherever that uncrosses more wires than it crosses.
func (l *wiringLayout) orderNodes() []int {
	order := make([]int, len(l.nodes))
	means := make([]float64, len(l.nodes))
	for n := range l.nodes {
		order[n] = n
		for _, w := range l.nodes[n].wires {
			means[n] += l.wires[w].lane / float64(len(l.nodes[n].wires))
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(means[a], means[b]), cmp.Compare(l.nodes[a].name, l.nodes[b].name))
	})
	crossings := func(upper, lower int) int {
		count := 0
		for _, a := range l.nodes[upper].wires {
			for _, b := range l.nodes[lower].wires {
				if l.wires[a].lane > l.wires[b].lane {
					count++
				}
			}
		}
		return count
	}
	for range 4 {
		swapped := false
		for i := 0; i+1 < len(order); i++ {
			if crossings(order[i], order[i+1]) > crossings(order[i+1], order[i]) {
				order[i], order[i+1] = order[i+1], order[i]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
	return order
}

// crossings counts the pairs of wires that cross on their way to the column.
func (l *wiringLayout) crossings() int {
	count := 0
	for a := range l.wires {
		for b := a + 1; b < len(l.wires); b++ {
			ay, by := l.wires[a].lane, l.wires[b].lane
			an, bn := l.nodes[l.wires[a].node].pin().Y, l.nodes[l.wires[b].node].pin().Y
			if (ay-by)*(an-bn) < 0 {
				count++
			}
		}
	}
	return count
}

// wiringHit is what a point on the graph means: a node, a wire, or neither (-1).
type wiringHit struct{ node, wire int }

var noWiringHit = wiringHit{-1, -1}

// hit finds what is at a point in the design's pixels. Only what is beside the window
// takes the pointer: inside it the design comes first, so a line over a control never
// costs a click on that control. reach is how near a line counts as on it.
func (l *wiringLayout) hit(x, y, reach, edge float64) wiringHit {
	if l == nil || x <= l.window.X+l.window.W+edge {
		return noWiringHit
	}
	for n := range l.nodes {
		if l.nodes[n].box.Contains(x, y) {
			return wiringHit{n, -1}
		}
	}
	best, nearest := noWiringHit, reach
	p := flow.XYPosition{X: x, Y: y}
	for i := range l.wires {
		w := &l.wires[i]
		for s := 2; s < len(w.points); s++ {
			if d := segmentDistance(p, w.points[s-1], w.points[s]); d <= nearest {
				best, nearest = wiringHit{-1, i}, d
			}
		}
		if w.fits && w.label.Contains(x, y) {
			best, nearest = wiringHit{-1, i}, 0
		}
	}
	return best
}

func segmentDistance(p, a, b flow.XYPosition) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := dx*dx + dy*dy
	t := 0.
	if length > 0 {
		t = max(0, min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/length))
	}
	return math.Hypot(p.X-a.X-t*dx, p.Y-a.Y-t*dy)
}

// wiringDetail is how much of the graph a canvas can carry, which depends on how far
// out it is and how many wires there are. What is in focus always shows in full.
type wiringDetail struct {
	line   float64 // how strong a wire is beside the window
	inside float64 // and over the design: as strong, so a wire is one line, on a halo that keeps it off what is under it
	labels float64 // how strong the labels are
	names  nodeNames
}

// nodeNames is how much of a name a node has room for at a zoom.
type nodeNames int

const (
	namesNone  nodeNames = iota // a coloured pip
	namesShort                  // the member: save
	namesFull                   // notes.save
)

// smooth rises from 0 at low to 1 at high, so nothing pops as the canvas zooms.
func smooth(low, high, value float64) float64 {
	t := max(0, min(1, (value-low)/(high-low)))
	return t * t * (3 - 2*t)
}

// wiringDetailFor is the density rule. Quiet is the larger of how far out the canvas is
// and how crowded the graph is. As it rises the labels go first, by the time it is
// halfway, then the lines fade to a hint of the shape, the part over the design fastest.
func wiringDetailFor(zoom float64, wires int) wiringDetail {
	far := 1 - smooth(.3, .7, zoom)
	crowded := smooth(14, 44, float64(wires))
	quiet := max(far, crowded)
	d := wiringDetail{
		line:   .9 - .74*quiet,
		inside: (.9 - .74*quiet) * (1 - smooth(.15, .85, quiet)),
		labels: 1 - smooth(.25, .5, quiet),
		names:  namesFull,
	}
	switch {
	case zoom < .3:
		d.names = namesNone
	case zoom < .65:
		d.names = namesShort
	}
	return d
}

// wirePin is an end a wire can join: on a component, an event or a property; on a node,
// its action or property.
type wirePin struct {
	component string // empty on a node
	name      string
	exec      bool
	value     string // the kind of value, for data
	twoWay    bool
	view      bool // an action that opens a view
	bound     string
}

func (p wirePin) label() string {
	if p.exec && p.component != "" {
		return eventPinLabel(p.name)
	}
	return p.name
}

// valueWord says a kind of value in a sentence.
func valueWord(kind string) string {
	switch kind {
	case viewdoc.KindString:
		return "text"
	case viewdoc.KindBool:
		return "a bool"
	case viewdoc.KindNumber:
		return "a number"
	case viewdoc.KindList:
		return "a list of text"
	}
	return kindLabel(kind)
}

// pinsRefuse says why two pins cannot join, or nothing if they can. Which end a drag
// started from makes no difference. It knows what the pins are: what a particular
// project offers is pinTargetRefused's.
func pinsRefuse(a, b wirePin) string {
	if (a.component == "") == (b.component == "") {
		if a.component == "" {
			return "Both ends are in Go. A wire joins a component to Go"
		}
		return "Both ends are components. A wire joins a component to Go, and Go carries it from there"
	}
	pin, target := a, b
	if pin.component == "" {
		pin, target = b, a
	}
	switch {
	case pin.exec && !target.exec:
		return fmt.Sprintf("%s runs an action, and %s is state", pin.label(), target.name)
	case !pin.exec && target.exec:
		return fmt.Sprintf("%s holds a value, and %s is an action", pin.name, target.name)
	case pin.exec && target.view && pin.name != "click":
		return fmt.Sprintf("Only OnClick can open a view, not %s", pin.label())
	case !pin.exec && !viewdoc.KindFits(pin.value, target.value):
		return fmt.Sprintf("%s needs %s, and %s is %s", pin.name, valueWord(pin.value), target.name, valueWord(target.value))
	}
	return ""
}
