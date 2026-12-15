# Workflows: a native React Flow port

FluidUI includes a Go port of React Flow's graph model, path geometry and canvas
interactions. One graph can be rendered two ways:

- [`fluidui.NewFlow`](../../../pkg/fluidui/flow_widget.go) draws it natively through the GPU
  UI canvas, with a mini-map, zoom controls, panning, node dragging, box
  selection, handles and connections.
- [`flow.HTML`](../../../pkg/fluidui/flow/html.go) serializes the same nodes and edges to
  deterministic HTML/SVG. The optional ASMR integration renders that document
  with the HTML renderer; see
  [`integrations/asmr/flow.go`](../integrations/asmr/flow.go).

The implementation is a port, not a wrapper: the graph model, viewport,
handles, Bézier/smooth-step path algorithms, change helpers and connection
validation live in the dependency-free [`flow`](../../../pkg/fluidui/flow) package. The native
painter and HTML serializer both consume that package, so edge routing and
handle placement stay identical.

The native gallery mounts a workflow panel under **Data & structure**; launch
it directly with:

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -section workflow
# bounded GPU capture of that section:
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -section workflow -capture workflow.png
```

## Native flow

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

pipeline := fluidui.NewFlow("pipeline", fluidui.FlowProps{
    FitView: true, FitPadding: .06,
    Nodes: []flow.Node{
        {ID: "trigger", Position: flow.XYPosition{X: 0, Y: 100},
            Data: flow.NodeData{Label: "Webhook", Description: "Incoming event", Icon: "zap", Badge: "EVENT"}},
        {ID: "store", Position: flow.XYPosition{X: 300, Y: 100},
            Data: flow.NodeData{Label: "Postgres", Description: "orders.upsert", Icon: "database"}},
    },
    Edges: []flow.Edge{
        {ID: "trigger-store", Source: "trigger", Target: "store", MarkerEnd: flow.MarkerArrowClosed},
    },
    OnConnect: func(connection flow.Connection) {
        pipeline.AddEdge(connection) // application owns the edge list
    },
})
pipeline.Element.Widget.Parent = "pipeline::body"
pipeline.Element.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
if err := view.AddTree(pipeline.Element); err != nil {
    return err
}
```

`OnConnect` is emitted after a successful strict-mode drag. Add the edge in the
callback (as above) or let the canvas add it by omitting `OnConnect`. `AddEdge`
rejects duplicates. The controller also exposes `SetData`, `SetNodes`,
`SetEdges`, `SetViewport`, `FitView`, `ZoomIn`, `ZoomOut`, `SelectNodes`,
`SelectEdges`, `DeleteSelected`, `NodeScreenRect`, `EdgePath` and
`ScreenToFlowPosition`.

### Painting and data

The default node card reads `flow.NodeData` (`Label`, `Description`, `Badge`,
`Icon`, `Accent`) and draws the badge, accent rail, icon tile and text at the
current zoom. Icon names include `zap`, `code`, `database`, `cloud`, `globe`,
`settings`, `workflow`, `bot`, `server`, `layers` and `sparkles`.

For custom cards, set `NodePainter`:

```go
NodePainter: func(r *fluidui.Renderer, node flow.Node, bounds fluidui.Rect, view fluidui.FlowNodeView) {
    r.Shadow(bounds, 10, 12, color.NRGBA{A: 60})
    r.Fill(bounds, 10, r.Theme.Card)
    r.Border(bounds, 10, 1, r.Theme.Border)
    r.Clip(bounds, 10, func() {
        r.Text(bounds.Inset(12), node.ID, 13, 600, r.Theme.Foreground, false)
    })
},
```

`view` reports `Selected`, `Hovered`, `Dragging`, `Connected`, `Connecting`,
`Target` and `Zoom`. Bounds are screen coordinates, so a painter that draws text
must scale its font sizes by `view.Zoom`. `NodeStyle` overrides the default
card's colors, radius and font sizes without replacing its layout.

### Interactions and geometry

`DefaultFlowInteraction` enables drag-to-pan, wheel zoom, node dragging,
connection handles, click selection and Delete. Edit a copy to disable a
gesture. `PanOnScroll`, `SelectionOnDrag`, `SnapToGrid`/`SnapGrid`, and
`ConnectionModeLoose` are available. `ControlsPosition` and `MiniMapPosition`
accept `FlowPanelTopLeft`, `FlowPanelTopRight`, `FlowPanelBottomLeft` and
`FlowPanelBottomRight`.

