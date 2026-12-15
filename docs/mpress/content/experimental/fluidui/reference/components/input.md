---
title: "Input"
description: "An input is a single-line text field. It reports every change, can show a placeholder, and can be marked invalid."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="A text input labelled Your name with the placeholder Ada Lovelace, a greeting line under it, and a labelled Email input holding ada@example outlined in red as invalid" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="A text input labelled Your name with the placeholder Ada Lovelace, a greeting line under it, and a labelled Email input holding ada@example outlined in red as invalid" width="503" height="268">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("greeting", "Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex("input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("name-label", "Your name").For("name"),
		fluidui.NewInput("name", fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}),
		greeting,
		fluidui.NewLabel("email-label", "Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput("email", fluidui.InputProps{Value: "ada@example", Invalid: true}))
}
```

## API

### NewInput

```go
func NewInput(id string, props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput`, with any name above.
