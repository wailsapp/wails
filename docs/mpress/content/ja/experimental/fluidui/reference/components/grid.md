---
title: "グリッド"
description: "グリッドは、固定、比率指定、またはコンテンツに合わせたサイズのトラックを使って、子要素を揃った行と列に配置します。子要素は指定したセルから開始でき、複数の列や行にまたがることもできます。"
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="同じ幅の三枚のカード（Visitors、Orders、Revenue）が一列に並び、それぞれに大きな数字が表示されています。その下に、一行のテキストを表示した四枚目のカード（Summary）が全幅にわたって配置されています" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="同じ幅の三枚のカード（Visitors、Orders、Revenue）が一列に並び、それぞれに大きな数字が表示されています。その下に、一行のテキストを表示した四枚目のカード（Summary）が全幅にわたって配置されています" width="828" height="387">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。これは、ウィンドウのツリーで受け付けられる任意の場所に配置できます。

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

GridStyleは、明示的なトラックと、自動配置によって作られるトラックを指定します。Columnsが空の場合は、一つの列から始まります。指定されていない行は、コンテンツに合わせたサイズになります。JustifyItemsは子要素を水平方向に揃え、Flex.AlignItemsは垂直方向に揃えます。Denseを指定すると、前方の空きを埋めます。既定では、前方への読み順が保たれます。

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrackは、固定、コンテンツに合わせたサイズ、または比率指定のトラックを表します。Minは論理ピクセルでの下限です。ゼロ値の場合は、コンテンツに合わせたサイズになります。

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

GridCellの開始位置は一始まりで、ゼロは自動配置を意味します。スパンがゼロの場合は一つのトラックを意味し、-1は明示的な軸の末尾まで拡張します。

このAPIをターミナルで読むには、`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`を実行します。名前には、上記のいずれかを指定できます。
