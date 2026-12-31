package fluidui

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func forceGraphTestProps() ForceGraphProps {
	return ForceGraphProps{
		Label: "Dependencies",
		Nodes: []ForceGraphNode{
			{ID: "a", Label: "Alpha", Group: "one"},
			{ID: "b", Label: "Beta", Group: "one"},
			{ID: "c", Label: "Gamma", Group: "two"},
			{ID: "d", Label: "Delta", Group: "two"},
			{ID: "e", Label: "Epsilon", Group: "three"},
		},
		Edges: []ForceGraphEdge{
			{From: "a", To: "b"},
			{From: "b", To: "c"},
			{From: "c", To: "d"},
			{From: "a", To: "e"},
			{From: "e", To: "d", Weight: 2},
		},
		Selected: "a",
	}
}

func TestForceGraphValidation(t *testing.T) {
	base := forceGraphTestProps()
	tests := []struct {
		name   string
		change func(*ForceGraphProps)
	}{
		{"duplicate node", func(p *ForceGraphProps) { p.Nodes[1].ID = p.Nodes[0].ID }},
		{"empty node", func(p *ForceGraphProps) { p.Nodes[0].ID = "" }},
		{"unknown edge", func(p *ForceGraphProps) { p.Edges[0].To = "missing" }},
		{"negative weight", func(p *ForceGraphProps) { p.Edges[0].Weight = -1 }},
		{"nonfinite weight", func(p *ForceGraphProps) { p.Edges[0].Weight = math.NaN() }},
		{"negative radius", func(p *ForceGraphProps) { p.Nodes[0].Radius = -1 }},
		{"invalid zoom", func(p *ForceGraphProps) { p.MinZoom, p.MaxZoom = 4, 1 }},
		{"unknown selection", func(p *ForceGraphProps) { p.Selected = "missing" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			props := base
			props.Nodes = append([]ForceGraphNode(nil), base.Nodes...)
			props.Edges = append([]ForceGraphEdge(nil), base.Edges...)
			test.change(&props)
			if err := NewUI().Add(NewForceGraph("graph", props).Root()); err == nil {
				t.Fatal("invalid force graph accepted")
			}
		})
	}
	if err := NewUI().Add(&Widget{ID: "graph", Kind: ForceGraphKind}); err == nil {
		t.Fatal("nil graph options accepted")
	}
}

func TestForceGraphLayoutIsDeterministicAndStable(t *testing.T) {
	layout := func(props ForceGraphProps) []ForceGraphPosition {
		g := NewForceGraph("graph", props)
		if err := NewUI().Add(g.Root()); err != nil {
			t.Fatal(err)
		}
		return g.Positions()
	}
	first, second := layout(forceGraphTestProps()), layout(forceGraphTestProps())
	reversed := forceGraphTestProps()
	slices.Reverse(reversed.Nodes)
	slices.Reverse(reversed.Edges)
	third := layout(reversed)
	if len(first) != len(forceGraphTestProps().Nodes) || len(second) != len(first) || len(third) != len(first) {
		t.Fatalf("layout sizes: %d %d", len(first), len(second))
	}
	for i := range first {
		if first[i].ID != second[i].ID || first[i].ID != third[i].ID {
			t.Fatalf("layout order differs at %d: %q %q %q", i, first[i].ID, second[i].ID, third[i].ID)
		}
		for _, other := range []ForceGraphPosition{second[i], third[i]} {
			if math.Abs(first[i].X-other.X) > 1e-9 || math.Abs(first[i].Y-other.Y) > 1e-9 {
				t.Fatalf("layout is not deterministic for %s: %+v %+v", first[i].ID, first[i], other)
			}
		}
		if !finite(first[i].X) || !finite(first[i].Y) {
			t.Fatalf("non-finite position for %s: %+v", first[i].ID, first[i])
		}
	}
	for i := range first {
		for j := i + 1; j < len(first); j++ {
			if math.Hypot(first[i].X-first[j].X, first[i].Y-first[j].Y) < .01 {
				t.Fatalf("layout collapsed %s and %s", first[i].ID, first[j].ID)
			}
		}
	}

	g := NewForceGraph("graph", forceGraphTestProps())
	if err := NewUI().Add(g.Root()); err != nil {
		t.Fatal(err)
	}
	before := g.Positions()
	props := forceGraphTestProps()
	if err := g.SetData(props.Nodes, props.Edges); err != nil {
		t.Fatal(err)
	}
	after := g.Positions()
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("identical data moved %s: %+v -> %+v", before[i].ID, before[i], after[i])
		}
	}
}

func TestForceGraphPreMountQueryUsesValidatedDefaults(t *testing.T) {
	props := forceGraphTestProps()
	queried := NewForceGraph("queried", props)
	queried.Positions()
	if err := NewUI().Add(queried.Root()); err != nil {
		t.Fatal(err)
	}

	mounted := NewForceGraph("mounted", props)
	if err := NewUI().Add(mounted.Root()); err != nil {
		t.Fatal(err)
	}
	got, want := queried.Positions(), mounted.Positions()
	if !slices.Equal(got, want) {
		t.Fatalf("pre-mount query changed validated layout:\n got: %+v\nwant: %+v", got, want)
	}
}

