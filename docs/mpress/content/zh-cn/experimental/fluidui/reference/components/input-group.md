---
title: "输入组"
description: "输入组将输入框与其两侧的文本和按钮组合在一起，例如 URL 前缀或提交按钮，使它们呈现为一个控件。"
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="一个组合控件，左侧是文本 https://，中间是占位符为 example.com 的输入框，右侧是 Go 按钮；控件下方有一行文字“输入地址”" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="一个组合控件，左侧是文本 https://，中间是占位符为 example.com 的输入框，右侧是 Go 按钮；控件下方有一行文字“输入地址”" width="588" height="147">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup`。
