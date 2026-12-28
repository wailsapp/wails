---
title: "推理"
description: "推理行显示模型在回答前的思考内容。它可以折叠起来；当模型仍在思考时，它会显示“思考中”并带有微光动画。"
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="两个推理行：一个已展开的“思考内容”行，其中包含两段 Markdown；另一个仍在运行的“思考中”行" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="两个推理行：一个已展开的“思考内容”行，其中包含两段 Markdown；另一个仍在运行的“思考中”行" width="796" height="249">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该对象的位置。

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning 是代理时间线中用于显示模型推理的行。折叠时，它只占一行：先显示大脑图标；Active 时显示带微光动画的“思考中”，完成后则显示“思考内容”；随后以无格式的柔和文本显示推理内容的开头，并截断以适应可用空间；最后显示一个 V 形图标。使用指针、Enter 键或空格键可将其展开，在标签下方以柔和颜色的 Markdown 显示推理内容。较长的推理内容会在受限高度内滚动；当它处于 Active 且已展开状态时，会始终让最新文本保持可见，除非读者已向上滚动进行阅读。BindOpen 可展开或折叠它。使用 Into 可访问它的\*Reasoning：

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps 用于配置 Reasoning 行。Text 是模型的 Markdown 格式推理内容。Active 表示模型仍在思考：此时该行显示“思考中”并带有微光动画；不再处于 Active 状态后则显示“思考内容”。Open 使其初始处于展开状态。当用户展开或折叠它时，会调用 OnOpenChange。

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning 表示代理时间线中模型的思考内容：默认显示为一行不突出的文本，展开后可查看全部内容。

#### 方法

```go
func (c *Reasoning) Active() bool
```

Active 报告模型是否仍在思考。

```go
func (c *Reasoning) AppendText(delta string)
```

当模型以流式方式输出推理内容时，AppendText 将增量文本添加到推理内容末尾。

```go
func (c *Reasoning) Open() bool
```

Open 报告该行是否显示完整的推理内容。

```go
func (c *Reasoning) Root() *Widget
```

Root 返回该行的可折叠微件。

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive 设置模型是否仍在思考：思考时显示带微光动画的“思考中”，否则显示“思考内容”。非活动状态的行不会请求任何帧。

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen 像用户操作一样展开或折叠该行，因此会调用 OnOpenChange。

```go
func (c *Reasoning) SetText(text string)
```

SetText 替换推理内容。

```go
func (c *Reasoning) Text() string
```

Text 返回 Markdown 格式的推理内容。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning`，并使用上面的任意名称。
