---
title: "Déplacement et zoom"
description: "Un canevas déplaçable et zoomable est une zone sans limites destinée aux widgets ordinaires. La molette ou un geste de pincement effectue un zoom autour du pointeur, tandis que le glissement de l’arrière-plan déplace le canevas, dont le motif en pointillés suit le mouvement."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Un canevas en pointillés contenant une carte intitulée Launch poster et une ligne de texte invitant à utiliser la molette pour zoomer et à faire glisser l’arrière-plan pour déplacer le canevas" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Un canevas en pointillés contenant une carte intitulée Launch poster et une ligne de texte invitant à utiliser la molette pour zoomer et à faire glisser l’arrière-plan pour déplacer le canevas" width="798" height="394">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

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

PanZoomOptions configure un PanZoom. Si Viewport vaut zéro, le zoom initial est 1.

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

PanZoom est un canevas sans limites destiné aux widgets ordinaires, déplacé et mis à l’échelle par un flow.Viewport. Pour du contenu organisé en arborescence de widgets, il joue le même rôle que Flow pour ses nœuds : la molette ou un geste de pincement effectue un zoom autour du pointeur, deux doigts sur un pavé tactile ou le glissement d’un espace vide déplacent le canevas, et l’arrière-plan suit. Flow et PanZoom partagent le viewport, le comportement de la molette, sa courbe et l’arrière-plan.

Ajoutez le contenu comme enfant de Root et désignez-le avec SetContent. Toutes les méthodes doivent être appelées dans la goroutine de l’interface utilisateur.

#### Méthodes

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform est la transformation que le viewport applique au contenu, pour une arborescence en cours de construction qui n’est pas encore enregistrée.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit centre un rectangle du canevas, sans dépasser maxZoom. padding est la fraction du canevas à laisser libre de chaque côté.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground modifie le motif. FlowBackgroundNone laisse le canevas uni.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent désigne l’enfant que le viewport déplace.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin désigne le point du contenu, exprimé dans ses propres pixels, qui se trouve au 0,0 du canevas, lorsque le contenu entoure le point sur lequel le viewport est centré.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures active ou désactive la molette et le glissement. Lorsqu’ils sont désactivés, le contenu reçoit lui-même les événements de la molette et le canevas reste en place.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab permet de déplacer le canevas en appuyant n’importe où sur celui-ci, y compris sur son contenu : c’est le comportement habituellement associé au maintien de la touche Espace. Sa désactivation interrompt tout glissement en cours.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport déplace le canevas dans les limites de zoom.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport indique la position du canevas. Un point du viewport est converti dans les coordonnées propres au widget selon la formule screen = point\*Zoom + (X, Y).

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt effectue un zoom en maintenant à sa position le point de coordonnées x, y dans le repère propre au widget.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy effectue un zoom autour du centre du canevas.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` avec l’un des noms ci-dessus.
