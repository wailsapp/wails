---
title: "バブル"
description: "バブルは、チャットメッセージを囲む角丸の形状です。複数のバリエーションがあり、行の左右いずれかの端に配置され、ユーザーが切り替えられるリアクションを表示できます。"
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="「正午にランチ」と書かれた受信バブルと、右側にある送信バブル。送信バブルには、件数 2 を示す「いいね」リアクションが付いています" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="「正午にランチ」と書かれた受信バブルと、右側にある送信バブル。送信バブルには、件数 2 を示す「いいね」リアクションが付いています" width="828" height="281">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウツリーがこれを受け取る任意の場所に配置できます。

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

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble` を実行します。
