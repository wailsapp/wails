package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	workflowVersion = 1
	workflowApp     = "flow-studio"
)

// workflowDocument is the save format of Flow Studio. It is deliberately
// renderer-independent: the same nodes and edges can be opened by the native
// canvas, serialised with flow.HTML, or read by another host. Node data is
// typed because this demo owns the standard card data rather than arbitrary
// application payloads.
type workflowDocument struct {
	App           string         `json:"app"`
	Version       int            `json:"version"`
	Title         string         `json:"title,omitempty"`
	Theme         string         `json:"theme,omitempty"`
	Viewport      flow.Viewport  `json:"viewport"`
	Nodes         []workflowNode `json:"nodes"`
	Edges         []workflowEdge `json:"edges"`
	SelectedNodes []string       `json:"selectedNodes,omitempty"`
	SelectedEdges []string       `json:"selectedEdges,omitempty"`
}

type workflowNode struct {
	ID             string           `json:"id"`
	Type           string           `json:"type,omitempty"`
	Position       flow.XYPosition  `json:"position"`
	SourcePosition flow.Position    `json:"sourcePosition,omitempty"`
	TargetPosition flow.Position    `json:"targetPosition,omitempty"`
	Width          float64          `json:"width,omitempty"`
	Height         float64          `json:"height,omitempty"`
	Measured       *flow.Dimensions `json:"measured,omitempty"`
	Hidden         bool             `json:"hidden,omitempty"`
	ZIndex         float64          `json:"zIndex,omitempty"`
	Draggable      *bool            `json:"draggable,omitempty"`
	Selectable     *bool            `json:"selectable,omitempty"`
	Connectable    *bool            `json:"connectable,omitempty"`
	Deletable      *bool            `json:"deletable,omitempty"`
	Handles        []flow.Handle    `json:"handles,omitempty"`
	Data           flow.NodeData    `json:"data"`
}

type workflowEdge struct {
	ID            string          `json:"id"`
	Type          flow.EdgeType   `json:"type,omitempty"`
	Source        string          `json:"source"`
	Target        string          `json:"target"`
	SourceHandle  string          `json:"sourceHandle,omitempty"`
	TargetHandle  string          `json:"targetHandle,omitempty"`
	Animated      bool            `json:"animated,omitempty"`
	Hidden        bool            `json:"hidden,omitempty"`
	ZIndex        float64         `json:"zIndex,omitempty"`
	Label         string          `json:"label,omitempty"`
	MarkerStart   flow.MarkerType `json:"markerStart,omitempty"`
	MarkerEnd     flow.MarkerType `json:"markerEnd,omitempty"`
	Style         flow.EdgeStyle  `json:"style,omitempty"`
	Focusable     *bool           `json:"focusable,omitempty"`
	Deletable     *bool           `json:"deletable,omitempty"`
	Reconnectable *bool           `json:"reconnectable,omitempty"`
}

func documentNode(node flow.Node) workflowNode {
	return workflowNode{
		ID: node.ID, Type: node.Type, Position: node.Position,
		SourcePosition: node.SourcePosition, TargetPosition: node.TargetPosition,
		Width: node.Width, Height: node.Height, Measured: node.Measured,
		Hidden: node.Hidden, ZIndex: node.ZIndex,
		Draggable: node.Draggable, Selectable: node.Selectable,
		Connectable: node.Connectable, Deletable: node.Deletable,
		Handles: append([]flow.Handle(nil), node.Handles...),
		Data:    nodeData(node),
	}
}

func (node workflowNode) flowNode() flow.Node {
	return flow.Node{
		ID: node.ID, Type: node.Type, Position: node.Position,
		SourcePosition: node.SourcePosition, TargetPosition: node.TargetPosition,
		Width: node.Width, Height: node.Height, Measured: node.Measured,
		Hidden: node.Hidden, ZIndex: node.ZIndex,
		Draggable: node.Draggable, Selectable: node.Selectable,
		Connectable: node.Connectable, Deletable: node.Deletable,
		Handles: append([]flow.Handle(nil), node.Handles...),
		Data:    node.Data,
	}
}

