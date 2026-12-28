---
title: "Sprechblase"
description: "Eine Sprechblase ist die abgerundete Form um eine Chatnachricht. Sie ist in mehreren Varianten verfügbar, befindet sich an einem der beiden Enden der Zeile und kann Reaktionen enthalten, die der Benutzer umschaltet."
slug: "experimental/fluidui/reference/components/bubble"
sourcePath: "experimental/fluidui/reference/components/bubble.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/bubble-dark.webp?theme=dark" alt="Eine empfangene Sprechblase mit dem Text „Mittagessen um zwölf“ und rechts eine gesendete Sprechblase mit einer „Gefällt mir“-Reaktion und der Anzahl 2" width="828" height="281">
<img src="/assets/fluidui/reference/bubble-light.webp?theme=light" alt="Eine empfangene Sprechblase mit dem Text „Mittagessen um zwölf“ und rechts eine gesendete Sprechblase mit einer „Gefällt mir“-Reaktion und der Anzahl 2" width="828" height="281">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBubble` mit einem beliebigen der obigen Namen aus.
