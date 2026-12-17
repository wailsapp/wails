---
title: "Color picker"
description: "A colour picker chooses a colour from a saturation and brightness square and a hue slider, with a hex field and optional alpha. NewColorPicker returns a controller you turn into an element."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="A colour picker with a purple saturation square, a hue slider and a hex field showing 7C3AED, above the line Accent #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="A colour picker with a purple saturation square, a hue slider and a hex field showing 7C3AED, above the line Accent #7C3AED" width="403" height="408">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("accent-status", "Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex("color-picker-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker is a hue, saturation and value picker with a hex field, starting at options.Color. Put it in a tree with Element, or with Widgets for AddTree, and read or set its colour with Color and SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions configures a GPU-painted HSV picker. Alpha enables an opacity ramp and eight-digit hex values. Compact shows a swatch/hex field that opens the picker in a popover. OnChange reports live edits; OnCommit reports a completed pointer gesture, keyboard step, or valid hex edit. Pointer cancel restores the gesture's starting colour without committing it.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker is renderer-independent state for one mounted picker. Widgets binds it to one UI tree. All methods and callbacks use that UI's goroutine.

#### Methods

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue connects the picker to r as a hex colour, both ways, as Element.BindValue does for a control. A picker is not an Element: it reaches the tree through Widgets, so call this once those are registered, on the UI thread. An empty value leaves the colour as it is.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element is the picker as an element to place in a tree like any other, with id as its ID; the picker binds to the UI the tree is added to. Like Widgets, it is for one mounted tree at a time.

```go
func (p *ColorPicker) Open()
```

Open shows a Compact picker's popover below its swatch (or closes it).

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor updates the picker without invoking callbacks. Achromatic colours retain the last hue, so dragging through white or black does not reset it.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets returns parent-before-child definitions for AddTree or Replace. The first widget is a flex container whose position/width may be changed by the caller. Bind each ColorPicker instance to only one mounted tree at a time.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker`, with any name above.
