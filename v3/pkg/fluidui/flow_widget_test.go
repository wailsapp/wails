package fluidui

import (
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func flowTestProps() FlowProps {
	return FlowProps{
		Label: "Workflow",
		Nodes: []flow.Node{
			{ID: "start", Type: "input", Data: flow.NodeData{Label: "Start", Description: "Webhook", Icon: "zap"}, Position: flow.XYPosition{X: 20, Y: 20}, Selected: true},
			{ID: "work", Data: flow.NodeData{Label: "Transform", Description: "Normalise"}, Position: flow.XYPosition{X: 300, Y: 20}},
			{ID: "store", Data: flow.NodeData{Label: "Store", Description: "Postgres", Badge: "DB", Icon: "database"}, Position: flow.XYPosition{X: 300, Y: 160}},
		},
		Edges: []flow.Edge{
			{ID: "start-work", Source: "start", Target: "work", MarkerEnd: flow.MarkerArrowClosed},
			{ID: "work-store", Source: "work", Target: "store", Label: "write", Animated: true},
		},
	}
}

func newFlowTest(t *testing.T, props FlowProps, width, height float64) (*UI, *Flow, *recordingGPU, *Renderer) {
	t.Helper()
	gpu := &recordingGPU{width: int(width), height: int(height), scale: 1, opacity: 1}
	r, err := newGPURenderer(int(width), int(height), 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	u := NewUI()
	f := NewFlow("workflow", props)
	f.Root().Bounds = Rect{W: width, H: height}
	if err := u.Add(f.Root()); err != nil {
		t.Fatal(err)
	}
	return u, f, gpu, r
}

func TestFlowValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*FlowProps)
	}{
		{"duplicate node", func(p *FlowProps) { p.Nodes[1].ID = p.Nodes[0].ID }},
		{"empty node", func(p *FlowProps) { p.Nodes[0].ID = "" }},
		{"nonfinite node", func(p *FlowProps) { p.Nodes[0].Position.X = math.NaN() }},
		{"negative dimensions", func(p *FlowProps) { p.Nodes[0].Width = -1 }},
		{"unknown edge source", func(p *FlowProps) { p.Edges[0].Source = "missing" }},
		{"unknown edge target", func(p *FlowProps) { p.Edges[0].Target = "missing" }},
		{"duplicate edge", func(p *FlowProps) { p.Edges[1].ID = p.Edges[0].ID }},
		{"bad background", func(p *FlowProps) { p.Background = "checker" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			props := flowTestProps()
			props.Nodes = cloneFlowNodes(props.Nodes)
			props.Edges = cloneFlowEdges(props.Edges)
			test.change(&props)
			if err := NewUI().Add(NewFlow("workflow", props).Root()); err == nil {
				t.Fatal("invalid flow accepted")
			}
		})
	}
	if err := NewUI().Add(&Widget{ID: "workflow", Kind: FlowKind}); err == nil {
		t.Fatal("nil flow options accepted")
	}
}

func TestFlowPaintsEdgesNodesAndCulls(t *testing.T) {
	props := flowTestProps()
	props.Nodes = append(props.Nodes, flow.Node{
		ID: "far", Data: flow.NodeData{Label: "Offscreen"}, Position: flow.XYPosition{X: 6000, Y: 5000},
	})
	u, f, gpu, r := newFlowTest(t, props, 500, 320)
	u.Draw(r)
	if gpu.fills < 10 || gpu.lines == 0 || gpu.texts < 3 || gpu.polygons == 0 {
		t.Fatalf("flow geometry was not painted: fills=%d lines=%d texts=%d polygons=%d", gpu.fills, gpu.lines, gpu.texts, gpu.polygons)
	}
	state := f.State()
	if state.VisibleNodes != 3 || state.VisibleNodes >= state.Nodes {
		t.Fatalf("visible nodes = %d of %d", state.VisibleNodes, state.Nodes)
	}
	if state.VisibleEdges != 2 {
		t.Fatalf("visible edges = %d", state.VisibleEdges)
	}
	if !strings.Contains(f.Root().Text, "4 nodes") || !strings.Contains(f.Root().Text, "1 selected") {
		t.Fatalf("accessibility summary = %q", f.Root().Text)
	}
	if f.Root().Accessibility == nil || f.Root().Accessibility.Role != AccessibilityGroup {
		t.Fatal("flow is missing its accessible group")
	}
}