func TestForceGraphDataUpdatesRetainSelection(t *testing.T) {
	props := forceGraphTestProps()
	g := NewForceGraph("graph", props)
	if err := NewUI().Add(g.Root()); err != nil {
		t.Fatal(err)
	}
	var selections []string
	props.OnSelect = func(id string) { selections = append(selections, id) }
	g.options.onSelect = props.OnSelect
	g.options.ensureLayout()

	props.Nodes = append(props.Nodes, ForceGraphNode{ID: "f", Label: "Zeta"})
	props.Edges = append(props.Edges, ForceGraphEdge{From: "f", To: "a"})
	if err := g.SetData(props.Nodes, props.Edges); err != nil {
		t.Fatal(err)
	}
	if g.Selected() != "a" {
		t.Fatalf("selection was not retained: %q", g.Selected())
	}
	if state := g.State(); state.Nodes != 6 || state.Edges != 6 {
		t.Fatalf("data update state: %+v", state)
	}
	if positions := g.Positions(); len(positions) != 6 {
		t.Fatalf("positions after update: %d", len(positions))
	}
	if len(selections) != 0 {
		t.Fatalf("SetData invoked user selection callbacks: %v", selections)
	}

	reordered := slices.Clone(props.Nodes)
	slices.Reverse(reordered)
	if err := g.SetData(reordered, props.Edges); err != nil {
		t.Fatal(err)
	}
	if g.Selected() != "a" {
		t.Fatalf("same-size node reorder lost selection: %q", g.Selected())
	}

	kept := []ForceGraphNode{props.Nodes[1], props.Nodes[2]}
	if err := g.SetData(kept, nil); err != nil {
		t.Fatal(err)
	}
	if g.Selected() != "" {
		t.Fatalf("removed node left selection: %q", g.Selected())
	}
	if len(selections) != 0 {
		t.Fatalf("clearing a removed selection invoked callbacks: %v", selections)
	}
	bad := append([]ForceGraphNode(nil), kept...)
	bad = append(bad, ForceGraphNode{ID: "b"})
	if err := g.SetData(bad, nil); err == nil {
		t.Fatal("invalid update accepted")
	}
	if state := g.State(); state.Nodes != 2 {
		t.Fatalf("invalid update changed retained data: %+v", state)
	}
}

func TestForceGraphOptionsDefaultZoom(t *testing.T) {
	options := &ForceGraphOptions{Nodes: forceGraphTestProps().Nodes}
	options.ensureLayout()
	if options.zoom != 1 {
		t.Fatalf("zero-value options zoom = %v, want 1", options.zoom)
	}
}

