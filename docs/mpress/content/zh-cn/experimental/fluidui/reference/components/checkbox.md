---
title: "复选框"
description: "复选框表示开启或关闭的选择。它也可以处于不确定状态，用于表示子项仅部分被选中的父项。"
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="三个带标签的复选框：“接受条款和条件”未选中，“向我发送产品资讯”已选中，“全选”显示短横线以表示不确定状态；下方是一个灰显的“继续”按钮" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="三个带标签的复选框：“接受条款和条件”未选中，“向我发送产品资讯”已选中，“全选”显示短横线以表示不确定状态；下方是一个灰显的“继续”按钮" width="371" height="240">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox`，并使用上面的任意名称。