func TestFlowFitViewAndWheelZoom(t *testing.T) {
	props := flowTestProps()
	props.FitView = true
	u, f, _, r := newFlowTest(t, props, 500, 320)
	u.Draw(r)
	viewport := f.Viewport()
	if viewport.Zoom <= 0 || viewport.Zoom > 2 {
		t.Fatalf("fit zoom = %g", viewport.Zoom)
	}
	if f.State().VisibleNodes != 3 {
		t.Fatalf("fit view hides nodes: %+v", f.State())
	}
	before := viewport.Zoom
	u.Wheel(250, 160, 0, -120)
	after := f.Viewport()
	if after.Zoom <= before {
		t.Fatalf("wheel did not zoom in: %g -> %g", before, after.Zoom)
	}
	u.Wheel(250, 160, 0, 100000)
	if f.Viewport().Zoom != f.options.MinZoom {
		t.Fatalf("zoom minimum not enforced: %g", f.Viewport().Zoom)
	}
	f.ZoomIn()
	f.SetViewport(flow.Viewport{X: 12, Y: 18, Zoom: 1.5})
	if f.Viewport() != (flow.Viewport{X: 12, Y: 18, Zoom: 1.5}) {
		t.Fatalf("set viewport = %+v", f.Viewport())
	}
}

func TestFlowFitsWithinItsFitZoomAndKeepsGestures(t *testing.T) {
	props := flowTestProps()
	props.FitView, props.FitMinZoom, props.FitMaxZoom, props.MinZoom, props.MaxZoom, props.FitPadding = true, .8, 1.25, .3, 2, .05
	_, f, _, _ := newFlowTest(t, props, 200, 120)
	f.fitNow()
	view := f.Viewport()
	if view.Zoom != .8 {
		t.Fatalf("fitted at %v", view.Zoom)
	}
	if want := 200*.05 - 20*.8; math.Abs(view.X-want) > 1e-9 {
		t.Fatalf("a graph too big to fit starts at its first node: %v, want %v", view.X, want)
	}
	f.zoomBy(.5, 0, 0)
	if f.Viewport().Zoom != .4 {
		t.Fatalf("a gesture can go past the fit: %v", f.Viewport().Zoom)
	}
	_, f, _, _ = newFlowTest(t, props, 4000, 2000)
	f.fitNow()
	if f.Viewport().Zoom != 1.25 {
		t.Fatalf("fitted at %v", f.Viewport().Zoom)
	}
}

func TestFlowKeepsAPanThroughNewData(t *testing.T) {
	_, f, _, _ := newFlowTest(t, flowTestProps(), 800, 500)
	f.pointer(PointerEvent{Phase: PointerPress, X: 700, Y: 40, Bounds: f.Root().Bounds})
	if err := f.SetData(f.Nodes(), f.Edges()); err != nil {
		t.Fatal(err)
	}
	before := f.Viewport()
	f.pointer(PointerEvent{Phase: PointerMove, X: 680, Y: 40, Bounds: f.Root().Bounds})
	if f.Viewport().X != before.X-20 {
		t.Fatalf("the pan stopped: %+v, then %+v", before, f.Viewport())
	}
}

func TestFlowRoutesEdgesThroughWaypoints(t *testing.T) {
	props := flowTestProps()
	waypoint := flow.XYPosition{X: 250, Y: 400}
	props.Edges[0].Waypoints = []flow.XYPosition{waypoint}
	props.Edges[0].Type = flow.EdgeStraight
	_, f, _, _ := newFlowTest(t, props, 800, 500)
	path, _, ok := f.EdgePath("start-work")
	if !ok || !strings.Contains(path, "L250,400") {
		t.Fatalf("path %q", path)
	}
	edges := f.Edges()
	edges[0].Waypoints[0].X = 1
	if again, _, _ := f.EdgePath("start-work"); again != path {
		t.Fatalf("the canvas shares its waypoints with the caller: %q", again)
	}
}

