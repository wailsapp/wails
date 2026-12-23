---
title: "虚拟网格"
description: "虚拟网格以容得下的列数显示大量大小相同的卡片，并在窗口大小改变时重新换行。与虚拟列表一样，它只绘制屏幕上的卡片，因此即使集合包含数千项，也能保持快速响应。"
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="照片卡片网格，每张卡片都有彩色预览和文件名，其中一张卡片已选中，下方一行说明选中的是哪一张" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="照片卡片网格，每张卡片都有彩色预览和文件名，其中一张卡片已选中，下方一行说明选中的是哪一张" width="827" height="516">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid 是一个仅绘制可见卡片的响应式网格。Options.ID 会被 id 替代。使用 Into 可访问其\*VirtualGrid。

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions 用于配置仅绘制视口内各行的响应式网格。卡片大小相同，会随视口大小变化自动换列，并通过稳定的项目 ID 寻址。应用程序保存数据，并逐张绘制卡片，因此十万张卡片的集合所需开销不会超过其视口范围。

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem 是 VirtualGrid 中的一张卡片。ID 必须唯一且非空：它是项目在更新过程中的稳定标识，因此替换集合或调整集合顺序后，选中状态和焦点仍会保留在同一张卡片上。Data 对网格而言是不透明的；应用程序的 Paint 回调可使用它来渲染卡片。

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState 是传递给卡片绘制器的卡片状态信息。

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid 添加一个响应式虚拟化卡片网格。

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid 是一个按需绘制统一卡片、支持单选和键盘导航的网格。列会随视口自动重排。所有方法都必须在 UI goroutine 上调用。

键盘操作：方向键用于在网格中移动（Left/Right 每次移动一张卡片，Up/Down 每次移动一行）；Home/End 跳转到第一张和最后一张卡片；Page Up/Down 每次移动一个视口所含的行数；Enter 用于激活，Space 用于选择。

#### 方法

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt 返回窗口坐标中指定点下方的卡片（若没有则返回 ""）。

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds 返回卡片在视口中的矩形区域（卡片位于视口外时为空）。

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal 滚动网格，使卡片进入视口。

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select 按 ID 选择卡片并使其进入视口；传入 "" 会清除选择。它不会调用 OnSelect。

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems 替换集合；如果选中项、焦点项和悬停项的 ID 仍然存在，则保留其对应状态。它不会调用回调。无效或重复的 ID 会使网格保持不变，并返回错误。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid`，并使用上面的任意名称。
