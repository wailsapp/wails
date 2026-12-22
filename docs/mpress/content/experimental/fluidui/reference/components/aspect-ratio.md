---
title: "Aspect ratio"
description: "An aspect ratio box keeps its height in proportion to its width, so a video or a picture holds its shape at any size. Its child fills it if the child uses .Fill()."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="A card with the text 16 : 9, wider than it is tall, in proportion 16 to 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="A card with the text 16 : 9, wider than it is tall, in proportion 16 to 9" width="503" height="308">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio`, with any name above.
