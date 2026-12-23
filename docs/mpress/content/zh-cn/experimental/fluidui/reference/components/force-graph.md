---
title: "力导向图"
description: "力导向图用于绘制关系图。节点相互排斥，边相互拉近，直至布局稳定。用户可以拖动平移、滚动缩放并选择节点，各组会使用各自的颜色。"
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="由彩色圆形和连线组成的七个 Go 包关系图，其中 server 包已被选中，下方有一行文字标示其名称" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="由彩色圆形和连线组成的七个 Go 包关系图，其中 server 包已被选中，下方有一行文字标示其名称" width="828" height="516">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该类型值的位置。

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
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
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph 创建一个图元素。添加该元素时，会验证初始数据并进行布局；如果数据无效，AddTree 将返回错误。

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

ForceGraphProps 用于配置关系图。Label 和 Description 分别用于无障碍组名称和说明。Colors 可选择性地覆盖用于各组的主题图表调色板。HideLabels 会移除节点标签，但保留无障碍名称以及悬停和选中状态的标签。

指针操作：拖动空白区域可平移；在图上滚动可围绕指针位置缩放；单击节点可将其选中。键盘操作：方向键将选中项移至对应方向上最近的节点，Home/End 跳转至一端，Enter/Space 激活选中的节点，Escape 清除选择或重置视图。

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode 表示一个由应用程序管理的节点。ID 不得为空且必须唯一。Label 默认为 ID。Group 用于选择调色板中的颜色；Color 会覆盖该颜色。Radius 采用未缩放的布局单位（0使用 ForceGraphProps.NodeRadius）。

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge 连接两个节点 ID。ID 和 Label 均为可选项。Weight 用于缩放弹簧强度（0使用1）；Width 会覆盖边的描边宽度。

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph 保存图组件及其控制器方法。所有方法都必须在 UI goroutine 中调用。Element 将图挂载到常规布局中。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph`，并使用上方任意名称。
