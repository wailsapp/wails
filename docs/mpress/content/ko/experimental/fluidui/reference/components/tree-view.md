---
title: "트리 뷰"
description: "트리 뷰는 파일 폴더와 같은 계층 구조를 표시합니다. 화살표나 키보드로 분기를 열고 닫을 수 있으며, 각 행에는 아이콘, 눈에 띄지 않는 세부 정보 및 배지를 표시할 수 있습니다."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="cmd 및 internal 폴더가 열려 있고 파일 아이콘과 각 이름 뒤의 파일 크기가 표시되며 server 파일이 선택된 Go 프로젝트 트리" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="cmd 및 internal 폴더가 열려 있고 파일 아이콘과 각 이름 뒤의 파일 크기가 표시되며 server 파일이 선택된 Go 프로젝트 트리" width="808" height="389">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리가 이를 받는 곳이면 어디든 배치할 수 있습니다.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView는 확장 가능한 트리입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*TreeView에 접근합니다.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode는 포인터 대신 안정적인 ID와 부모 ID를 사용합니다. 형제 노드는 입력 순서를 유지합니다. Branch를 사용하면 자식이 로드되기 전에 빈 노드를 확장할 수 있습니다. 비활성화된 노드는 계속 표시되지만 사용자가 선택하거나 확장할 수 없습니다.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView는 키보드 탭 정지점이 하나인 단일 선택 트리입니다. 노드 수와 관계없이 뷰포트의 행만 그립니다. 모든 메서드는 UI 고루틴에서 실행해야 합니다. 다른 곳에서 자식을 로드하고 SetNodes로 반영합니다.

#### 메서드

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt은 UI 좌표의 한 지점 아래에 있는 행을 찾습니다.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds는 화면 안으로 스크롤되었는지와 관계없이 UI 좌표에서 행의 위치를 나타냅니다. 닫힌 분기 안의 행이면 false입니다.

```go
func (t *TreeView) Select(id string) error
```

Select는 OnSelect를 호출하지 않고 노드를 표시 영역으로 가져와 선택합니다. 빈 값은 선택을 해제합니다. 상위 노드는 콜백 없이 열리며, OnExpand는 사용자 동작만 보고합니다.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop은 드래그한 항목이 놓일 위치를 표시합니다. 제로 값이면 아무것도 표시하지 않습니다.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded는 OnExpand를 호출하지 않고 분기의 상태를 변경합니다. 분기를 접으면 선택은 유지하면서 숨겨진 키보드 포커스를 가장 가까운 표시 상태의 상위 노드로 이동합니다.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked는 여러 항목을 선택한 것처럼 지정된 행도 선택된 상태로 그립니다. 트리가 이 행들을 선택하는 것은 아닙니다. Selected는 키보드 이동의 기준이 되는 단일 항목으로 유지됩니다.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes는 포리스트를 원자적으로 교체하며, 가능한 경우 ID를 기준으로 선택 및 확장 상태를 유지합니다. 입력이 유효하지 않으면 현재 트리를 변경하지 않습니다. 동작 콜백은 호출하지 않습니다. 입력은 복사됩니다.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree는 OnExpand를 호출하지 않고 노드와 열려 있는 분기를 한 번에 교체합니다. expanded에 없는 분기는 닫힙니다.

```go
func (t *TreeView) State() TreeViewState
```


터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView`을 실행합니다.
