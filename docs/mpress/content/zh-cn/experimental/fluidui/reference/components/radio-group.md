---
title: "单选按钮组"
description: "单选按钮组提供多个选项，其中只能选择一个。可使用方向键在选项之间移动，也可禁用单个选项。"
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="四个单选项：Starter（已选择）、Pro、Team 和灰显的 Enterprise；其下方显示“方案：Starter”" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="四个单选项：Starter（已选择）、Pro、Team 和灰显的 Enterprise；其下方显示“方案：Starter”" width="178" height="262">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup 为每个选项提供一个单选控件和一个易读的标签。组状态和键盘导航沿用现有的单选交互模型。

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice 描述保留式选择组中的一个值。

要在终端中查看此 API，请使用上面的任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`。
