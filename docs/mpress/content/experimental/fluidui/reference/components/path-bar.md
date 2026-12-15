---
title: "Path bar"
description: "A path bar is a trail for a file path or other deep location, like the one in a file manager. It keeps its end in view when the path is longer than the space, and each step can be chosen."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="A trail of five steps, Home, Projects, website, assets and images, separated by chevrons with the last step highlighted, above a line saying to click a folder" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="A trail of five steps, Home, Projects, website, assets and images, separated by chevrons with the last step highlighted, above a line saying to click a folder" width="505" height="122">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("path-status", "Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex("path-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar("path", &fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(id string, b *PathBar) Element
```

NewPathBar supplies one Tab stop. Left/Right and Home/End move the keyboard cursor; Enter/Space activate it through OnSelect. Each step also exposes native accessibility focus and activation actions.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar is the state of a trail: the application changes Items and Active in place, then invalidates the host. The trail keeps its end in view when it is longer than its width. Keyboard focus reveals the focused step.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep is one step of a breadcrumb trail. IDs identify logical steps and should be unique within the trail.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar`, with any name above.
