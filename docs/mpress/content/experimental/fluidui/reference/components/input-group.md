---
title: "Input group"
description: "An input group joins an input with text and buttons at its edges, such as a URL prefix or a submit button, so they read as one control."
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="One joined control with the text https:// on the left, an input with the placeholder example.com, and a Go button on the right, above the line Type an address" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="One joined control with the text https:// on the left, an input with the placeholder example.com, and a Go button on the right, above the line Type an address" width="588" height="147">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("address-status", "Type an address", fluidui.TextProps{})
	return fluidui.NewFlex("input-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup("address",
			fluidui.NewInputGroupAddon("address-start", fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("scheme", "https://")),
			fluidui.NewInput("address-input", fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon("address-end", fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("go", "Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(id string, children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(id string, options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(id, text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(id, text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup`, with any name above.
