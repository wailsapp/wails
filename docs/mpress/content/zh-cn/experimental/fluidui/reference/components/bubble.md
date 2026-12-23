---
title: "气泡"
description: "气泡是包围聊天消息的圆角形状。它有多种变体，位于行的任意一端，并可包含由用户切换的回应。"
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="一个显示“中午吃午饭”的已接收气泡，以及右侧一个带有“赞”回应并显示计数 2 的已发送气泡" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="一个显示“中午吃午饭”的已接收气泡，以及右侧一个带有“赞”回应并显示计数 2 的已发送气泡" width="828" height="281">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func bubbleExample() fluidui.Element {
	status := fluidui.NewText("React to a message", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewBubble("Lunch at noon?", fluidui.BubbleProps{Variant: fluidui.BubbleSecondary}),
		fluidui.NewBubble("Sounds good, see you there.", fluidui.BubbleProps{
			End: true,
			Reactions: []fluidui.BubbleReaction{
				{Label: "Like", Count: 2, OnChange: func(on bool) { status.Widget.Text = fmt.Sprintf("Liked: %t", on) }},
			},
		}),
		status)
}
```

## API

### NewBubble

```go
func NewBubble(text string, props BubbleProps, children ...Element) Element
```

### BubbleProps

```go
type BubbleProps struct {
	Variant   BubbleVariant
	End       bool
	Reactions []BubbleReaction
}
```

### BubbleVariant

```go
type BubbleVariant string
```

```go
const (
	BubblePrimary     BubbleVariant = ""
	BubbleSecondary   BubbleVariant = "secondary"
	BubbleMuted       BubbleVariant = "muted"
	BubbleTinted      BubbleVariant = "tinted"
	BubbleOutline     BubbleVariant = "outline"
	BubbleGhost       BubbleVariant = "ghost"
	BubbleDestructive BubbleVariant = "destructive"
)
```

### BubbleReaction

```go
type BubbleReaction struct {
	Label    string
	Count    int
	Selected bool
	OnChange func(bool)
}
```

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble`。
