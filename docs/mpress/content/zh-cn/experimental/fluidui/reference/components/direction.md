---
title: "方向"
description: "方向容器用于设置其内部所有内容的阅读方向。从右到左会镜像行、内边距、对齐方式和文本，使阿拉伯语或希伯来语界面从右侧开始布局。"
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="一个从右到左的表单：右侧是阿拉伯语的用户名标签，文本字段中有阿拉伯语占位文本，保存和取消两个按钮也使用阿拉伯语，并从右边缘开始排列" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="一个从右到左的表单：右侧是阿拉伯语的用户名标签，文本字段中有阿拉伯语占位文本，保存和取消两个按钮也使用阿拉伯语，并从右边缘开始排列" width="807" height="200">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型值的位置。

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection 设置继承的视觉流向和逻辑对齐方式。它会保留调用方持有的组件和样式；有效样式在布局期间派生。嵌套的方向容器会覆盖其父容器的方向。

### Direction

```go
type Direction string
```

Direction 为支持方向设置的组件提供继承的视觉流向。空值表示继承；根容器如果没有覆盖方向，则使用 LeftToRight。它还会设置文本方向，并镜像逻辑弹性布局的内缩、内边距、外边距、行流向和对齐方式。嵌套的方向容器会覆盖其祖先容器的方向。

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection`。
