---
title: "按钮"
description: "使用指针、Enter 或 Space 按下按钮时，按钮会执行操作。它提供六种变体，可以带图标，也可以仅显示图标。"
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="七个按钮：默认、次要、轮廓、幽灵、破坏性、以彩色文本显示的链接，以及一个变暗的已禁用按钮；随后是一行带图标的按钮，以及一行说明某个按钮被按下次数的文字" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="七个按钮：默认、次要、轮廓、幽灵、破坏性、以彩色文本显示的链接，以及一个变暗的已禁用按钮；随后是一行带图标的按钮，以及一行说明某个按钮被按下次数的文字" width="772" height="270">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该值的位置。

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton 创建一个以 text 为标签的按钮；使用指针、Enter 或 Space 按下该按钮时，会运行 props.OnClick。启用 IconOnly 后，text 将用作工具提示及屏幕阅读器读出的名称。

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps 用于配置操作。Trigger 打开叠加层或切换可折叠区域；CloseTarget 关闭叠加层。OnClick 在激活后运行。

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

IconSlots 在组件文本的前后组合 Lucide 图标。这是在组件中放置图标的首选方式：这些图标是有类型的 lucide.Icon 值，会在代码编译时进行检查。Element.Icon(name) 使用字符串名称实现相同效果，NewIcon 则创建一个独立显示的图标。图标的大小、间距、状态颜色和禁用状态不透明度由组件控制。对于仅显示图标的控件，请在 ButtonProps 或 ToggleProps 上设置 IconOnly。Options 会覆盖图标的颜色或描边，但不会改变标签的外观。与 Renderer.DrawIcon 一样，有类型的图标需要 GPU IconBackend。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`，并使用上面的任意名称。
