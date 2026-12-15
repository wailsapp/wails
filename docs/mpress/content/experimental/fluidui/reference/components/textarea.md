---
title: "Textarea"
description: "A textarea is a multi-line text field. It scrolls when the text outgrows it and can let the user drag its corner to resize it."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="A labelled Message textarea with placeholder text and a resize corner, and a line saying 0 characters under it" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="A labelled Message textarea with placeholder text and a resize corner, and a line saying 0 characters under it" width="588" height="274">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("message-count", "0 characters", fluidui.TextProps{})
	return fluidui.NewFlex("textarea-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("message-label", "Message").For("message"),
		fluidui.NewTextarea("message", fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(id string, props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea`, with any name above.
