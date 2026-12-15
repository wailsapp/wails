---
title: "Separator"
description: "A separator is a thin line that divides content, across a column or between neighbours in a row. Give it a height of one pixel to run across, or a width of one and a height to stand between items."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="A heading and tagline, a horizontal line, and below it three links, Docs, Source and Blog, divided by short vertical lines" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="A heading and tagline, a horizontal line, and below it three links, Docs, Source and Blog, divided by short vertical lines" width="503" height="189">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex("separator-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("name", "Wails", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("tagline", "Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator("rule").WithHeight(fluidui.Px(1)),
		fluidui.NewFlex("links", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("docs", "Docs", fluidui.TextProps{}),
			fluidui.NewSeparator("divider").WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("source", "Source", fluidui.TextProps{}),
			fluidui.NewSeparator("divider-2").WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("blog", "Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator(id string) Element
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator`, with any name above.
