---
title: "Pan and zoom"
description: "A pan and zoom surface is an unbounded canvas for ordinary widgets. The wheel or a pinch zooms about the pointer and dragging the background pans, with a dotted background that follows."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="A dotted canvas holding a card titled Launch poster, with a line of text telling the reader to scroll to zoom and drag the background to pan" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="A dotted canvas holding a card titled Launch poster, with a line of text telling the reader to scroll to zoom and drag the background to pan" width="798" height="394">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom("canvas", fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard("poster", fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("poster-title", "Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("poster-text", "Scroll to zoom, drag the background to pan.", fluidui.TextProps{}))
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
```

## API

### NewPanZoom

```go
func NewPanZoom(id string, options PanZoomOptions) Element
```

### PanZoomOptions

```go
type PanZoomOptions struct {
	ID, Parent       string
	Bounds           Rect
	Viewport         flow.Viewport
	MinZoom, MaxZoom float64 // Default to the flow canvas's.
	Background       FlowBackground
	BackgroundGap    float64
	// Paint draws over the background and under the content, in the surface's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}
```

PanZoomOptions configures a PanZoom. A zero Viewport starts at zoom 1.

### UI.AddPanZoom

```go
func (ui *UI) AddPanZoom(options PanZoomOptions) (*PanZoom, error)
```

### PanZoom

```go
type PanZoom struct {
	// contains filtered or unexported fields
}
```

PanZoom is an unbounded surface for ordinary widgets, moved and scaled by a flow.Viewport. It is what Flow is to its nodes, for content that is a widget tree: a mouse wheel or a pinch zooms about the pointer, two fingers on a trackpad and dragging empty space pan, and the background follows. Flow and PanZoom share the viewport, what the wheel means, its curve and the background.

Add the content as a child of Root and name it with SetContent. All methods belong on the UI goroutine.

#### Methods

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform is the transform the viewport gives the content, for a tree being built that is not registered yet.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit centres a rectangle of the surface, at no more than maxZoom. padding is the fraction of the surface to leave clear on each side.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground changes the pattern. FlowBackgroundNone leaves the surface plain.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent names the child that the viewport moves.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin names the point of the content, in its own pixels, that sits at the surface's 0,0, for content with something around what the viewport is about.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures turns the wheel and dragging on or off. With them off the content has its own wheel, and the surface stays where it is.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab makes a press anywhere on the surface pan, over its content too: the usual meaning of holding Space. It ends a drag under way if set off.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport moves the surface, within the zoom limits.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport is where the surface is. A point on it maps to the widget's own coordinates with screen = point\*Zoom + (X, Y).

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt zooms keeping the point at x, y in the widget's own coordinates where it is.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy zooms about the middle of the surface.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom`, with any name above.
