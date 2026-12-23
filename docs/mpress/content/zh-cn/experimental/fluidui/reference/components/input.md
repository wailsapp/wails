---
title: "输入框"
description: "输入框是单行文本字段。它会报告每次更改，可以显示占位文本，也可以标记为无效。"
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="一个标签为“您的姓名”、占位文本为“Ada Lovelace”的文本输入框，其下方有一行问候语；另有一个标签为“电子邮件”、内容为 ada@example 的输入框，以红色轮廓标示为无效" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="一个标签为“您的姓名”、占位文本为“Ada Lovelace”的文本输入框，其下方有一行问候语；另有一个标签为“电子邮件”、内容为 ada@example 的输入框，以红色轮廓标示为无效" width="503" height="268">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该类型值的位置。

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

要在终端中阅读此 API，请使用上方任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput`。
