---
title: "提示输入框"
description: "提示输入框是用户与智能体聊天时使用的编辑器。它会随着用户输入而增高，可以带有用于显示提示或选择模型的页脚；智能体工作时，其“发送”按钮会变为“停止”。"
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="一个多行提示输入框，占位文本为“让助手更改某些内容”，底部带有提示和“发送”按钮，下方还有一行状态信息" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="一个多行提示输入框，占位文本为“让助手更改某些内容”，底部带有提示和“发送”按钮，下方还有一行状态信息" width="828" height="237">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受此类对象的位置。

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput 是一个聊天编辑器：带边框的输入字段会随文本增高，下方是一行 Footer 元素和“发送”按钮；Busy 时则显示“停止”按钮。BindValue 像绑定 Textarea 的文本一样绑定该字段的文本，BindEnabled 用于启用整个编辑器。使用 Into 访问其\*PromptInput：

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps 用于配置 PromptInput，即用户与智能体聊天时使用的编辑器。Value 是初始草稿，Placeholder 在输入框为空时显示。SubmitLabel 和 StopLabel 用于设置按钮名称，默认分别为“发送”和“停止”。MinRows 和 MaxRows 限制输入字段的高度，默认分别为2行和10行：输入字段会随输入内容增高，达到上限后便可滚动。

按 Enter 提交，按 Shift+Enter 换行。仅当文本不全是空白、编辑器既非 Busy 状态也未禁用，并且当前没有正在进行的输入法组合输入时，才能提交。因此，用于确认组合输入的 Enter 只会确认该输入。提交时，输入字段会被清空，OnSubmit 会收到去除首尾空白后的文本。Busy 时，“发送”按钮会变为“停止”按钮；点击该按钮会调用 OnStop。此时仍可编辑草稿。文本每次发生变化时都会调用 OnChange，包括提交时清空文本。Footer 是按钮左侧的一行元素，可用于显示提示或模型选择器。

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput 等同于先调用 NewPromptInput，再调用 AddTree。

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput 是带有“发送”和“停止”按钮的多行编辑器。它使用工具包的 textarea 进行编辑，因此文本选择、剪贴板、撤销和输入法的行为与其他文本字段相同。

#### 方法

```go
func (p *PromptInput) Busy() bool
```

Busy 报告智能体是否正在工作，从而决定显示“停止”而非“发送”。

```go
func (p *PromptInput) Focus() error
```

Focus 将键盘焦点置于输入字段中；除非该字段已获得键盘焦点，否则插入点会位于草稿末尾。

```go
func (p *PromptInput) Root() *Widget
```

Root 返回编辑器的边框。

```go
func (p *PromptInput) SetBusy(busy bool)
```

智能体工作时，SetBusy 会将“发送”切换为“停止”，工作结束后再切换回来。如果被替换的按钮拥有键盘焦点，焦点会移至“停止”按钮；切换回来时，焦点则移回输入字段。

```go
func (p *PromptInput) SetValue(value string)
```

SetValue 替换草稿，并将插入点置于草稿末尾。随后会调用 OnChange，并更新已绑定的 Ref。

```go
func (p *PromptInput) Submit() bool
```

Submit 的行为与按 Enter 相同：除非编辑器处于 Busy 状态、已禁用或为空，否则它会清空输入字段，并以去除首尾空白后的文本调用 OnSubmit。它会报告是否执行了提交。

```go
func (p *PromptInput) Value() string
```

Value 返回原样输入的草稿，包括首尾空白。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput`，并使用上面的任一名称。
