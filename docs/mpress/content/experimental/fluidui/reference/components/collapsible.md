---
title: "Collapsible"
description: "A collapsible shows or hides one region of content when its trigger is pressed. The content keeps its state, such as typed text, while it is hidden."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="An outlined button labelled Show changed files with an expand icon, and below it an open list of three file names" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="An outlined button labelled Show changed files with an expand icon, and below it an open list of three file names" width="308" height="214">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible("repo-files", fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("toggle-files", "Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent("changed-files",
			fluidui.NewFlex("file-list", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("file-1", "README.md", fluidui.TextProps{}),
				fluidui.NewText("file-2", "docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("file-3", "cmd/server/main.go", fluidui.TextProps{}))))
}
```

## API

### NewCollapsible

```go
func NewCollapsible(id string, props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(id string, children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible`, with any name above.