Keyboard: `+`/`-` zoom, `0`/`F` fit, arrows pan, `Delete`/`Backspace` remove the
selection, `Ctrl`/`Cmd+A` selects all and `Escape` cancels a connection or clears
the selection. The canvas is an accessible group with a live node/edge/selection
summary.

## Flow Studio demo

[`cmd/flow-studio`](../cmd/flow-studio/README.md) is a standalone showcase built
on the public APIs. It combines the live canvas with a node palette, a live card
inspector, FluidUI theme switching, versioned JSON save/load and a static HTML
export.

```sh
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -dark=false
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -capture flow-studio.png
CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio -file pipeline.flow.json -load
```

The app writes a workflow to the path in its sidebar (default:
`flow-studio.workflow.json`). `Ctrl+S` saves, `Ctrl+O` loads and `Ctrl+E`
exports `flow.HTML`. Saves are atomic and versioned; loads validate node, edge
and selection references before changing the live graph. The inspector edits the
selected card's title, description, badge, icon and accent in place. The demo's
save format stores the standard `flow.NodeData`, not arbitrary node payloads;
applications with custom data should supply their own conversion.

## HTML rendering

`flow.HTML` returns a complete, script-free document. Node cards are absolutely
positioned `div`s, edges are sampled SVG polylines with polygon arrowheads, and
labels are HTML elements so the output does not depend on SVG text support.
The document uses the subset of CSS ASMR implements.

```go
document := flow.HTML(nodes, edges, flow.HTMLOptions{
    Width: 1200, Height: 800,
    Theme: flow.LightHTMLTheme(),
    ShowControls: true,
    ShowMinimap: true,
    ShowHandles: true,
    Animated: true,
})
```

A zero `Viewport.Zoom` fits the node bounds. `flow.DarkHTMLTheme()` matches
FluidUI's navy palette; `LightHTMLTheme()` matches the warm cream palette. The
HTML renderer rebases negative graph coordinates and keeps the supplied
viewport translation.

The ASMR integration exposes `asmrui.RenderFlow` (document plus `*image.RGBA`),
`asmrui.FlowDocument` (a parsed `*asmr.Document` for inspection or mutation) and
`asmrui.SaveFlowPNG`:

```go
doc, image := asmrui.RenderFlow(nodes, edges, flow.HTMLOptions{
    Width: 1200, Height: 800, Theme: flow.DarkHTMLTheme(), ShowMinimap: true,
})
```

`fluidui/integrations/asmr/cmd/flow-html` writes a PNG from a sample pipeline:

```sh
cd fluidui/integrations/asmr
python3 prepare.py
CGO_ENABLED=0 go run ./cmd/flow-html -dark -out /tmp/workflow.png
```

## Efficiency

The native canvas is one widget, not one element per node. It culls nodes and
edges against the viewport before drawing, caches resolved edge geometry until
a node/edge change, and draws grid, edges, nodes and handles in that order under
one clip. `FlowState.VisibleNodes`/`VisibleEdges` report what the last paint
submitted; `DeleteSelected` and `SetData` invalidate the geometry cache.
Animated edges use the UI clock and sample their dash pattern in screen space.

Two small renderer primitives were added for this canvas and are generally
useful:

- `Renderer.Clip(bounds, radius, draw)` exposes rounded clipping to custom
  painters without changing layout.
- `Renderer.Stroke(points, width, color)` draws a validated polyline with round
  caps and joins, mapping directly to the native GPU line batch.

## Limits

This port covers the React Flow core and the interactions above. It does not
yet implement parent/sub-flow nodes, `NodeResizer`, `NodeToolbar`,
`ViewportPortal`, custom edge components or the React hook/store API (the Go
controller methods replace hooks). `EdgeSimpleBezier` uses the default Bézier
control points. The HTML renderer is static: it does not include the JavaScript
editing runtime, though the ASMR integration can inspect or mutate the parsed
document.

React Flow is MIT-licensed; the Go path algorithms and model names are derived
from `@xyflow/system` with attribution in the package documentation.
