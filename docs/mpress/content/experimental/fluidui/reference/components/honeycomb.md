---
title: "Honeycomb"
description: "A honeycomb shows one value per tile as a grid of hexagons, coloured from low to high, with a legend and a tooltip that names the tile on hover. The user can select a tile with the pointer or the arrow keys, and Enter or Space activates it. Give it Colors or a ColorMap, or it takes the theme's chart colours."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="A titled grid of hexagonal tiles, one per city, each showing its number of orders and shaded from light to deep purple by that number, with a legend from 18 to 95 below" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="A titled grid of hexagonal tiles, one per city, each showing its number of orders and shaded from light to deep purple by that number, with a legend from 18 to 95 below" width="737" height="471">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb draws values as a hexagonal tile chart, coloured from low to high, with a legend, a tooltip on hover, and a selection the keyboard can move. It owns a copy of the tiles.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps configures NewHoneycomb. Label and Description name the chart for assistive technology; Label defaults to the title. OnChange hears a new selection, OnClear a cleared one, and OnActivate Enter or Space on the selected tile.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	Hover                               *HoneycombSelection
}
```

HoneycombOptions describes a data-driven hexagonal tile chart. Values are mapped to colours using ColorMap when set, otherwise Colors, otherwise the theme chart palette. Colors are treated as a low-to-high gradient with linear interpolation. Min/Max optionally override that value domain. The default theme palette reverses in dark mode so larger values stay bright.

Hover shows temporary details; click or keyboard navigation updates Selection with a Change event. Enter/Space emits Commit. Empty Tiles render an explicit empty state. Options and data must not be mutated during Draw.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile is one value in a hexagonal tile layout. Key must be unique and nonempty; Label defaults to Key. Color and DarkColor optionally override the value colour mapping for this tile. A zero alpha means "use the mapping".

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection identifies one tile by dataset index. Key, Label and Value are refreshed from the dataset, so they never carry stale application values.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection returns the selected tile of the honeycomb id, not the one under the pointer, and false when none is selected.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection selects the tile at index in the honeycomb id, and emits Change when that differs. Pass -1 to clear the selection.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb`, with any name above.
