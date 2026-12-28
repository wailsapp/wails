---
title: "计划卡片"
description: "计划卡片会在代理开始工作前，以 Markdown 显示其提出的计划。标题栏中的菜单包含可对计划执行的操作，底部的按钮则允许用户继续规划或着手实施。"
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="一个计划卡片，其中包含标题、三个编号步骤、标题栏中的菜单按钮、“继续规划”和“实施计划”按钮，以及下方的状态行" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="一个计划卡片，其中包含标题、三个编号步骤、标题栏中的菜单按钮、“继续规划”和“实施计划”按钮，以及下方的状态行" width="828" height="362">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard 是一个用于容纳 Markdown 计划的卡片。其标题栏包含“计划”徽章和标题：如果计划包含标题，则使用第一个标题并将其从正文中省略；否则使用“拟议计划”。超过20行或900个字符的长计划初始处于折叠状态，只显示前十行，内容以淡出效果融入卡片；下方的“展开计划”按钮可显示全部内容，“折叠计划”按钮可再次将其折叠。正文可以选中和复制，其中的链接和表格与任何 MarkdownView 中的一样正常工作。使用 Into 访问其\*PlanCard：

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps 用于配置 PlanCard。Text 是 Markdown 格式的计划，例如代理在开始工作前提出的计划。Actions 会填充卡片标题栏中的“⋯”菜单，用于放置可对计划执行的操作，例如复制计划。Buttons 位于卡片底部，用于指定接下来的操作，例如“实施计划”和“继续规划”。OnAction 接收用户所选菜单项或按钮的 Value。Expanded 使长计划初始处于展开状态。

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction 是 PlanCard 底部的按钮，例如“实施计划”。Value 是 OnAction 接收的值，Label 是用户看到的文本；两者都是必需的。Primary 会将其呈现为默认按钮，用于大多数人会选择的操作。

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard 以时间线中的卡片形式呈现代理提出的计划，其中包含标题、Markdown 格式的计划以及用户可对其执行的操作。

#### 方法

```go
func (p *PlanCard) Expanded() bool
```

Expanded 报告是否显示了整个计划。短计划始终完整显示。

```go
func (p *PlanCard) Long() bool
```

Long 报告计划是否长到足以折叠。

```go
func (p *PlanCard) Root() *Widget
```

Root 返回该卡片。

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded 显示整个计划，或将长计划折叠为仅显示开头几行。

```go
func (p *PlanCard) SetText(text string)
```

当流式计划不断增长或修订后的计划到达时，SetText 会替换计划。计划变长后会自动折叠，除非用户已将其展开。

```go
func (p *PlanCard) Text() string
```

Text 返回按原样提供的计划，包括标题。

```go
func (p *PlanCard) Title() string
```

Title 返回计划的标题，即其第一个标题；如果没有，则返回“拟议计划”。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`，并使用上面的任意名称。
