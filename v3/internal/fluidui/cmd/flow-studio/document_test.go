package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func sampleDocument() workflowDocument {
	nodes, edges := sampleWorkflow()
	return newWorkflowDocument(defaultTitle, true, nodes, edges,
		flow.Viewport{X: 12, Y: 18, Zoom: 1.25}, []string{"trigger"}, []string{"route-postgres"})
}

func TestSampleWorkflowDocumentRoundTrip(t *testing.T) {
	document := sampleDocument()
	data, err := encodeWorkflow(document)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"app": "flow-studio"`, `"version": 1`, `"title": "Order pipeline"`, `"selectedNodes"`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("encoded workflow is missing %s:\n%s", want, data)
		}
	}
	decoded, err := decodeWorkflow(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Theme != "dark" || decoded.Viewport != document.Viewport {
		t.Fatalf("decoded metadata = %+v", decoded)
	}
	nodes, edges, err := decoded.graph()
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 7 || len(edges) != 8 {
		t.Fatalf("decoded graph = %d nodes, %d edges", len(nodes), len(edges))
	}
	node, ok := flow.NodeByID(nodes, "trigger")
	if !ok || flow.NodeLabel(node) != "Trigger" {
		t.Fatalf("decoded trigger = %+v", node)
	}
	if len(node.Handles) != 0 || node.Position != (flow.XYPosition{X: 0, Y: 100}) {
		t.Fatalf("decoded node fields = %+v", node)
	}
	edge, ok := flow.EdgeByID(edges, "review-enrich")
	if !ok || !edge.Animated || edge.Label != "retry" || edge.MarkerEnd != flow.MarkerArrowClosed {
		t.Fatalf("decoded retry edge = %+v", edge)
	}
}

func TestDocumentPreservesCustomFields(t *testing.T) {
	enabled := false
	measured := flow.Dimensions{Width: 222, Height: 99}
	node := flow.Node{
		ID: "custom", Type: "http", Position: flow.XYPosition{X: -4, Y: 9},
		SourcePosition: flow.PositionBottom, TargetPosition: flow.PositionTop,
		Width: 200, Height: 80, Measured: &measured, Hidden: true, ZIndex: 7,
		Draggable: &enabled, Selectable: &enabled, Connectable: &enabled, Deletable: &enabled,
		Handles: []flow.Handle{{ID: "out", Type: flow.HandleSource, Position: flow.PositionRight, X: .8, Y: .3}},
		Data:    flow.NodeData{Label: "Custom", Description: "A card", Badge: "X", Icon: "code"},
	}
	edge := flow.Edge{
		ID: "custom-edge", Source: "custom", Target: "custom", SourceHandle: "out", TargetHandle: "out",
		Type: flow.EdgeStep, Animated: true, Hidden: true, ZIndex: 3, Label: "loop",
		MarkerStart: flow.MarkerArrow, MarkerEnd: flow.MarkerArrowClosed,
		Style:     flow.EdgeStyle{Width: 2.5, Dash: []float64{3, 2}, Opacity: .8},
		Focusable: &enabled, Deletable: &enabled, Reconnectable: &enabled,
	}
	document := newWorkflowDocument("Custom", false, []flow.Node{node}, []flow.Edge{edge},
		flow.Viewport{X: -10, Y: 20, Zoom: 2}, nil, nil)
	data, err := encodeWorkflow(document)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeWorkflow(data)
	if err != nil {
		t.Fatal(err)
	}
	nodes, edges, err := decoded.graph()
	if err != nil {
		t.Fatal(err)
	}
	got := nodes[0]
	if got.ID != node.ID || got.Position != node.Position || got.SourcePosition != node.SourcePosition ||
		got.TargetPosition != node.TargetPosition || got.Width != node.Width || got.Height != node.Height ||
		got.Measured == nil || *got.Measured != measured || !got.Hidden || got.ZIndex != node.ZIndex ||
		got.Draggable == nil || *got.Draggable || got.Selectable == nil || *got.Selectable ||
		got.Connectable == nil || *got.Connectable || got.Deletable == nil || *got.Deletable {
		t.Fatalf("custom node round-trip = %+v", got)
	}
	if len(got.Handles) != 1 || got.Handles[0].ID != "out" || got.Handles[0].X != .8 || got.Handles[0].Y != .3 {
		t.Fatalf("custom handles = %+v", got.Handles)
	}
	if got.Data != node.Data {
		t.Fatalf("custom data = %+v", got.Data)
	}
	gotEdge := edges[0]
	if gotEdge.Type != flow.EdgeStep || !gotEdge.Animated || !gotEdge.Hidden || gotEdge.ZIndex != 3 ||
		gotEdge.Label != "loop" || gotEdge.MarkerStart != flow.MarkerArrow ||
		gotEdge.MarkerEnd != flow.MarkerArrowClosed || gotEdge.Style.Width != 2.5 ||
		len(gotEdge.Style.Dash) != 2 || gotEdge.Style.Dash[0] != 3 || gotEdge.Style.Opacity != .8 ||
		gotEdge.Focusable == nil || *gotEdge.Focusable || gotEdge.Deletable == nil || *gotEdge.Deletable ||
		gotEdge.Reconnectable == nil || *gotEdge.Reconnectable {
		t.Fatalf("custom edge round-trip = %+v", gotEdge)
	}
}

func TestDocumentValidation(t *testing.T) {
	valid := sampleDocument()
	tests := []struct {
		name   string
		change func(*workflowDocument)
		want   string
	}{
		{"version", func(d *workflowDocument) { d.Version = 2 }, "unsupported workflow version"},
		{"app", func(d *workflowDocument) { d.App = "other" }, "not a Flow Studio document"},
		{"duplicate node", func(d *workflowDocument) { d.Nodes[1].ID = d.Nodes[0].ID }, "repeats node ID"},
		{"empty node", func(d *workflowDocument) { d.Nodes[0].ID = "" }, "node without an ID"},
		{"nonfinite node", func(d *workflowDocument) { d.Nodes[0].Position.X = math.NaN() }, "nonfinite position"},
		{"unknown edge node", func(d *workflowDocument) { d.Edges[0].Target = "missing" }, "unknown node"},
		{"bad edge type", func(d *workflowDocument) { d.Edges[0].Type = "spline" }, "unknown type"},
		{"bad selection", func(d *workflowDocument) { d.SelectedNodes = []string{"missing"} }, "unknown node"},
		{"bad edge selection", func(d *workflowDocument) { d.SelectedEdges = []string{"missing"} }, "unknown edge"},
		{"bad viewport", func(d *workflowDocument) { d.Viewport.Zoom = -1 }, "viewport is invalid"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document := valid
			document.Nodes = append([]workflowNode(nil), valid.Nodes...)
			document.Edges = append([]workflowEdge(nil), valid.Edges...)
			test.change(&document)
			if _, _, err := document.graph(); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			if _, err := encodeWorkflow(document); err == nil {
				t.Fatal("invalid document encoded")
			}
		})
	}
}

func TestDecodeRejectsMalformedAndTrailingJSON(t *testing.T) {
	if _, err := decodeWorkflow([]byte(`{"version":`)); err == nil {
		t.Fatal("malformed JSON accepted")
	}
	valid, err := encodeWorkflow(sampleDocument())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeWorkflow(append(valid, []byte(`{}`)...)); err == nil {
		t.Fatal("trailing JSON accepted")
	}
}

func TestWorkflowFileRoundTripAndAtomicity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "pipeline.flow.json")
	document := sampleDocument()
	if err := saveWorkflowFile(path, document); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 { // Windows keeps no permission bits
		t.Fatalf("saved mode = %v", info.Mode())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".flow-studio-") {
			t.Fatalf("temporary file left behind: %s", entry.Name())
		}
	}
	loaded, err := loadWorkflowFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Nodes) != len(document.Nodes) || loaded.Viewport != document.Viewport {
		t.Fatalf("loaded document = %+v", loaded)
	}
	if _, err := loadWorkflowFile(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("missing file loaded")
	}
}

func TestDocumentDoesNotMutateCaller(t *testing.T) {
	nodes, edges := sampleWorkflow()
	document := newWorkflowDocument(defaultTitle, true, nodes, edges,
		flow.Viewport{Zoom: 1}, []string{"trigger"}, nil)
	document.Nodes[0].Data.Label = "Changed"
	if nodes[0].Data.(flow.NodeData).Label != "Trigger" {
		t.Fatal("document construction mutated caller data")
	}
	document.Nodes[0].Handles = []flow.Handle{{ID: "changed"}}
	if len(nodes[0].Handles) != 0 {
		t.Fatal("document construction mutated caller handles")
	}
}
