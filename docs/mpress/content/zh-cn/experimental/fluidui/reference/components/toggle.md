---
title: "切换按钮"
description: "切换按钮在按下后会保持按下状态，直到再次按下。它适用于粗体文本等开关选项，并会报告每次状态变化。"
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="一行三个带轮廓的切换按钮：粗体、斜体（已按下）和仅显示图标的下划线；其下方有一行文字，显示粗体已关闭" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="一行三个带轮廓的切换按钮：粗体、斜体（已按下）和仅显示图标的下划线；其下方有一行文字，显示粗体已关闭" width="368" height="137">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots 将 Lucide 图标组合到组件文本的前后。这是在组件中放置图标的首选方式：图标是带类型的 lucide.Icon 值，会在编译代码时进行检查。Element.Icon(name) 可通过字符串名称实现相同效果，而 NewIcon 用于创建独立显示的图标。组件负责管理尺寸、间距、状态颜色和禁用状态下的不透明度。对于仅显示图标的控件，请在 ButtonProps 或 ToggleProps 上设置 IconOnly。Options 只会覆盖图标的颜色或描边，不会覆盖标签的外观。与 Renderer.DrawIcon 一样，带类型的图标需要 GPU IconBackend。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle`，并使用上面的任意名称。
