---
title: "Field"
description: "A field groups a control with its label, description and validation message, and marks a required control explicitly."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Three fields: Email with a required asterisk, an input and a description under it; Username with an input outlined in red and a red message under it; and Notifications with a switch beside its label" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Three fields: Email with a required asterisk, an input and a description under it; Username with an input outlined in red and a red message under it; and Notifications with a switch beside its label" width="532" height="411">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex("field-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField("email-field", fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput("email", fluidui.InputProps{Placeholder: "name@example.com"})),
		// Error shows the message and marks the control invalid.
		fluidui.NewField("username-field", fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput("username", fluidui.InputProps{Value: "ab"})),
		fluidui.NewField("notify-field", fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch("notify", fluidui.SwitchProps{Checked: true})))
}
```

## API

### NewField

```go
func NewField(id string, props FieldProps, control Element) Element
```

NewField labels a control and puts its description and validation message beneath it, connected for assistive technology. Pressing the label focuses the control. A non-empty Error marks the control invalid and shows the message; Required adds an asterisk to the label and keeps room for the message, so the layout does not move when one appears. Horizontal puts the label beside the control.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps connects a visible label, description and validation message to a control. Required is displayed explicitly rather than by colour alone.

### NewFieldError

```go
func NewFieldError(id, message string) Element
```

NewFieldError creates a validation message in the theme's destructive colour, hidden while it is empty.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`, with any name above.
