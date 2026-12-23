---
title: "标签"
description: "标签是控件的可见名称。通过 For 将标签与控件关联后，点击标签会使控件获得焦点，并将标签用作控件的无障碍名称。"
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="空文本输入框上方的“电子邮件地址”标签，输入框的占位符为 name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="空文本输入框上方的“电子邮件地址”标签，输入框的占位符为 name@example.com" width="475" height="134">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受此类元素的位置。

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For 使 Label 成为具有指定 ID 的控件的标题：按下标签会使控件获得焦点；对于 Checkbox、Switch、Radio 或 Toggle，还会将其激活，效果如同点击控件本身。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel`，并使用上文中的任意名称。
