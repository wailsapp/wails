---
title: "字段"
description: "字段将控件与其标签、说明和验证消息组合在一起，并明确标示必填控件。"
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="三个字段：Email 带有必填星号、输入框及其下方的说明；Username 带有红色轮廓的输入框及其下方的红色消息；Notifications 的标签旁有一个开关" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="三个字段：Email 带有必填星号、输入框及其下方的说明；Username 带有红色轮廓的输入框及其下方的红色消息；Notifications 的标签旁有一个开关" width="532" height="411">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField 为控件添加标签，并将说明和验证消息置于控件下方，同时建立辅助技术所需的关联。按下标签会使控件获得焦点。非空的 Error 会将控件标记为无效并显示消息；Required 会在标签上添加星号并为消息预留空间，避免消息出现时布局发生移动。Horizontal 会将标签置于控件旁边。

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps 将可见标签、说明和验证消息与控件关联起来。Required 会明确显示必填状态，而不是仅通过颜色表示。

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError 使用主题的破坏性操作颜色创建验证消息，并在消息为空时将其隐藏。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`，并使用上面的任意名称。
