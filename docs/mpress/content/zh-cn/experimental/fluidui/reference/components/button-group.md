---
title: "按钮组"
description: "按钮组将相关按钮组合成一个分段控件，并可选择在按钮之间添加分隔线和文本标签。"
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="一排相连的三个次要按钮“列表”“网格”和“看板”，按钮之间有细分隔线；另一组相连的控件包含“缩放”标签和两个仅含图标的按钮；另有一行文字“选择布局”" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="一排相连的三个次要按钮“列表”“网格”和“看板”，按钮之间有细分隔线；另一组相连的控件包含“缩放”标签和两个仅含图标的按钮；另有一行文字“选择布局”" width="322" height="214">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup 将相关按钮组合成一个控件：子项共享边框，并且只有按钮组的外侧边角为圆角。每个按钮仍是独立的 Tab 停靠点，并拥有各自的事件。子项可以是按钮、切换按钮、NewButtonGroupText 标签和 NewButtonGroupSeparator 分隔线；嵌套按钮组会保留自身的连接样式。Vertical 会将它们纵向堆叠。

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions 会连接直接子项的边角和边框。嵌套按钮组之间相隔八像素，并保留其内部子项的连接样式。按钮仍是独立的 Tab 停靠点，并具有常规的点击和键盘事件。

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator 是按钮组中按钮之间的细分隔线，适用于自身样式没有边框可用于分隔的按钮。

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

无论按钮组的方向如何，ButtonGroupSeparatorOptions 默认使用垂直分隔线。要在垂直按钮组中使用分隔线，请设置 Horizontal。

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText 是按钮组内的标签，例如单位，或相邻按钮的说明文字。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup`，并使用上面的任意名称。
