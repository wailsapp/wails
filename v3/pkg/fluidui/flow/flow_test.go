package flow

import (
	"math"
	"strings"
	"testing"
)

func testNodes() []Node {
	return []Node{
		{ID: "a", Type: "input", Data: NodeData{Label: "Start", Description: "Webhook", Icon: "zap"}, Position: XYPosition{X: 0, Y: 0}},
		{ID: "b", Data: NodeData{Label: "Transform"}, Position: XYPosition{X: 300, Y: 0}},
		{ID: "c", Data: NodeData{Label: "Store", Badge: "DB"}, Position: XYPosition{X: 300, Y: 200}},
	}
}

func TestDefaultHandlesAndNodeGeometry(t *testing.T) {
	nodes := testNodes()
	a := nodes[0]
	handles := NodeHandles(a, Dimensions{Width: 100, Height: 40})
	if len(handles) != 2 {
		t.Fatalf("default handles = %d", len(handles))
	}
	if handles[0].Type != HandleTarget || handles[0].Point != (XYPosition{X: 0, Y: 20}) {
		t.Fatalf("target handle = %+v", handles[0])
	}
	if handles[1].Type != HandleSource || handles[1].Point != (XYPosition{X: 100, Y: 20}) {
		t.Fatalf("source handle = %+v", handles[1])
	}
	a.SourcePosition = PositionBottom
	a.TargetPosition = PositionTop
	handles = NodeHandles(a, Dimensions{Width: 100, Height: 40})
	if handles[0].Point != (XYPosition{X: 50, Y: 0}) || handles[1].Point != (XYPosition{X: 50, Y: 40}) {
		t.Fatalf("position overrides: %+v", handles)
	}
	a.Handles = []Handle{
		{ID: "in", Type: HandleTarget, Position: PositionLeft, X: .25, Y: .5},
		{ID: "out", Type: HandleSource, Position: PositionRight, X: .75, Y: .5},
	}
	handles = NodeHandles(a, Dimensions{Width: 100, Height: 40})
	if handles[0].Point != (XYPosition{X: 25, Y: 20}) || handles[1].Point != (XYPosition{X: 75, Y: 20}) {
		t.Fatalf("explicit handles: %+v", handles)
	}
}

func TestBezierPath(t *testing.T) {
	path := GetBezierPath(BezierPathParams{
		SourceX: 0, SourceY: 0, SourcePosition: PositionRight,
		TargetX: 100, TargetY: 0, TargetPosition: PositionLeft,
	})
	if path.Path != "M0,0 C50,0 50,0 100,0" {
		t.Fatalf("path = %q", path.Path)
	}
	if path.LabelX != 50 || path.LabelY != 0 || path.OffsetX != 50 || path.OffsetY != 0 {
		t.Fatalf("label = %+v", path)
	}
	if len(path.Points) < 10 || path.Points[0] != (XYPosition{X: 0, Y: 0}) ||
		path.Points[len(path.Points)-1] != (XYPosition{X: 100, Y: 0}) {
		t.Fatalf("points = %v", path.Points)
	}
	// The curve bows downwards for bottom-to-top connections.
	path = GetBezierPath(BezierPathParams{
		SourceX: 0, SourceY: 0, SourcePosition: PositionBottom,
		TargetX: 0, TargetY: 100, TargetPosition: PositionTop,
	})
	if !strings.HasPrefix(path.Path, "M0,0 C0,") || path.LabelY != 50 {
		t.Fatalf("vertical bezier = %q label=%g,%g", path.Path, path.LabelX, path.LabelY)
	}
}

