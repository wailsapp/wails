---
title: "Resizable"
description: "Resizable panels are laid side by side or one above the other with draggable dividers between them. Panels can have size limits and collapse, and the divider also works with the keyboard."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Two cards side by side, Folders at the left and Message at the right, with a divider with a grip handle between them" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Two cards side by side, Folders at the left and Message at the right, with a divider with a grip handle between them" width="828" height="308">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable("panes", fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard("folders", fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("folders-text", "Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard("message", fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("message-text", "Hello, the new build is ready for review.", fluidui.TextProps{}))).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(id string, props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions arranges the group's direct children as clipped panels. Panels is keyed by child ID; omitted children have equal automatic sizes and no constraints. Sizes survive group/window resizing as percentages. Separators support pointer dragging, arrows (KeyboardStep%, default 5), Home/End and Enter to collapse/restore the preceding panel. Escape cancels an active drag.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions describes percentage shares of the group's space after its one-pixel separators. Size=0 is automatic; MaxSize=0 means 100. A collapsed panel uses CollapsedSize, and otherwise remains between MinSize and MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize is one entry of the copied \[]ResizablePanelSize carried by Change and Commit events. Change follows a new layout; Commit ends a pointer or keyboard resize. CancelPointer/Escape restores the drag's original layout.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable`, with any name above.