func TestFlowDragPanAndSelection(t *testing.T) {
	u, f, _, _ := newFlowTest(t, flowTestProps(), 500, 320)
	// Drag the selected node by 40x25.
	u.PointerDown(60, 50)
	u.PointerMove(100, 75)
	u.PointerUp(100, 75)
	node, _ := flow.NodeByID(f.Nodes(), "start")
	if node.Position.X != 60 || node.Position.Y != 45 {
		t.Fatalf("dragged node = %+v", node.Position)
	}
	// Pan the empty canvas.
	before := f.Viewport()
	u.PointerDown(470, 300)
	u.PointerMove(450, 280)
	u.PointerUp(450, 280)
	after := f.Viewport()
	if after.X == before.X || after.Y == before.Y {
		t.Fatalf("pan did not move the viewport: %+v -> %+v", before, after)
	}
	// Click the second node and verify selection replaces the first.
	u.PointerDown(340, 50)
	u.PointerUp(340, 50)
	state := f.State()
	if len(state.SelectedNodes) != 1 || state.SelectedNodes[0] != "work" {
		t.Fatalf("selection = %v", state.SelectedNodes)
	}
}

func TestFlowConnectEmitsConnection(t *testing.T) {
	props := flowTestProps()
	var connected flow.Connection
	props.OnConnect = func(connection flow.Connection) { connected = connection }
	u, f, _, _ := newFlowTest(t, props, 500, 320)
	// Default handles are on the node's left/right at the vertical middle.
	u.PointerDown(200, 54)
	u.PointerMove(300, 194)
	u.PointerUp(300, 194)
	if connected.Source != "start" || connected.Target != "store" {
		t.Fatalf("connection = %+v", connected)
	}
	if !f.AddEdge(flow.Connection{Source: "start", Target: "store"}) {
		t.Fatal("valid programmatic edge was rejected")
	}
	if len(f.Edges()) != 3 {
		t.Fatalf("edges = %d", len(f.Edges()))
	}
}

func TestFlowKeyboardDeleteAndAccessibility(t *testing.T) {
	props := flowTestProps()
	props.OnNodeClick = func(node flow.Node) {}
	u, f, _, r := newFlowTest(t, props, 500, 320)
	u.Draw(r)
	if err := u.Focus("workflow"); err != nil {
		t.Fatal(err)
	}
	u.KeyDown(KeyDelete, false)
	if len(f.Nodes()) != 2 {
		t.Fatalf("delete left %d nodes", len(f.Nodes()))
	}
	if len(f.Edges()) != 1 {
		t.Fatalf("delete left %d edges", len(f.Edges()))
	}
	u.KeyDown(KeyEqual, false)
	u.KeyDown(KeyMinus, false)
	u.KeyDown(Key0, false)
	u.KeyDown(KeyEscape, false)
	// Hover and cursor paths are exercised through synthetic pointer movement.
	u.PointerMove(340, 50)
	if f.State().HoveredNode != "work" {
		t.Fatalf("hovered node = %q", f.State().HoveredNode)
	}
	if f.Root().CursorOverride == nil {
		t.Fatal("flow did not set a pointer cursor")
	}
}

func TestFlowSetDataRejectsDanglingEdges(t *testing.T) {
	_, f, _, _ := newFlowTest(t, flowTestProps(), 500, 320)
	if err := f.SetNodes(f.Nodes()[:1]); err == nil {
		t.Fatal("node removal left dangling edges")
	}
	if err := f.SetData([]flow.Node{{ID: "only", Position: flow.XYPosition{X: 1, Y: 2}}}, nil); err != nil {
		t.Fatal(err)
	}
	if len(f.Nodes()) != 1 || len(f.Edges()) != 0 {
		t.Fatalf("SetData = %d nodes, %d edges", len(f.Nodes()), len(f.Edges()))
	}
	if err := f.SetEdges([]flow.Edge{{ID: "bad", Source: "only", Target: "missing"}}); err == nil {
		t.Fatal("dangling edge accepted")
	}
}

// Flow has to mean by the wheel what PanZoom does, or the two canvases feel different.
func TestFlowTakesTheWheelAsPanZoomDoes(t *testing.T) {
	u, f, _, r := newFlowTest(t, flowTestProps(), 500, 320)
	u.Draw(r)
	before := f.Viewport()
	u.HandleScroll(ScrollInput{X: 250, Y: 160, DeltaX: 10, DeltaY: 20, Precise: true})
	if v := f.Viewport(); v.Zoom != before.Zoom || v.X != before.X-10 || v.Y != before.Y-20 {
		t.Fatalf("two fingers did not pan: %+v", v)
	}
	zoom := f.Viewport().Zoom
	u.HandleScroll(ScrollInput{X: 250, Y: 160, DeltaY: -20, Precise: true, Modifiers: Modifiers{Meta: true}})
	if f.Viewport().Zoom <= zoom {
		t.Fatal("Command with two fingers did not zoom")
	}
}