func documentEdge(edge flow.Edge) workflowEdge {
	return workflowEdge{
		ID: edge.ID, Type: edge.Type, Source: edge.Source, Target: edge.Target,
		SourceHandle: edge.SourceHandle, TargetHandle: edge.TargetHandle,
		Animated: edge.Animated, Hidden: edge.Hidden, ZIndex: edge.ZIndex,
		Label: edge.Label, MarkerStart: edge.MarkerStart, MarkerEnd: edge.MarkerEnd,
		Style: edge.Style, Focusable: edge.Focusable, Deletable: edge.Deletable,
		Reconnectable: edge.Reconnectable,
	}
}

func (edge workflowEdge) flowEdge() flow.Edge {
	return flow.Edge{
		ID: edge.ID, Type: edge.Type, Source: edge.Source, Target: edge.Target,
		SourceHandle: edge.SourceHandle, TargetHandle: edge.TargetHandle,
		Animated: edge.Animated, Hidden: edge.Hidden, ZIndex: edge.ZIndex,
		Label: edge.Label, MarkerStart: edge.MarkerStart, MarkerEnd: edge.MarkerEnd,
		Style: edge.Style, Focusable: edge.Focusable, Deletable: edge.Deletable,
		Reconnectable: edge.Reconnectable,
	}
}

func nodeData(node flow.Node) flow.NodeData {
	switch data := node.Data.(type) {
	case flow.NodeData:
		return data
	case *flow.NodeData:
		if data != nil {
			return *data
		}
	}
	// Hosts that supplied a string or custom value still get a useful label;
	// the remaining card fields fall back to the node's type.
	label := flow.NodeLabel(node)
	return flow.NodeData{Label: label, Description: flow.NodeDescription(node)}
}

func newWorkflowDocument(title string, dark bool, nodes []flow.Node, edges []flow.Edge, viewport flow.Viewport, selectedNodes, selectedEdges []string) workflowDocument {
	document := workflowDocument{
		App: workflowApp, Version: workflowVersion, Title: title,
		Theme: themeKey(dark), Viewport: viewport,
		Nodes:         make([]workflowNode, 0, len(nodes)),
		Edges:         make([]workflowEdge, 0, len(edges)),
		SelectedNodes: append([]string(nil), selectedNodes...),
		SelectedEdges: append([]string(nil), selectedEdges...),
	}
	for _, node := range nodes {
		document.Nodes = append(document.Nodes, documentNode(node))
	}
	for _, edge := range edges {
		document.Edges = append(document.Edges, documentEdge(edge))
	}
	return document
}

