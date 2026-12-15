---
title: "Empty state"
description: "An empty state fills a space that has nothing in it yet, saying what is missing and what to do about it. Pair it with a button that starts the first action."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="A folder icon over the title No projects yet, a line of description and a Create project button, centred" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="A folder icon over the title No projects yet, a line of description and a Create project button, centred" width="337" height="340">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("empty-status", "", fluidui.TextProps{})
	return fluidui.NewFlex("empty-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("none", "No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("create", "Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(id, title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`, with any name above.
