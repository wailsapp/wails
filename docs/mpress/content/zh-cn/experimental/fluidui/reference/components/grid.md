---
title: "网格"
description: "网格将其子项放置在对齐的行和列中，轨道可以是固定、按比例或由内容决定大小。子项可以从指定的单元格开始，并跨越多个列或行。"
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="一行排列的三张等宽卡片，分别是 Visitors、Orders 和 Revenue，每张都显示一个大号数字；其下方是第四张卡片 Summary，包含一行文字，横跨整个宽度" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="一行排列的三张等宽卡片，分别是 Visitors、Orders 和 Revenue，每张都显示一个大号数字；其下方是第四张卡片 Summary，包含一行文字，横跨整个宽度" width="828" height="387">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle 指定显式轨道以及自动放置所生成的轨道。Columns 为空时从一列开始。缺失的行按其内容确定大小。JustifyItems 在水平方向对齐子项；Flex.AlignItems 在垂直方向对齐。Dense 会填补前面的空隙；默认值保持向前的阅读顺序。

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack 描述固定、由内容决定大小或按比例的轨道。Min 是以逻辑像素为单位的下限。零值按内容确定大小。

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell 的起始位置从一开始计数；零表示自动放置。跨度为零表示一条轨道，-1 则延伸到显式轴的末端。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`，并使用上面的任意名称。
