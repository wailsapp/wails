---
title: "Custom drawing"
description: "A custom element paints itself: NewCustom takes a function that draws with the Renderer into the space the layout gives it. Use it for a shape no component draws. It has no size of its own, so give it one, and take colours from the Renderer's Theme so it follows light and dark. The Renderer is public but may change."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Three labelled bars, Storage, 72% used, Memory, 35% used and Battery, 90% left, each a rounded grey track filled in the accent colour to that share" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Three labelled bars, Storage, 72% used, Memory, 35% used and Battery, 90% left, each a rounded grey track filled in the accent colour to that share" width="459" height="229">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom retains a custom paint callback within the normal layout, clipping and opacity system. Renderer methods use the selected rendering backend.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom`, with any name above.
