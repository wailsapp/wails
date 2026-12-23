---
title: "Flow"
description: "Ein Flow ist ein Knoteneditor für Workflow-Builder, Pipelines und Diagramme. Benutzer ziehen Knoten, verschieben und zoomen die Zeichenfläche und zeichnen Linien zwischen Anschlusspunkten; Ihr Code verwaltet die Knoten und Kanten. Für seine Knoten- und Kantentypen verwendet er das Paket flow."
slug: "experimental/fluidui/reference/components/flow"
sourcePath: "experimental/fluidui/reference/components/flow.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flow-dark.webp?theme=dark" alt="Eine Workflow-Zeichenfläche mit gepunktetem Hintergrund, auf der ein Webhook-Knoten mit den Knoten Validate und Save verbunden ist, die beide mit einem Notify-Knoten verbunden sind, mit Pfeilen und einer Beschriftung in einer Zeile" width="817" height="414">
<img src="/assets/fluidui/reference/flow-light.webp?theme=light" alt="Eine Workflow-Zeichenfläche mit gepunktetem Hintergrund, auf der ein Webhook-Knoten mit den Knoten Validate und Save verbunden ist, die beide mit einem Notify-Knoten verbunden sind, mit Pfeilen und einer Beschriftung in einer Zeile" width="817" height="414">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func flowExample() fluidui.Element {
	status := fluidui.NewText("Drag a node, or pull a line between handles", fluidui.TextProps{})
	nodes := []flow.Node{
		{ID: "webhook", Position: flow.XYPosition{X: 0, Y: 60},
			Data: flow.NodeData{Label: "Webhook", Description: "POST /orders", Icon: "globe"}},
		{ID: "validate", Position: flow.XYPosition{X: 240, Y: 0},
			Data: flow.NodeData{Label: "Validate", Description: "Check the schema", Icon: "code"}},
		{ID: "save", Position: flow.XYPosition{X: 240, Y: 120},
			Data: flow.NodeData{Label: "Save", Description: "orders table", Icon: "database"}},
		{ID: "notify", Position: flow.XYPosition{X: 480, Y: 60},
			Data: flow.NodeData{Label: "Notify", Description: "#sales", Icon: "bot"}},
	}
	edges := []flow.Edge{
		{ID: "e1", Source: "webhook", Target: "validate", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "e2", Source: "webhook", Target: "save", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "e3", Source: "validate", Target: "notify", MarkerEnd: flow.MarkerArrowClosed},
		{ID: "e4", Source: "save", Target: "notify", Label: "on success", MarkerEnd: flow.MarkerArrowClosed},
	}
	var canvas *fluidui.Flow
	canvas = fluidui.NewFlow("pipeline", fluidui.FlowProps{
		Nodes: nodes, Edges: edges,
		FitView: true, FitPadding: .1,
		NodeWidth: 170, NodeHeight: 64,
		Background:   fluidui.FlowBackgroundDots,
		HideMiniMap:  true,
		HideControls: true,
		OnNodeClick:  func(n flow.Node) { status.Widget.Text = "Opened " + flow.NodeLabel(n) },
		// The canvas does not add a dragged line by itself; the app decides.
		OnConnect: func(c flow.Connection) {
			if canvas.AddEdge(c) {
				status.Widget.Text = fmt.Sprintf("Connected %s to %s", c.Source, c.Target)
			}
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		canvas.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(230), NoShrink: true}),
		status)
}
```

## API

### NewFlow

```go
func NewFlow(id string, props FlowProps) *Flow
```

NewFlow erstellt ein Flow-Element. Bei ungültigen Daten gibt AddTree einen Fehler zurück.

### FlowProps

```go
type FlowProps struct {
	Nodes []flow.Node
	Edges []flow.Edge
	// Viewport is the initial pan and zoom. A zero Zoom starts at the fitted
	// view when FitView is set, otherwise at zoom 1.
	Viewport   flow.Viewport
	FitView    bool
	FitPadding float64
	// FitMinZoom and FitMaxZoom limit the zoom that fitting chooses, as React Flow's
	// fitViewOptions do, and zero leaves it to MinZoom and MaxZoom. With a FitMinZoom a
	// graph that is too long to read when fitted starts at that zoom, from its first
	// nodes, and gestures can still go on to MinZoom.
	FitMinZoom  float64
	FitMaxZoom  float64
	MinZoom     float64
	MaxZoom     float64
	SnapToGrid  bool
	SnapGrid    [2]float64
	Interaction *FlowInteraction
	// ConnectionMode defaults to strict (source handles to target handles).
	ConnectionMode flow.ConnectionMode

	NodeWidth, NodeHeight float64
	// DefaultEdgeType and DefaultEdgeStyle apply to edges that omit them.
	DefaultEdgeType  flow.EdgeType
	DefaultEdgeStyle flow.EdgeStyle
	DefaultMarkerEnd flow.MarkerType
	NodeStyle        *FlowNodeStyle
	NodePainter      FlowNodePainter

	Background       FlowBackground
	BackgroundGap    float64
	HideBackground   bool
	HideControls     bool
	HideMiniMap      bool
	HideHandles      bool
	HideEdgeLabels   bool
	ControlsPosition FlowPanelPosition
	MiniMapPosition  FlowPanelPosition

	Label, Description string
	// OnNodesChange receives the position/selection removals the canvas applies.
	OnNodesChange     func([]flow.NodeChange)
	OnEdgesChange     func([]flow.EdgeChange)
	OnConnect         func(flow.Connection)
	OnNodeClick       func(flow.Node)
	OnNodeDoubleClick func(flow.Node)
	OnEdgeClick       func(flow.Edge)
	OnPaneClick       func()
	OnViewportChange  func(flow.Viewport)
	OnSelectionChange func(nodes []flow.Node, edges []flow.Edge)
	OnNodeDrag        func(flow.Node)
	OnNodeDragStop    func(flow.Node)
	IsValidConnection func(flow.Connection, []flow.Node, []flow.Edge) bool
}
```

FlowProps konfiguriert einen Flow. Knoten und Kanten sind anwendungseigene Werte; der Konstruktor kopiert die Slices. Callbacks werden auf der UI-Goroutine ausgeführt.

### FlowNodeStyle

```go
type FlowNodeStyle struct {
	Background, Border, Text, Muted, Accent, Selection        color.NRGBA
	Radius, BorderWidth, FontSize, DescriptionSize, BadgeSize float64
	Shadow                                                    bool
}
```

FlowNodeStyle bestimmt das Erscheinungsbild der standardmäßigen Knotenkarte. Felder mit Nullwert erhalten die Werte des aktiven Themes.

### FlowBackground

```go
type FlowBackground string
```

FlowBackground wählt das Muster der Graph-Zeichenfläche aus.

```go
const (
	FlowBackgroundDots  FlowBackground = "dots"
	FlowBackgroundLines FlowBackground = "lines"
	FlowBackgroundNone  FlowBackground = "none"
)
```

### Flow

```go
type Flow struct {
	Element Element
	// contains filtered or unexported fields
}
```

Flow verwaltet eine Flow-Komponente und ihre Controller-Methoden. Alle Methoden müssen auf der UI-Goroutine ausgeführt werden. Element bindet den Flow in ein normales Layout ein.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlow` mit einem beliebigen der oben genannten Namen aus.
