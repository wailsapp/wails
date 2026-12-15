---
title: "Label"
description: "A label is the visible name of a control. Linking it with For makes a click on the label focus the control and gives the control its accessible name."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="The label Email address above an empty text input with the placeholder name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="The label Email address above an empty text input with the placeholder name@example.com" width="475" height="134">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex("label-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("email-label", "Email address").For("email"),
		fluidui.NewInput("email", fluidui.InputProps{Placeholder: "name@example.com"}))
}
```

## API

### NewLabel

```go
func NewLabel(id, text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For makes a Label act as the caption of the control with the given ID: pressing the label focuses the control and, for a Checkbox, Switch, Radio or Toggle, activates it like a click on the control itself.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel`, with any name above.
