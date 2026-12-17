---
title: "Force graph"
description: "A force graph draws a relationship graph. Nodes push apart and edges pull together until the layout settles. The user can drag to pan, scroll to zoom and pick a node, and groups get their own colours."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="A graph of seven Go packages as coloured circles joined by lines, with the server package selected and a line below naming it" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="A graph of seven Go packages as coloured circles joined by lines, with the server package selected and a line below naming it" width="828" height="516">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("graph-status", "Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex("graph-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph creates a graph element. Initial data is validated and laid out when the element is added; invalid data makes AddTree return an error.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps configures a relationship graph. Label and Description are used for the accessible group name and instructions. Colors optionally overrides the theme chart palette used for groups. HideLabels removes node labels while retaining the accessible name and hover/selection labels.

Pointer: drag empty space to pan; scroll over the graph to zoom around the pointer; click a node to select it. Keyboard: arrows move selection to the nearest node in that direction, Home/End jump to an end, Enter/Space activates the selected node, and Escape clears selection or resets the view.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode is one application-owned node. ID must be nonempty and unique. Label defaults to ID. Group selects a palette colour; Color overrides it. Radius is in unscaled layout units (0 uses ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge connects two node IDs. ID and Label are optional. Weight scales the spring strength (0 uses 1); Width overrides the edge stroke width.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph retains a graph component and its controller methods. All methods belong on the UI goroutine. The Element mounts the graph in a normal layout.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph`, with any name above.
