---
title: "Flex"
description: "A flex container lays its children out in a row or a column, with a gap between them, and shares out the free space. It is the building block of most layouts and wraps, aligns and justifies like CSS flexbox."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="A release card: a row with the title Release 2.4 and Share and Publish buttons at the right, a wrapped row of tags, a rule, and a footer with a date at the left and a size at the right" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="A release card: a row with the title Release 2.4 and Share and Publish buttons at the right, a wrapped row of tags, a rule, and a footer with a date at the left and a size at the right" width="829" height="219">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex("release", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex("release-header", fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("release-title", "Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("share", "Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("publish", "Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex("release-tags", fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("tag-1", "performance", fluidui.Secondary),
			fluidui.NewBadge("tag-2", "accessibility", fluidui.Secondary),
			fluidui.NewBadge("tag-3", "windows", fluidui.Outline),
			fluidui.NewBadge("tag-4", "macos", fluidui.Outline),
			fluidui.NewBadge("tag-5", "linux", fluidui.Outline),
			fluidui.NewBadge("tag-6", "breaking change", fluidui.Destructive)),
		fluidui.NewSeparator("release-rule"),
		// Justify spreads the free space between the items.
		fluidui.NewFlex("release-footer", fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("release-date", "Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("release-size", "18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(id string, style FlexStyle, children ...Element) Element
```

NewFlex arranges its children with the existing flex layout engine.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle supplies both container properties and item properties. FlexKind arranges its children; other widget kinds use only item properties. Width and Height are border-box lengths. Auto minimum dimensions are zero. Shrink's zero value means 1; NoShrink explicitly disables shrinking. No external engine, Rust, Cgo or additional native library is used by layout.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Length's zero value is auto. Percent uses values such as Percent(50), not .5.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex`, with any name above.
