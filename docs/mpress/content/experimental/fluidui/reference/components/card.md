---
title: "Card"
description: "A card is a bordered surface that groups related content. With a title, description or actions it gets a header over a hairline, and everything else sits beneath."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="A card titled Team plan with a Popular badge at its right, a description, a price, a line about seats and a Choose plan button" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="A card titled Team plan with a Popular badge at its right, a description, a price, a line about seats and a Choose plan button" width="588" height="324">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard("plan", fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("tag", "Popular", fluidui.Secondary)}},
		fluidui.NewText("price", "$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("seats", "Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("choose", "Choose plan", fluidui.ButtonProps{})).
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(id string, props CardProps, children ...Element) Element
```

NewCard is a container: its children participate in layout and interaction.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps controls the card's header and content layout.

With a Title, Description or Actions the card has a header: the title, the description in muted text below it and the actions at its end, over a hairline. Nil Layout then lays the content out in a column with 16px padding and an 8px gap; without a header, in a column with 24px padding and a 16px gap. A supplied layout is used as written.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard`, with any name above.
