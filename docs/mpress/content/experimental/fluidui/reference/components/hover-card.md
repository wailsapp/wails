---
title: "Hover card"
description: "A hover card previews what a link or name points to when the pointer rests on it, and closes when the pointer leaves. It is for extra detail that a person can skip."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="A line reading Released by and a link @wails, with an open card below the link titled The Wails team and a short description" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="A line reading Released by and a link @wails, with an open card below the link titled The Wails team and a short description" width="399" height="230">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex("hover-card-example", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("by", "Released by", fluidui.TextProps{}),
		fluidui.NewButton("author", "@wails", fluidui.ButtonProps{Variant: fluidui.Link}),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard("author-card", fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(id string, props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions attaches a nonmodal preview to an existing widget. Nil delays use Radix's 700ms open and 300ms close defaults; a pointer to zero is immediate. Nil SideOffset is 4px. Side and Align default to bottom/center. Bounds.W defaults to 256px and Bounds.H is content-derived. Parent defaults to the anchor's parent, preserving modal ownership while the card itself escapes ancestor clipping. Text/Content form a selectable title/body. Arbitrary child widgets are supported but, like Radix HoverCard, are excluded from sequential Tab navigation.

Manual is for a card a person asks for: the pointer and focus on the anchor do nothing, and it opens and closes through OpenHoverCard and CloseHoverCard. It stays nonmodal, so a press outside it and Escape still close it, and the press goes on to what it landed on. AlignOffset moves the card along the anchor's edge.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard opens immediately without moving focus or interrupting a pointer gesture. Use pointer/focus events and StepHoverCards for the configured delays.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard dismisses immediately. A stationary pointer/focus does not reopen a dismissed preview; leaving and entering the anchor starts a fresh delay.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard`, with any name above.
