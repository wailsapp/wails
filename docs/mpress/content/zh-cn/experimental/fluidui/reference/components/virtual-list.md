---
title: "虚拟列表"
description: "虚拟列表用于滚动浏览很长的行列表。数据由你保存，每次绘制一行，并且只绘制屏幕上的行，因此十万行的开销不会超过十几行。"
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="使用等宽字体显示的可滚动编号日志行列表，下方有一行文字说明当前是哪一行" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="使用等宽字体显示的可滚动编号日志行列表，下方有一行文字说明当前是哪一行" width="826" height="427">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList只绘制长列表中可见的行。Options.ID会被id替换。使用Into访问其\*VirtualList。

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions用于配置只绘制可见行的列表。各行通过索引寻址；应用程序保存数据，绘制器每次绘制一行，因此十万行列表的开销不会超过其视口。

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState是传递给行绘制器的行状态信息。

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList是一个按需绘制统一行的单选列表，支持键盘导航。所有方法都必须在UI goroutine上调用。

#### 方法

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal滚动列表，将指定行移入视口。

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt返回窗口坐标中指定点下方的行；没有对应行时返回-1。

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds返回某一行在视口中的矩形范围（该行位于视口外时为空）。

```go
func (l *VirtualList) Select(index int)
```

Select选择并显示指定行（传入-1会清除选择），但不调用OnSelect。

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount更改行数；如果当前选中的行仍然存在，则保留选择。它不会调用回调。

要在终端中阅读此API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList`，并使用上面的任意名称。
