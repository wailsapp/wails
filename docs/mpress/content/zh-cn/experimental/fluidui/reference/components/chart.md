---
title: "图表"
description: "图表可将数值绘制为折线图、面积图、条形图、饼图、环形图、径向图或矩形树图。它包含坐标轴、图例和工具提示，用户可使用指针或键盘选择值。"
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="显示六个月每月访问量的条形图，每个月都有一个蓝色的 Web 条和另一个 Mobile 条，并带有图例及其下方的一条线" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="显示六个月每月访问量的条形图，每个月都有一个蓝色的 Web 条和另一个 Mobile 条，并带有图例及其下方的一条线" width="800" height="459">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型值的位置。

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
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
func NewChart(props ChartProps) Element
```

NewChart 持有数据集的副本，并渲染原生 GPU 图表几何图形。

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

ChartOptions 描述分类数据。折线图、面积图和分组条形图接受多个数据系列。饼图、环形图和径向图接受一个非负数据系列；Colors 可选择性地为每个类别提供一种颜色。径向图将每个值显示为相对于 Max（或最大值）的同心进度弧。矩形树图使用 Nodes 而不是 Labels 和 Series，将层级值平铺为嵌套矩形。

除非使用 Min/Max 覆盖边界，否则笛卡尔坐标域包含零。坐标轴、图例和工具提示默认可见。单击或使用键盘导航时会更新选择；悬停状态是临时的。Change 携带 ChartSelection；按 Escape 清除选择时则为 nil。在 Draw 期间不得修改选项和数据。

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries 将一个值映射到 ChartOptions.Labels 中的每个条目。省略颜色时使用主题调色板；DarkColor 可选择性地在深色模式下覆盖 Color。

### ChartType

```go
type ChartType string
```

ChartType 用于选择原生图表几何图形。零值表示折线图。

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

ChartNode 是 ChartTreemap 层级结构中的一个矩形。Key 必须非空且在整棵树中唯一；Label 默认为 Key。叶节点的 Value 非正数时，将省略该值及其矩形。分支的大小由其子节点之和决定；如果自身的 Value 更大，则由该值决定，差额部分留作无标签空间。Color 和 DarkColor 为节点及其后代着色，除非某个后代自行提供颜色。

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection 标识实际值，而非屏幕坐标。索引是权威依据；标签和 Value 会从数据集中刷新。矩形树图的选择还携带节点的 Key 以及从根到该节点的 Path。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart`，并使用上面的任意名称。
