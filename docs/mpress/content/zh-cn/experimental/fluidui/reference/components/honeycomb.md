---
title: "蜂窝图"
description: "蜂窝图以六边形网格的形式在每个图块中显示一个值，颜色按数值由低到高变化，并提供图例和悬停时显示图块名称的工具提示。用户可以使用指针或方向键选择图块，并按 Enter 或空格键将其激活。可以为其提供 Colors 或 ColorMap，否则它将使用主题的图表颜色。"
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="带标题的六边形图块网格，每个城市对应一个图块，各图块显示该城市的订单数，并根据该数值以从浅紫色到深紫色的色调着色，下方带有范围从18到95的图例" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="带标题的六边形图块网格，每个城市对应一个图块，各图块显示该城市的订单数，并根据该数值以从浅紫色到深紫色的色调着色，下方带有范围从18到95的图例" width="737" height="471">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型值的位置。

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

NewHoneycomb 将值绘制为六边形图块图表，颜色按数值由低到高变化，并提供图例、悬停工具提示以及可通过键盘移动的选择项。它持有这些图块的副本。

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

HoneycombProps 用于配置 NewHoneycomb。Label 和 Description 为辅助技术提供图表名称；Label 默认使用标题。OnChange 监听新的选择，OnClear 监听选择清除，OnActivate 监听在所选图块上按下 Enter 或空格键。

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
	// contains filtered or unexported fields
}
```

HoneycombOptions 描述数据驱动的六边形图块图表。设置 ColorMap 时使用它将值映射为颜色，否则使用 Colors；若两者均未设置，则使用主题的图表调色板。Colors 被视为由低到高的渐变，并采用线性插值。Min/Max 可选择性地覆盖该值域。默认主题调色板在深色模式下会反转，使较大的值保持明亮。

将鼠标悬停在图块上会显示其详细信息；单击或使用键盘导航会更新 Selection 并触发 Change 事件。按 Enter/Space 会触发 Commit。Tiles 为空时会呈现明确的空状态。在 Draw 期间不得修改 Options 和数据。

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile 表示六边形图块布局中的一个值。Key 必须唯一且非空；Label 默认使用 Key。Color 和 DarkColor 可选择性地覆盖此图块的值颜色映射。Alpha 值为零表示“使用映射”。

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection 通过数据集索引标识一个图块。Key、Label 和 Value 会从数据集中刷新，因此绝不会携带过期的应用值。

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection 返回指定蜂窝图 id 中选定的图块，而不是指针下的图块；未选择任何图块时返回 false。

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection 选择指定蜂窝图 id 中索引为 index 的图块，并在选择发生变化时发出 Change。传入 -1可清除选择。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb`，并使用上面的任意名称。
