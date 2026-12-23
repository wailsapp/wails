---
title: "力導向圖"
description: "力導向圖用於繪製關係圖。節點相互排斥，邊相互拉近，直到版面配置穩定。使用者可以拖曳以平移、捲動以縮放，以及選取節點；各群組會使用不同的顏色。"
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="由彩色圓形表示的七個 Go 套件透過線條連接而成的圖，其中已選取 server 套件，下方並有一行文字標示其名稱" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="由彩色圓形表示的七個 Go 套件透過線條連接而成的圖，其中已選取 server 套件，下方並有一行文字標示其名稱" width="828" height="516">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹狀結構中任何可接受此元素的位置。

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

NewForceGraph 會建立圖表元素。加入此元素時，系統會驗證初始資料並進行版面配置；若資料無效，AddTree 會傳回錯誤。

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

ForceGraphProps 用於設定關係圖。Label 和 Description 分別用作無障礙群組名稱與操作說明。Colors 可選擇性覆寫群組所使用的佈景主題圖表調色盤。HideLabels 會移除節點標籤，但保留無障礙名稱，以及游標懸停和選取時顯示的標籤。

指標操作：拖曳空白處以平移；在圖上捲動，以指標所在位置為中心縮放；按一下節點以選取。鍵盤操作：方向鍵將選取項目移至該方向最近的節點；Home/End 跳至端點；Enter/Space 啟用所選節點；Escape 清除選取項目或重設檢視。

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode 是由應用程式擁有的單一節點。ID 不得為空且必須唯一。Label 預設為 ID。Group 用於選取調色盤顏色；Color 會覆寫該顏色。Radius 以未縮放的版面配置單位表示（0會使用 ForceGraphProps.NodeRadius）。

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge 會連接兩個節點 ID。ID 和 Label 為選填。Weight 會調整彈簧強度（0會使用1）；Width 會覆寫邊的筆畫寬度。

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph 會保留圖表元件及其控制器方法。所有方法都必須在 UI goroutine 上執行。Element 會將圖表掛載至一般版面配置中。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph`。
