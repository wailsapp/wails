---
title: "포스 그래프"
description: "포스 그래프는 관계 그래프를 그립니다. 레이아웃이 안정될 때까지 노드는 서로 밀어내고 에지는 서로 끌어당깁니다. 사용자는 드래그하여 이동하고, 스크롤하여 확대하거나 축소하며, 노드를 선택할 수 있습니다. 또한 그룹마다 고유한 색상이 지정됩니다."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="선으로 연결된 색상 원으로 일곱 개의 Go 패키지를 나타낸 그래프. server 패키지가 선택되어 있으며 아래쪽 선에 해당 패키지 이름이 표시되어 있음" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="선으로 연결된 색상 원으로 일곱 개의 Go 패키지를 나타낸 그래프. server 패키지가 선택되어 있으며 아래쪽 선에 해당 패키지 이름이 표시되어 있음" width="828" height="516">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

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

NewForceGraph는 그래프 요소를 생성합니다. 요소가 추가될 때 초기 데이터의 유효성을 검사하고 레이아웃을 배치합니다. 데이터가 유효하지 않으면 AddTree가 오류를 반환합니다.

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

ForceGraphProps는 관계 그래프를 구성합니다. Label과 Description은 접근성 그룹 이름과 안내에 사용됩니다. Colors를 지정하면 그룹에 사용되는 테마 차트 팔레트를 재정의합니다. HideLabels는 접근성 이름과 마우스 오버/선택 레이블은 유지하면서 노드 레이블을 제거합니다.

포인터: 빈 공간을 드래그하면 이동하고, 그래프 위에서 스크롤하면 포인터를 중심으로 확대하거나 축소하며, 노드를 클릭하면 해당 노드를 선택합니다. 키보드: 화살표 키는 해당 방향에서 가장 가까운 노드로 선택을 이동하고, Home/End는 끝으로 이동하며, Enter/Space는 선택한 노드를 활성화하고, Escape는 선택을 해제하거나 보기를 초기화합니다.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode는 애플리케이션이 소유하는 하나의 노드입니다. ID는 비어 있지 않아야 하며 고유해야 합니다. Label의 기본값은 ID입니다. Group은 팔레트 색상을 선택하며, Color는 해당 색상을 재정의합니다. Radius의 단위는 배율이 적용되지 않은 레이아웃 단위입니다(0은 ForceGraphProps.NodeRadius를 사용합니다).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge는 두 노드 ID를 연결합니다. ID와 Label은 선택 사항입니다. Weight는 스프링 강도에 배율을 적용하며(0은 1을 사용합니다), Width는 에지 선의 너비를 재정의합니다.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph는 그래프 컴포넌트와 해당 컨트롤러 메서드를 보유합니다. 모든 메서드는 UI 고루틴에서 실행해야 합니다. Element는 그래프를 일반 레이아웃에 마운트합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph`을 실행하세요.
