---
title: "플로"
description: "플로는 워크플로 빌더, 파이프라인, 다이어그램을 위한 노드 편집기입니다. 사용자는 노드를 드래그하고 캔버스를 이동 및 확대·축소하며 핸들 사이에 선을 그릴 수 있고, 노드와 에지는 코드에서 관리합니다. 노드 및 에지 유형에는 flow 패키지를 사용합니다."
slug: "experimental/fluidui/reference/components/flow"
sourcePath: "experimental/fluidui/reference/components/flow.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flow-dark.webp?theme=dark" alt="점선 배경의 워크플로 캔버스에서 Webhook 노드가 Validate 및 Save 노드에 연결되고, 두 노드 모두 Notify 노드에 연결되어 있으며, 화살표와 레이블이 한 줄에 표시된 모습" width="817" height="414">
<img src="/assets/fluidui/reference/flow-light.webp?theme=light" alt="점선 배경의 워크플로 캔버스에서 Webhook 노드가 Validate 및 Save 노드에 연결되고, 두 노드 모두 Notify 노드에 연결되어 있으며, 화살표와 레이블이 한 줄에 표시된 모습" width="817" height="414">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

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

NewFlow는 플로 요소를 생성합니다. 데이터가 유효하지 않으면 AddTree가 오류를 반환합니다.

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

FlowProps는 플로를 구성합니다. 노드와 에지는 애플리케이션이 소유하는 값이며, 생성자는 슬라이스를 복사합니다. 콜백은 UI 고루틴에서 실행됩니다.

### FlowNodeStyle

```go
type FlowNodeStyle struct {
	Background, Border, Text, Muted, Accent, Selection        color.NRGBA
	Radius, BorderWidth, FontSize, DescriptionSize, BadgeSize float64
	Shadow                                                    bool
}
```

FlowNodeStyle은 기본 노드 카드의 모양을 정의합니다. 값이 0인 필드에는 활성 테마의 값이 적용됩니다.

### FlowBackground

```go
type FlowBackground string
```

FlowBackground는 그래프 캔버스 패턴을 선택합니다.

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

Flow는 플로 컴포넌트와 해당 컨트롤러 메서드를 유지합니다. 모든 메서드는 UI 고루틴에서 실행해야 합니다. Element는 일반 레이아웃에 플로를 마운트합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 지정하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlow`을 실행하세요.