// graph validates the document and converts it to renderer values. It returns
// an error before the caller mutates the live graph, so a bad file never wipes
// the current canvas.
func (document workflowDocument) graph() ([]flow.Node, []flow.Edge, error) {
	if document.App != "" && document.App != workflowApp {
		return nil, nil, fmt.Errorf("not a Flow Studio document: app %q", document.App)
	}
	if document.Version != workflowVersion {
		return nil, nil, fmt.Errorf("unsupported workflow version %d (want %d)", document.Version, workflowVersion)
	}
	if len(document.Nodes) > 2048 {
		return nil, nil, errors.New("workflow has more than 2048 nodes")
	}
	if len(document.Edges) > 8192 {
		return nil, nil, errors.New("workflow has more than 8192 edges")
	}
	if !finite(document.Viewport.X) || !finite(document.Viewport.Y) ||
		!finite(document.Viewport.Zoom) || document.Viewport.Zoom < 0 {
		return nil, nil, errors.New("workflow viewport is invalid")
	}
	nodes := make([]flow.Node, 0, len(document.Nodes))
	nodeIDs := make(map[string]bool, len(document.Nodes))
	for _, record := range document.Nodes {
		if strings.TrimSpace(record.ID) == "" {
			return nil, nil, errors.New("workflow contains a node without an ID")
		}
		if nodeIDs[record.ID] {
			return nil, nil, fmt.Errorf("workflow repeats node ID %q", record.ID)
		}
		nodeIDs[record.ID] = true
		if !finite(record.Position.X) || !finite(record.Position.Y) {
			return nil, nil, fmt.Errorf("node %q has a nonfinite position", record.ID)
		}
		if record.Width < 0 || record.Height < 0 || !finite(record.Width) || !finite(record.Height) {
			return nil, nil, fmt.Errorf("node %q has invalid dimensions", record.ID)
		}
		if record.Measured != nil && (record.Measured.Width < 0 || record.Measured.Height < 0 ||
			!finite(record.Measured.Width) || !finite(record.Measured.Height)) {
			return nil, nil, fmt.Errorf("node %q has invalid measured dimensions", record.ID)
		}
		for _, handle := range record.Handles {
			if !finite(handle.X) || !finite(handle.Y) || handle.X < 0 || handle.X > 1 || handle.Y < 0 || handle.Y > 1 {
				return nil, nil, fmt.Errorf("node %q has an invalid handle", record.ID)
			}
		}
		nodes = append(nodes, record.flowNode())
	}
	edges := make([]flow.Edge, 0, len(document.Edges))
	edgeIDs := make(map[string]bool, len(document.Edges))
	for _, record := range document.Edges {
		if strings.TrimSpace(record.ID) == "" {
			return nil, nil, errors.New("workflow contains an edge without an ID")
		}
		if edgeIDs[record.ID] {
			return nil, nil, fmt.Errorf("workflow repeats edge ID %q", record.ID)
		}
		edgeIDs[record.ID] = true
		if !nodeIDs[record.Source] || !nodeIDs[record.Target] {
			return nil, nil, fmt.Errorf("edge %q references an unknown node", record.ID)
		}
		if !knownEdgeType(record.Type) {
			return nil, nil, fmt.Errorf("edge %q has unknown type %q", record.ID, record.Type)
		}
		for _, value := range []float64{record.Style.Width, record.Style.Opacity, record.ZIndex} {
			if !finite(value) {
				return nil, nil, fmt.Errorf("edge %q has a nonfinite style value", record.ID)
			}
		}
		edges = append(edges, record.flowEdge())
	}
	for _, id := range document.SelectedNodes {
		if !nodeIDs[id] {
			return nil, nil, fmt.Errorf("selection references unknown node %q", id)
		}
	}
	for _, id := range document.SelectedEdges {
		if !edgeIDs[id] {
			return nil, nil, fmt.Errorf("selection references unknown edge %q", id)
		}
	}
	return nodes, edges, nil
}

func knownEdgeType(edgeType flow.EdgeType) bool {
	switch edgeType {
	case "", flow.EdgeDefault, flow.EdgeStraight, flow.EdgeStep, flow.EdgeSmoothStep, flow.EdgeSimpleBezier:
		return true
	}
	return false
}

func encodeWorkflow(document workflowDocument) ([]byte, error) {
	if _, _, err := document.graph(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode workflow: %w", err)
	}
	return append(data, '\n'), nil
}

func decodeWorkflow(data []byte) (workflowDocument, error) {
	var document workflowDocument
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&document); err != nil {
		return workflowDocument{}, fmt.Errorf("decode workflow: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return workflowDocument{}, errors.New("workflow has trailing JSON content")
		}
		return workflowDocument{}, fmt.Errorf("decode workflow: %w", err)
	}
	if _, _, err := document.graph(); err != nil {
		return workflowDocument{}, err
	}
	return document, nil
}

const maxWorkflowBytes = 16 << 20

func loadWorkflowFile(path string) (workflowDocument, error) {
	if strings.TrimSpace(path) == "" {
		return workflowDocument{}, errors.New("no workflow file path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return workflowDocument{}, err
	}
	if info.IsDir() {
		return workflowDocument{}, fmt.Errorf("%s is a directory", path)
	}
	if info.Size() > maxWorkflowBytes {
		return workflowDocument{}, fmt.Errorf("workflow file is larger than %d bytes", maxWorkflowBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return workflowDocument{}, err
	}
	return decodeWorkflow(data)
}

func saveWorkflowFile(path string, document workflowDocument) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("no workflow file path")
	}
	data, err := encodeWorkflow(document)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data, 0o644)
}

func writeFileAtomic(path string, data []byte, mode fs.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".flow-studio-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	cleanup := func() {
		file.Close()
		_ = os.Remove(name)
	}
	if err := file.Chmod(mode); err != nil {
		cleanup()
		return err
	}
	if _, err := file.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := file.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

func themeKey(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
