---
title: "Alert"
description: "An alert is a banner in the page that tells the reader something, with a title, a description and an icon. The destructive variant is for errors."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="Two bordered banners: Changes saved with a description, and Could not connect in the red destructive style" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="Two bordered banners: Changes saved with a description, and Could not connect in the red destructive style" width="828" height="296">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex("alert-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("saved", "Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("failed", "Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(id, title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant selects a control's appearance. Its zero value is equivalent to Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`, with any name above.
