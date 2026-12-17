---
title: "Icon"
description: "An icon draws one glyph from the built-in Lucide set as a crisp line drawing. It takes the theme's text colour unless you give it another, and scales to whatever size you set."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Four icons in a row: a magnifying glass, a red heart, a thin-stroked gear, and a larger star" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Four icons in a row: a magnifying glass, a red heart, a thin-stroked gear, and a larger star" width="302" height="115">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex("icon-example", fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon("search", lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon("heart", lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon("settings", lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}),
		fluidui.NewIcon("big", lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(id string, glyph lucide.Icon, options IconOptions) Element
```

NewIcon shows one Lucide icon on its own. Its natural size is 24×24. To put an icon inside a button, toggle or similar, give the component IconSlots instead. Element.Icon(name) takes a string name and suits names known only at run time.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions follows Lucide's SVG defaults: round caps/joins, no fill except upstream filled details, and a stroke width of 2 viewBox units.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon`, with any name above.
