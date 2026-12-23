---
title: "树视图"
description: "树视图用于显示文件夹及其文件等层级结构。分支可通过箭头或键盘展开和折叠，每一行都可以包含图标、低调显示的详细信息和徽标。"
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Go 项目的树视图，其中 cmd 和 internal 文件夹已展开，带有文件图标，每个名称后显示文件大小，并且 server 文件处于选中状态" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Go 项目的树视图，其中 cmd 和 internal 文件夹已展开，带有文件图标，每个名称后显示文件大小，并且 server 文件处于选中状态" width="808" height="389">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其用于窗口树接受该值的任何位置。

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

NewTreeView 是可展开的树。Options.ID 会被 id 替换。使用 Into 访问其\*TreeView。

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

TreeNode 使用稳定的 ID 和父级 ID，而不是指针。同级节点保持输入顺序。Branch 允许在子节点加载之前展开空节点。禁用的节点仍然可见，但用户无法选择或展开它们。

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

TreeView 是一个单选树，只有一个键盘 Tab 停靠点。无论节点数量多少，它都只绘制视口内的行。所有方法都必须在 UI goroutine 上调用。请在其他位置加载子节点，再使用 SetNodes 发布它们。

#### 方法

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt 查找 UI 坐标中某个点下方的行。

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds 返回某行在 UI 坐标中的位置，无论该行是否已滚动到视图中。对于已折叠分支内的行，它返回 false。

```go
func (t *TreeView) Select(id string) error
```

Select 显示并选中节点，但不调用 OnSelect。传入空值会清除选择。祖先节点会静默展开；OnExpand 仅报告用户操作。

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop 显示拖放操作的落点。零值不显示任何内容。

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded 更改分支状态，但不调用 OnExpand。折叠时会保留选择，并将隐藏的键盘焦点移到最近的可见祖先节点。

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked 还会将这些行绘制为选中状态，用于多项选择。树本身不会选择它们：Selected 仍是键盘移动所基于的唯一节点。

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes 以原子方式替换整个节点森林，并尽可能按 ID 保留选择和展开状态。无效输入不会更改当前树。它不会调用操作回调。输入会被复制。

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree 一次性替换节点和已展开的分支，但不调用 OnExpand。不在 expanded 中的分支会被折叠。

```go
func (t *TreeView) State() TreeViewState
```


要在终端中阅读此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView`。
