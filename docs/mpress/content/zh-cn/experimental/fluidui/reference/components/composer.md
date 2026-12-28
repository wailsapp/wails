---
title: "消息编辑器"
description: "消息编辑器是供用户输入消息的文本框。按 Enter 发送，按 Shift+Enter 换行；它还可以显示提示、忙碌状态和禁用状态。它不保留历史记录，也不启动任何传输。"
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="一个消息框，占位文本为“撰写回复”，带有关于 Enter 和 Shift+Enter 的提示以及“发送”按钮，下方还有一行状态信息" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="一个消息框，占位文本为“撰写回复”，带有关于 Enter 和 Shift+Enter 的提示以及“发送”按钮，下方还有一行状态信息" width="828" height="236">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型值的位置。

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer 用于构建消息编辑器。生成的 ID 分别为“\<id>::input”、“\<id>::submit”和“\<id>::hint”。使用 Into 可访问其\*Composer。

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps 用于配置多行消息编辑器。Value 是初始草稿。Disabled 会禁用编辑和提交；Busy 会使草稿仍可编辑，但禁用提交，并将提交操作标记为忙碌状态。

按 Enter 提交，按 Shift+Enter 插入换行符；OnKey 可以在应用这些默认行为之前接管其他按键。OnSubmit 接收移除首尾空白后的草稿；如果消息编辑器为空或不可用，则不会调用它。该组件不会清空草稿，也不会启动任何传输。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer`，并使用上面的任意名称。
