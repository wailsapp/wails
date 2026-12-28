---
title: "大纲视图"
description: "大纲视图用于显示一棵大型树，其节点由你按需提供，例如文档中的元素。折叠的节点显示摘要，展开的节点显示其结束行。"
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="HTML 文档的大纲，其中 html、body 和 main 均已展开，每个元素都绘制为标签，下方一行指明当前选中的元素" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="HTML 文档的大纲，其中 html、body 和 main 均已展开，每个元素都绘制为标签，下方一行指明当前选中的元素" width="417" height="237">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView 是由文档节点组成的树；当各行进入视野时，它会从 Source 读取节点，因此无论节点数量多少都能保持快速响应。Options.ID 会被 id 替换。使用 Into 访问其\*OutlineView。

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource 按稳定 ID 为大纲按需提供节点。展开节点时才会请求其子节点，因此大型树的开销取决于已展开的部分。

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow 是大纲为单个节点绘制的内容。

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView 与 NewOutlineView 和 AddTree 一样，会向 UI 添加一个大纲视图。

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView 是一棵虚拟化树，其行由带颜色的等宽文本片段组成，并包含结束行和折叠摘要，效果如同标记检查器显示文档。所有方法都必须在 UI goroutine 上调用。

#### 方法

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll 会将一个节点及其后代展开至 depth 层（0：仅该节点），且不调用 OnExpand。

```go
func (t *OutlineView) Expanded() []string
```

Expanded 列出所有已展开的节点，顺序不定。

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh 重新读取源，并按 ID 保留展开状态和选中项。

```go
func (t *OutlineView) Reveal(id string)
```

Reveal 展开节点的祖先节点，并滚动至该节点所在行使其进入视野，同时保持选中项不变。

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds 是节点所在行在视口中的矩形区域。

```go
func (t *OutlineView) RowID(index int) string
```

RowID 返回指定行索引对应的节点（结束行返回其所属节点）。

```go
func (t *OutlineView) Select(id string)
```

Select 会显示一个节点（展开其祖先节点）并将其选中，且不调用 OnSelect；"" 会清除选择。

```go
func (t *OutlineView) Selected() string
```

Selected 是所选节点的 ID（"" 表示未选择）；Hovered 是指针下方节点的 ID。

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded 展开或折叠一个节点，且不调用 OnExpand。

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights 使用带底色的行标记节点（搜索匹配项）。

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource 替换节点源并重新构建各行；如果新源仍包含相应 ID，则保留这些 ID 的展开状态和选中状态。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView`，并使用上面的任意名称。
