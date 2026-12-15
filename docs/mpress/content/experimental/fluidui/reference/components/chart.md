---
title: "Chart"
description: "A chart plots numbers as lines, areas, bars, pie, donut and radial charts, or a treemap. It has axes, a legend and tooltips, and the user can pick a value with the pointer or the keyboard."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="A bar chart of monthly visits for six months, with a blue Web bar and a second Mobile bar for each month, a legend, and a line below it" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="A bar chart of monthly visits for six months, with a blue Web bar and a second Mobile bar for each month, a legend, and a line below it" width="800" height="459">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("chart-status", "Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex("chart-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart("visits", fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(id string, props ChartProps) Element
```

NewChart owns a copy of the dataset and renders native GPU chart geometry.

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions describes categorical data. Line, area and grouped bar charts accept multiple series. Pie, donut and radial charts accept one nonnegative series; Colors optionally supplies a color per category. A radial chart shows each value as a concentric progress arc against Max (or the largest value). Treemap charts use Nodes instead of Labels and Series, tiling hierarchical values into nested rectangles.

Cartesian domains include zero unless Min/Max override the bounds. Axes, legends and tooltips are visible by default. Selection is updated on click or keyboard navigation; hover is temporary. Change carries ChartSelection, or nil when Escape clears selection. Options and data must not be mutated during Draw.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries maps one value to each ChartOptions.Labels entry. An omitted color uses the theme palette; DarkColor optionally overrides Color in dark mode.

### ChartType

```go
type ChartType string
```

ChartType selects a native chart geometry. The zero value is a line chart.

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode is one rectangle in a ChartTreemap hierarchy. Key must be nonempty and unique across the tree; Label defaults to Key. A leaf's nonpositive Value and its rectangle are omitted. A branch is sized by the sum of its children, or by its own Value when that is larger, leaving the difference as unlabelled space. Color and DarkColor tint the node and its descendants unless a descendant supplies its own colour.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection identifies an actual value, not a screen coordinate. The indices are authoritative; labels and Value are refreshed from the dataset. Treemap selections additionally carry the node Key and its root-to-node Path.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart`, with any name above.
