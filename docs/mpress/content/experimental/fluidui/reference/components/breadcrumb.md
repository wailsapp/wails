---
title: "Breadcrumb"
description: "A breadcrumb shows where the user is in a hierarchy as a trail of links, and takes them back up it. The last item is the current page."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="A trail reading Home, Components and Breadcrumb separated by chevrons, with the last one in strong text, above a line saying to click a crumb" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="A trail reading Home, Components and Breadcrumb separated by chevrons, with the last one in strong text, above a line saying to click a crumb" width="411" height="114">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("breadcrumb-status", "Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex("breadcrumb-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb("trail", fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(id string, props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb`, with any name above.