func TestStraightAndSmoothStepPaths(t *testing.T) {
	straight := GetStraightPath(StraightPathParams{SourceX: 0, SourceY: 10, TargetX: 40, TargetY: 10})
	if straight.Path != "M 0,10L 40,10" || straight.LabelX != 20 || straight.OffsetX != 20 {
		t.Fatalf("straight = %+v", straight)
	}
	smooth := GetSmoothStepPath(SmoothStepPathParams{
		SourceX: 0, SourceY: 0, SourcePosition: PositionRight,
		TargetX: 100, TargetY: 100, TargetPosition: PositionLeft,
	})
	if !strings.HasPrefix(smooth.Path, "M0 0") || !strings.HasSuffix(smooth.Path, "L100 100") {
		t.Fatalf("smoothstep path = %q", smooth.Path)
	}
	for _, p := range smooth.Points {
		if !finite(p.X) || !finite(p.Y) {
			t.Fatalf("nonfinite smoothstep point: %+v", p)
		}
	}
	step := GetStepPath(SmoothStepPathParams{
		SourceX: 0, SourceY: 0, SourcePosition: PositionRight,
		TargetX: 100, TargetY: 100, TargetPosition: PositionLeft,
	})
	if strings.Contains(step.Path, "Q") {
		t.Fatalf("step path must be square: %q", step.Path)
	}
	if smooth.Path == step.Path {
		t.Fatal("rounded and square paths are identical")
	}
}

func TestEdgeGeometryResolvesHandlesAndMarkers(t *testing.T) {
	nodes := testNodes()
	edge := Edge{ID: "e", Source: "a", Target: "b", MarkerEnd: MarkerArrow}
	geometry, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{
		NodeDimensions: Dimensions{Width: 100, Height: 40}, DefaultEdgeType: EdgeDefault,
		BorderRadius: DefaultBorderRadius, Offset: DefaultEdgeOffset,
	})
	if !ok {
		t.Fatal("edge geometry missing")
	}
	if geometry.Source != (XYPosition{X: 100, Y: 20}) || geometry.Target != (XYPosition{X: 300, Y: 20}) {
		t.Fatalf("edge endpoints = %+v -> %+v", geometry.Source, geometry.Target)
	}
	if geometry.EndDirection().X <= 0 {
		t.Fatalf("end direction = %+v", geometry.EndDirection())
	}
	arrow := Arrow(geometry.Target, geometry.EndDirection(), 10, 8)
	if len(arrow) != 3 || arrow[0] != geometry.Target {
		t.Fatalf("arrow = %+v", arrow)
	}
	edge.SourceHandle = "missing"
	if _, ok := BuildEdgeGeometry(edge, nodes, EdgeGeometryOptions{NodeDimensions: Dimensions{Width: 100, Height: 40}}); ok {
		t.Fatal("missing handle resolved")
	}
}

func TestAddEdgeAndConnectionValidation(t *testing.T) {
	nodes := testNodes()
	edges := AddEdge(Connection{Source: "a", Target: "b"}, nil)
	if len(edges) != 1 || edges[0].ID != GetEdgeID(Connection{Source: "a", Target: "b"}) {
		t.Fatalf("added edge = %+v", edges)
	}
	if got := AddEdge(Connection{Source: "a", Target: "b"}, edges); len(got) != 1 {
		t.Fatalf("duplicate edge added: %+v", got)
	}
	if got := AddEdge(Connection{Source: "a"}, edges); len(got) != 1 {
		t.Fatal("incomplete connection accepted")
	}
	if !IsValidConnection(Connection{Source: "a", Target: "b"}, nodes, nil, ConnectionModeStrict, Dimensions{Width: 100, Height: 40}, nil) {
		t.Fatal("valid connection rejected")
	}
	if IsValidConnection(Connection{Source: "a", Target: "missing"}, nodes, nil, ConnectionModeStrict, Dimensions{Width: 100, Height: 40}, nil) {
		t.Fatal("connection to a missing node accepted")
	}
	if IsValidConnection(Connection{Source: "a", Target: "b"}, nodes, edges, ConnectionModeStrict, Dimensions{Width: 100, Height: 40}, nil) {
		t.Fatal("duplicate connection accepted")
	}
}

