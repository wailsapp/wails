---
title: "Popover"
description: "A popover is a small panel that opens beside a button and holds a little interactive content, such as a short form. It is not modal: a click elsewhere or Escape closes it."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="An open popover under a Dimensions button, with the heading Dimensions, a muted hint and two inputs for width and height" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="An open popover under a Dimensions button, with the heading Dimensions, a muted hint and two inputs for width and height" width="473" height="351">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex("popover-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover("dimensions", fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput("width", fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput("height", fluidui.InputProps{Placeholder: "Height, auto"})))
}
```

## API

### NewPopover

```go
func NewPopover(id string, props PopoverProps, children ...Element) Element
```

NewPopover is a panel anchored to Options.AnchorID, opened by a button whose Trigger names it. With a Title or Description, its ordinary children are stacked under them with a 12px gap; children placed with Bounds keep their place, measured from the panel's corner.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions positions a popup relative to an existing anchor. Zero options retain manual Bounds. Side/Align default to bottom/center and nil SideOffset uses 4 logical pixels; a pointer to zero removes the gap. Start/end follow the anchor's text direction. Bounds.W defaults to 288 and automatic height encloses the children with 17px bottom padding. Flex dimensions can override these sizes. Parent defaults to the anchor's parent; placement escapes ancestor scroll clips.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay shows a dialog or popover, emits OpenChange, and focuses its first enabled child. Closing restores the previous focus. Dialogs trap keyboard focus.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay dismisses an overlay and any nested overlays/selects without activating a control underneath it.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover`, with any name above.
