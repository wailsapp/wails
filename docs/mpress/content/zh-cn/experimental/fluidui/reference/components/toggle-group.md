---
title: "切换按钮组"
description: "切换按钮组是由一排相关的切换按钮组成的控件。默认情况下，同一时间只能有一个按钮处于开启状态，类似单选按钮；启用 Multiple 后，则可以有任意数量的按钮同时开启。"
slug: "experimental/fluidui/reference/components/toggle-group"
sourcePath: "experimental/fluidui/reference/components/toggle-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-group-dark.webp?theme=dark" alt="一排三个相连的带轮廓图标切换按钮：左对齐（已按下并着色）、居中和右对齐；其下方显示“对齐方式：左对齐”；第二排为粗体、斜体和下划线，其中粗体和斜体已按下" width="439" height="217">
<img src="/assets/fluidui/reference/toggle-group-light.webp?theme=light" alt="一排三个相连的带轮廓图标切换按钮：左对齐（已按下并着色）、居中和右对齐；其下方显示“对齐方式：左对齐”；第二排为粗体、斜体和下划线，其中粗体和斜体已按下" width="439" height="217">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func toggleGroupExample() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// A single-choice group behaves like a set of radio buttons.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status,
		// Multiple lets several be on at once.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant:  fluidui.Outline,
			Multiple: true,
			Values:   []string{"bold", "italic"},
			Options: []fluidui.Choice{
				{Value: "bold", Text: "Bold"},
				{Value: "italic", Text: "Italic"},
				{Value: "underline", Text: "Underline"},
			},
		}))
}
```

## API

### NewToggleGroup

```go
func NewToggleGroup(props ToggleGroupProps) Element
```

### ToggleGroupProps

```go
type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice 描述保留式选择组中的一个值。

### Variant

```go
type Variant string
```

Variant 用于选择控件的外观。其零值等同于 Default。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggleGroup`。