func TestForceGraphKeyboardPointerAndWheel(t *testing.T) {
	ui := NewUI()
	props := forceGraphTestProps()
	var selected, activated []string
	props.OnSelect = func(id string) { selected = append(selected, id) }
	props.OnActivate = func(id string) { activated = append(activated, id) }
	g := NewForceGraph("graph", props)
	g.Root().Bounds = Rect{W: 400, H: 300}
	if err := ui.Add(g.Root()); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "graph" {
		t.Fatalf("graph is not a tab stop: %q", ui.Focused())
	}
	ui.KeyDown(KeyRight, false)
	if g.Selected() == "" || g.Selected() == "a" || len(selected) != 1 {
		t.Fatalf("arrow selection: %q callbacks=%v", g.Selected(), selected)
	}
	ui.KeyDown(KeyEnter, false)
	if len(activated) != 1 || activated[0] != g.Selected() {
		t.Fatalf("activation: %v", activated)
	}
	ui.KeyDown(KeyEscape, false)
	if g.Selected() != "" {
		t.Fatalf("Escape did not clear selection: %q", g.Selected())
	}

	rect, ok := g.NodeRect("b")
	if !ok {
		t.Fatal("node bounds unavailable")
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	ui.PointerMove(x, y)
	if state := g.State(); state.Hovered != "b" {
		t.Fatalf("hover: %+v", state)
	}
	g.options.dragging, g.options.dragMoved = true, false
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if g.Selected() != "b" {
		t.Fatalf("pointer selection: %q", g.Selected())
	}

	before := g.State()
	ui.PointerDown(2, 2)
	ui.PointerMove(42, 32)
	ui.PointerUp(42, 32)
	after := g.State()
	if after.PanX == before.PanX || after.PanY == before.PanY {
		t.Fatalf("drag did not pan: %+v -> %+v", before, after)
	}
	if after.Selected != "b" {
		t.Fatalf("panning cleared selection: %+v", after)
	}
	ui.PointerDown(3, 3)
	ui.PointerUp(3, 3)
	if g.Selected() != "" {
		t.Fatalf("clicking empty space did not clear selection: %q", g.Selected())
	}

	zoom := g.State().Zoom
	ui.Wheel(200, 150, 0, -80)
	if g.State().Zoom <= zoom {
		t.Fatalf("wheel did not zoom in: %f -> %f", zoom, g.State().Zoom)
	}
	ui.Wheel(200, 150, 0, 800)
	if state := g.State(); state.Zoom < g.options.minZoom()-1e-9 {
		t.Fatalf("zoom escaped its bounds: %+v", state)
	}
}

func TestForceGraphTransformsAndScrollPropagation(t *testing.T) {
	ui := NewUI()
	props := forceGraphTestProps()
	g := NewForceGraph("graph", props)
	g.Root().Bounds = Rect{X: 50, Y: 40, W: 400, H: 300}
	g.Root().Transform = &Transform{X: 60, Y: 30, ScaleX: 1.25, ScaleY: 1.1, OriginX: .5, OriginY: .5}
	if err := ui.Add(g.Root()); err != nil {
		t.Fatal(err)
	}
	ui.Viewport = Rect{W: 700, H: 500}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	box, ok := g.NodeRect("b")
	if !ok {
		t.Fatal("node bounds unavailable")
	}
	x, y := ui.widgetMatrix(g.Root(), nil).point(box.X+box.W/2, box.Y+box.H/2)
	ui.PointerMove(x, y)
	if got := g.State().Hovered; got != "b" {
		t.Fatalf("transformed hover targeted %q, want b", got)
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if got := g.Selected(); got != "b" {
		t.Fatalf("transformed click targeted %q, want b", got)
	}
	blankX, blankY := ui.widgetMatrix(g.Root(), nil).point(g.Root().Bounds.X+8, g.Root().Bounds.Y+8)
	beforePan := g.State()
	ui.PointerDown(blankX, blankY)
	ui.PointerMove(blankX+20, blankY+12)
	ui.PointerUp(blankX+20, blankY+12)
	if got := g.Selected(); got != "b" {
		t.Fatalf("transformed pan cleared selection: %q", got)
	}
	if delta := math.Hypot(g.State().PanX-beforePan.PanX, g.State().PanY-beforePan.PanY); delta < 1 || delta > 50 {
		t.Fatalf("transformed pan jumped by %v pixels", delta)
	}
	before := g.State().Zoom
	ui.Wheel(x, y, 0, -60)
	if g.State().Zoom <= before {
		t.Fatalf("transformed wheel did not zoom: %v -> %v", before, g.State().Zoom)
	}

	g.options.zoom = g.options.maxZoom()
	if ui.graphWheel(g.Root(), x, y, 60, 0) {
		t.Fatal("horizontal-only gesture was consumed by the graph")
	}
	if ui.graphWheel(g.Root(), x, y, 0, -60) {
		t.Fatal("wheel at max zoom should pass to the enclosing scroll area")
	}
}

func TestForceGraphAccessibility(t *testing.T) {
	ui := NewUI()
	g := NewForceGraph("graph", forceGraphTestProps())
	g.Root().Bounds = Rect{W: 400, H: 300}
	if err := ui.Add(g.Root()); err != nil {
		t.Fatal(err)
	}
	node := forceGraphAccessibilityNode(t, ui, "graph")
	if node.Role != AccessibilityGroup {
		t.Fatalf("graph role: %q", node.Role)
	}
	if !strings.Contains(node.Name, "Dependencies") || !strings.Contains(node.Name, "Alpha selected") {
		t.Fatalf("graph accessible name: %q", node.Name)
	}
	if !strings.Contains(strings.ToLower(node.Description), "arrow keys") {
		t.Fatalf("graph instructions: %q", node.Description)
	}
	ui.KeyDown(KeyTab, false)
	node = forceGraphAccessibilityNode(t, ui, "graph")
	if !node.Focused {
		t.Fatal("graph did not report keyboard focus")
	}
	if err := g.SetSelected("c"); err != nil {
		t.Fatal(err)
	}
	node = forceGraphAccessibilityNode(t, ui, "graph")
	if !strings.Contains(node.Name, "Gamma selected") {
		t.Fatalf("selection was not announced: %q", node.Name)
	}
	if err := g.SetSelected("missing"); err == nil {
		t.Fatal("unknown programmatic selection accepted")
	}
}

func forceGraphAccessibilityNode(t *testing.T, ui *UI, id string) AccessibilityNode {
	t.Helper()
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == id {
			return node
		}
	}
	t.Fatalf("accessibility node %q missing", id)
	return AccessibilityNode{}
}

func TestForceGraphSubmitsNativeNodeAndEdgeGeometry(t *testing.T) {
	gpu := &recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}
	r, err := newGPURenderer(400, 300, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui := NewUI()
	graph := NewForceGraph("graph", forceGraphTestProps())
	graph.Root().Bounds = Rect{W: 400, H: 300}
	if err := ui.Add(graph.Root()); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	if gpu.fills < len(forceGraphTestProps().Nodes) || gpu.polygons < len(forceGraphTestProps().Edges)*2 {
		t.Fatalf("graph geometry: fills=%d polygons=%d", gpu.fills, gpu.polygons)
	}
	if gpu.texts < len(forceGraphTestProps().Nodes) {
		t.Fatalf("graph labels were not painted: texts=%d", gpu.texts)
	}
}
