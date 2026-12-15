---
title: "Direction"
description: "A direction container sets the reading direction of everything inside it. Right-to-left mirrors rows, padding, alignment and text, so an interface in Arabic or Hebrew flows from the right."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="A right-to-left form: an Arabic label for user name at the right, a text field with Arabic placeholder text, and two buttons, Save and Cancel in Arabic, starting at the right edge" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="A right-to-left form: an Arabic label for user name at the right, a text field with Arabic placeholder text, and two buttons, Save and Cancel in Arabic, starting at the right edge" width="807" height="200">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection("rtl", fluidui.RightToLeft,
		fluidui.NewFlex("rtl-form", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("rtl-label", "اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput("rtl-name", fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex("rtl-actions", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("rtl-save", "حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("rtl-cancel", "إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(id string, direction Direction, children ...Element) Element
```

NewDirection sets inherited visual flow and logical alignment. It preserves caller-owned widgets/styles; effective styles are derived during layout. Nested direction containers override their parent's direction.

### Direction

```go
type Direction string
```

Direction supplies inherited visual flow to components that support it. The empty value inherits; a root without an override uses LeftToRight. It also sets text direction and mirrors logical flex insets, padding, margins, row flow and alignment. Nested direction containers override their ancestors.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection`, with any name above.