func TestChangesAndGraphHelpers(t *testing.T) {
	nodes := testNodes()
	position := XYPosition{X: 12, Y: 34}
	selected := true
	nodes = ApplyNodeChanges([]NodeChange{
		{Type: NodePositionChange, ID: "b", Position: &position},
		{Type: NodeSelectionChange, ID: "a", Selected: &selected},
	}, nodes)
	if nodes[1].Position != position || !nodes[0].Selected {
		t.Fatalf("node changes = %+v", nodes)
	}
	nodes = ApplyNodeChanges([]NodeChange{{Type: NodeRemoveChange, ID: "c"}}, nodes)
	if len(nodes) != 2 {
		t.Fatalf("node removal = %d", len(nodes))
	}
	edges := []Edge{{ID: "e", Source: "a", Target: "b"}}
	edges = ApplyEdgeChanges([]EdgeChange{{Type: EdgeSelectionChange, ID: "e", Selected: &selected}}, edges)
	if !edges[0].Selected {
		t.Fatal("edge selection change missing")
	}
	if incomers := GetIncomers(nodes[1], nodes, edges); len(incomers) != 1 || incomers[0].ID != "a" {
		t.Fatalf("incomers = %+v", incomers)
	}
	if outgoers := GetOutgoers(nodes[0], nodes, edges); len(outgoers) != 1 || outgoers[0].ID != "b" {
		t.Fatalf("outgoers = %+v", outgoers)
	}
	if connected := GetConnectedEdges([]string{"a"}, edges); len(connected) != 1 {
		t.Fatalf("connected edges = %+v", connected)
	}
}

func TestViewportAndBounds(t *testing.T) {
	nodes := testNodes()
	bounds := GetNodesBounds(nodes, Dimensions{Width: 100, Height: 40})
	if bounds.X != 0 || bounds.Y != 0 || bounds.Width != 400 || bounds.Height != 240 {
		t.Fatalf("bounds = %+v", bounds)
	}
	viewport := GetViewportForBounds(bounds, 800, 600, .2, 4, .1)
	if viewport.Zoom <= 0 || viewport.Zoom > 4 {
		t.Fatalf("zoom = %g", viewport.Zoom)
	}
	center := viewport.Point(XYPosition{X: 200, Y: 120})
	if math.Abs(center.X-400) > 1e-6 || math.Abs(center.Y-300) > 1e-6 {
		t.Fatalf("bounds centre maps to %+v", center)
	}
	inverse := viewport.Inverse(center)
	if math.Abs(inverse.X-200) > 1e-6 || math.Abs(inverse.Y-120) > 1e-6 {
		t.Fatalf("inverse = %+v", inverse)
	}
	snapped := SnapPosition(XYPosition{X: 13, Y: 27}, [2]float64{10, 10})
	if snapped != (XYPosition{X: 10, Y: 30}) {
		t.Fatalf("snap = %+v", snapped)
	}
}

func TestHTMLDocument(t *testing.T) {
	nodes := testNodes()
	nodes[0].Selected = true
	edges := []Edge{{ID: "a-b", Source: "a", Target: "b", Label: "next", Animated: true, MarkerEnd: MarkerArrowClosed}}
	document := HTML(nodes, edges, HTMLOptions{
		Width: 900, Height: 600, Theme: DarkHTMLTheme(), ShowControls: true,
		ShowMinimap: true, ShowHandles: true, Animated: true,
	})
	for _, want := range []string{
		"<!doctype html>", "rf-viewport", "rf-node-", "data-node-id=\"a\"",
		"rf-edges", "<path", "rf-arrow", "rf-controls", "rf-minimap",
		"rf-handle", "next", "rf-animated",
	} {
		if !strings.Contains(document, want) {
			t.Fatalf("HTML missing %q:\n%s", want, document)
		}
	}
	if strings.Contains(document, "<script") {
		t.Fatal("HTML renderer emitted script")
	}
	// A light theme is available with opaque colours.
	light := HTML(nodes, edges, HTMLOptions{Width: 100, Height: 100, Theme: LightHTMLTheme()})
	if !strings.Contains(light, "#f3efe8") {
		t.Fatal("light background missing")
	}
}

func TestSelectedHelpers(t *testing.T) {
	nodes := SelectNodes(testNodes(), []string{"c"})
	if ids := SelectedNodeIDs(nodes); len(ids) != 1 || ids[0] != "c" {
		t.Fatalf("selected nodes = %v", ids)
	}
	edges := SelectEdges([]Edge{{ID: "e1"}, {ID: "e2"}}, []string{"e2"})
	if ids := SelectedEdgeIDs(edges); len(ids) != 1 || ids[0] != "e2" {
		t.Fatalf("selected edges = %v", ids)
	}
}
