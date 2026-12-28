---
title: "網格"
description: "網格會將其子項目排列在對齊的列與欄中，軌道可採固定大小、比例大小或內容大小。子項目可以從指定的儲存格開始，並跨越多個欄或列。"
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="一列中有三張等寬的卡片，分別為「訪客」、「訂單」和「營收」，每張都顯示一個大數字；其下方另有第四張「摘要」卡片，包含一行文字並橫跨整個寬度" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="一列中有三張等寬的卡片，分別為「訪客」、「訂單」和「營收」，每張都顯示一個大數字；其下方另有第四張「摘要」卡片，包含一行文字並橫跨整個寬度" width="828" height="387">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何可接受此項目的位置。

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

GridStyle 指定明確定義的軌道，以及由自動配置建立的軌道。Columns 為空時，會從一欄開始。未指定的列會依其內容調整大小。JustifyItems 會水平對齊子項目；Flex.AlignItems 則會垂直對齊。Dense 會填補先前留下的空位；預設行為則會保留向前閱讀的順序。

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack 描述固定大小、內容大小或比例大小的軌道。Min 是以邏輯像素為單位的下限。零值會依內容調整大小。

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

GridCell 的起始位置以一為基準；零表示自動配置。跨度為零表示一條軌道，而 -1 會延伸至明確定義軸的末端。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`。
