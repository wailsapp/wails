---
title: "Marker"
description: "A marker is a labelled line in a chat that separates it, such as a day heading or the place where unread messages start."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="A Today marker above a message, and below it an Unread messages marker with a note that new activity starts here" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="A Today marker above a message, and below it an Unread messages marker with a note that new activity starts here" width="828" height="271">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex("markers", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("day", "Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("message", "Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		fluidui.NewMarker("unread", "Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(id, text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker`, with any name above.
