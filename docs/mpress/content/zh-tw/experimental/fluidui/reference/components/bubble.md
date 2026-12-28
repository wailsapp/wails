---
title: "對話泡泡"
description: "對話泡泡是包圍聊天訊息的圓角形狀。它有數種變體，位於訊息列的任一端，並可顯示由使用者切換的表情回應。"
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="一個內容為「中午吃午餐」的接收對話泡泡，以及右側一個帶有「讚」表情回應並顯示計數 2 的已傳送對話泡泡" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="一個內容為「中午吃午餐」的接收對話泡泡，以及右側一個帶有「讚」表情回應並顯示計數 2 的已傳送對話泡泡" width="828" height="281">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹狀結構中任何接受此項目的位置。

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

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble`。
