---
title: "警告"
description: "警告是页面中的横幅，用于向读者传达信息，包含标题、说明和图标。破坏性变体用于显示错误。"
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="两个带边框的横幅：一个显示“更改已保存”及其说明，另一个以红色破坏性样式显示“无法连接”" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="两个带边框的横幅：一个显示“更改已保存”及其说明，另一个以红色破坏性样式显示“无法连接”" width="828" height="296">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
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

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`，并使用上述任意名称。
