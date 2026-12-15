---
title: "Button group"
description: "A button group joins related buttons into one segmented control, with optional separators and text labels between them."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="A joined row of three secondary buttons, List, Grid and Board, with thin separators, a second joined group holding the label Zoom and two icon-only buttons, and a line saying Choose a layout" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="A joined row of three secondary buttons, List, Grid and Board, with thin separators, a second joined group holding the label Zoom and two icon-only buttons, and a line saying Choose a layout" width="322" height="214">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("group-status", "Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex("button-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup("layouts", fluidui.ButtonGroupOptions{},
			fluidui.NewButton("list", "List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator("layouts-rule", fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("grid", "Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}),
			fluidui.NewButtonGroupSeparator("layouts-rule-2", fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("board", "Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup("zoom", fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("zoom-label", "Zoom"),
			fluidui.NewButton("zoom-out", "Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("zoom-in", "Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(id string, options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup joins related buttons into one control: the children share their borders, and only the group's outer corners are rounded. Each button stays its own Tab stop with its own events. Children are buttons, toggles, NewButtonGroupText labels and NewButtonGroupSeparator rules; a nested group keeps its own joins. Vertical stacks them.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions joins the corners and borders of direct children. Nested groups are separated by eight pixels and keep their own joined children. Buttons remain individual Tab stops with ordinary click and keyboard events.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(id string, options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator is a thin rule between buttons of a group, for buttons whose variant has no border of its own to divide them.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

ButtonGroupSeparatorOptions defaults to a vertical separator, independently of its group's orientation. Set Horizontal for a separator in a vertical group.

### NewButtonGroupText

```go
func NewButtonGroupText(id, text string) Element
```

NewButtonGroupText is a label inside a button group, such as a unit or a caption for the buttons beside it.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup`, with any name above.
