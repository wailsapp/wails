---
title: "Box model"
description: "A box model diagram shows the margin, border, padding and content size of an element as nested boxes, as a browser's developer tools do."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Nested boxes labelled margin, border and padding around a content box of 320 by 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Nested boxes labelled margin, border and padding around a content box of 320 by 96" width="817" height="352">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel("box", &fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(id string, values *BoxModelValues) Element
```

NewBoxModel paints the nested margin, border, padding and content boxes of \*values, which the application updates in place (then invalidates the host). Hovering a ring reports it through OnHover ("margin", "border", "padding", "content" or "") when Hover is set.

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues is what a box-model diagram shows: the used edges, top, right, bottom, left, and the content size. Present is false for an element without a box.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel`, with any name above.
