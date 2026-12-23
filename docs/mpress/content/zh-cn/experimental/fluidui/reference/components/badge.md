---
title: "徽章"
description: "徽章是一种小型胶囊形标签，用一两个词标记状态、数量等信息。其变体决定外观，色调则根据含义为其着色。"
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="第一行是四个徽章：默认、次要、轮廓和破坏性；第二行是三个带色调的徽章：绿色的“已发货”、琥珀色的“审核中”和紫色的“Beta”" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="第一行是四个徽章：默认、次要、轮廓和破坏性；第二行是三个带色调的徽章：绿色的“已发货”、琥珀色的“审核中”和紫色的“Beta”" width="485" height="134">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，你可以将其放在窗口树中任何接受该元素的位置。

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variant 用于选择控件的外观。其零值等同于 Default。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### Tone

```go
type Tone string
```

Tone 是组件的命名颜色，独立于其 Variant，例如 Success 徽章、Warning 警告框、Purple 切换控件和 Muted 文本。每种色调都有浅色值和深色值，并从当前主题中选取。若要使用自定义颜色，请使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是主题的破坏性颜色，也就是各套浅色和深色皮肤中 Destructive 按钮所用的颜色。它适用于错误状态，例如失败任务的 StatusDot。Tones 不会列出该色调，因为 Variant Destructive 已经能让控件呈现这种外观。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是主题中较低调的文本颜色，每套皮肤均有浅色值和深色值。它用于文本和排版，不提供可应用于控件的强调色。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone 使用命名强调色为元素重新着色。Badge、Button、Toggle、ToggleGroup、Alert、Checkbox、Switch、Radio、Slider、Progress、Text 和 Typography 均支持该属性。

要在终端中阅读此 API，请使用上述任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`。
