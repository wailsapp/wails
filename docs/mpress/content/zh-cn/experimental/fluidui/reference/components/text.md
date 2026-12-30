---
title: "文本"
description: "文本使用皮肤的正文字体显示一串文字。它会按给定宽度换行；如果指定截断，则保持单行并以省略号结尾。"
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="三行文本：一个普通句子、一行字号较大且加粗的文字，以及一行以省略号截断的长文本" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="三行文本：一个普通句子、一行字号较大且加粗的文字，以及一行以省略号截断的长文本" width="698" height="161">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps 用于设置 Text 的样式。Text 会按布局分配给它的宽度换行，其高度取决于换行后的行数；能够容纳的文本只占一行，宽度与文本本身相同。

### TextAlign

```go
type TextAlign uint8
```

TextAlign 控制 Text 的每一行在其宽度范围内的水平位置。零值表示起始边；对于从右到左的文本，起始边是右侧。

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

要在终端中阅读此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText`。
