---
title: "Bubble"
description: "A bubble is the rounded shape around a chat message. It comes in several variants, sits at either end of the row, and can carry reactions the user toggles."
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="A received bubble saying Lunch at noon, and a sent bubble on the right with a Like reaction showing the count 2" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="A received bubble saying Lunch at noon, and a sent bubble on the right with a Like reaction showing the count 2" width="828" height="281">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func bubbleExample() fluidui.Element {
	status := fluidui.NewText("bubble-status", "React to a message", fluidui.TextProps{})
	return fluidui.NewFlex("bubbles", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewBubble("received", "Lunch at noon?", fluidui.BubbleProps{Variant: fluidui.BubbleSecondary}),
		fluidui.NewBubble("sent", "Sounds good, see you there.", fluidui.BubbleProps{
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
func NewBubble(id, text string, props BubbleProps, children ...Element) Element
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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble`, with any name above.
