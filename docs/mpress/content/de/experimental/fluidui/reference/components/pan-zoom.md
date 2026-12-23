---
title: "Verschieben und Zoomen"
description: "Eine Leinwand zum Verschieben und Zoomen ist ein unbegrenzter Bereich für gewöhnliche Widgets. Das Mausrad oder eine Aufziehgeste zoomt um den Zeiger, und durch Ziehen des Hintergrunds wird die Leinwand verschoben. Der gepunktete Hintergrund folgt dabei der Bewegung."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Eine gepunktete Leinwand mit einer Karte mit dem Titel „Launch poster“ und einer Textzeile, die zum Zoomen per Scrollen und zum Verschieben durch Ziehen des Hintergrunds auffordert" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Eine gepunktete Leinwand mit einer Karte mit dem Titel „Launch poster“ und einer Textzeile, die zum Zoomen per Scrollen und zum Verschieben durch Ziehen des Hintergrunds auffordert" width="798" height="394">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom(fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("Scroll to zoom, drag the background to pan.", fluidui.TextProps{})).ID("poster")
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
```

## API

### NewPanZoom

```go
func NewPanZoom(options PanZoomOptions) Element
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
	// Paint draws over the background and under the content, in the canvas's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}
```

PanZoomOptions konfiguriert ein PanZoom. Bei einem Viewport mit Nullwert ist die anfängliche Zoomstufe 1.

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

PanZoom ist eine unbegrenzte Leinwand für gewöhnliche Widgets, die durch einen flow.Viewport verschoben und skaliert wird. Für Inhalte in Form eines Widget-Baums entspricht es dem, was Flow für seine Knoten ist: Das Mausrad oder eine Aufziehgeste zoomt um den Zeiger, zwei Finger auf einem Trackpad und das Ziehen über freien Flächen verschieben die Leinwand, und der Hintergrund folgt. Flow und PanZoom verwenden gemeinsam den Viewport, die Bedeutung des Mausrads, dessen Kurve und den Hintergrund.

Fügen Sie den Inhalt als untergeordnetes Element von Root hinzu und benennen Sie ihn mit SetContent. Alle Methoden müssen in der UI-Goroutine aufgerufen werden.

#### Methoden

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform ist die Transformation, die der Viewport dem Inhalt zuweist, wenn ein noch nicht registrierter Baum erstellt wird.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit zentriert ein Rechteck der Leinwand mit einer Zoomstufe von höchstens maxZoom. padding gibt den Anteil der Leinwand an, der auf jeder Seite frei bleiben soll.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground ändert das Muster. FlowBackgroundNone lässt die Leinwand einfarbig.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent benennt das untergeordnete Element, das vom Viewport verschoben wird.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin bezeichnet den Punkt des Inhalts in dessen eigenen Pixelkoordinaten, der am 0,0 der Leinwand liegt. Dies gilt für Inhalte, die etwas um den Bezugspunkt des Viewports herum enthalten.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures aktiviert oder deaktiviert das Mausrad und das Ziehen. Sind beide deaktiviert, verarbeitet der Inhalt das Mausrad selbst, und die Leinwand bleibt an ihrer Position.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab bewirkt, dass ein Drücken an einer beliebigen Stelle der Leinwand diese verschiebt, auch über ihrem Inhalt. Dies entspricht der üblichen Bedeutung des Gedrückthaltens der Leertaste. Beim Deaktivieren wird ein laufender Ziehvorgang beendet.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport verschiebt die Leinwand innerhalb der Zoomgrenzen.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport gibt die Position der Leinwand an. Ein Punkt darauf wird mit screen = point\*Zoom + (X, Y) in die eigenen Koordinaten des Widgets abgebildet.

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt zoomt so, dass der Punkt bei x, y in den eigenen Koordinaten des Widgets an seiner Position bleibt.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy zoomt um die Mitte der Leinwand.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` mit einem beliebigen der oben genannten Namen aus.
