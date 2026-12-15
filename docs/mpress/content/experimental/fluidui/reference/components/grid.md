---
title: "Grid"
description: "A grid places its children in rows and columns that line up, with fixed, fractional or content-sized tracks. A child can start in a given cell and span several columns or rows."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Three equal cards in a row, Visitors, Orders and Revenue, each with a large number, and a fourth card, Summary with a line of text, spanning the full width beneath them" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Three equal cards in a row, Visitors, Orders and Revenue, each with a large number, and a fourth card, Summary with a line of text, spanning the full width beneath them" width="828" height="387">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(id, fluidui.CardProps{Title: title}, fluidui.NewText(id+"-value", value, fluidui.TextProps{Size: 22, Weight: 600}))
	}
	return fluidui.NewGrid("stats", fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard("summary", fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("summary-text", "Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(id string, style GridStyle, children ...Element) Element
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

GridStyle specifies explicit tracks and the tracks made by auto placement. An empty Columns starts with one column. Missing rows size to their content. JustifyItems aligns children horizontally; Flex.AlignItems aligns vertically. Dense fills earlier holes; the default preserves forward reading order.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack describes a fixed, content-sized or fractional track. Min is a lower bound in logical pixels. The zero value sizes to content.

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

GridCell uses one-based starts; zero means automatic placement. A zero span means one track, and -1 extends to the end of the explicit axis.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`, with any name above.
