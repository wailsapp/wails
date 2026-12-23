---
title: "Zone de défilement"
description: "Une zone de défilement fournit au contenu plus grand que son cadre une fenêtre d’affichage défilante avec des barres de défilement et une navigation à la molette, au toucher et au clavier. Elle indique son décalage et peut recevoir une position vers laquelle défiler."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="Un cadre avec contour affichant une liste de versions à partir de 2.30.0 vers le bas, tronquée en bas du cadre et munie d’une barre de défilement, au-dessus d’une ligne invitant à faire défiler la liste" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="Un cadre avec contour affichant une liste de versions à partir de 2.30.0 vers le bas, tronquée en bas du cadre et munie d’une barre de défilement, au-dessus d’une ligne invitant à faire défiler la liste" width="828" height="345">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea utilise initialement une fenêtre d’affichage de 300x200 ; utilisez WithBounds/WithFlex pour la dimensionner. Les dimensions du contenu peuvent être omises lorsque des enfants conservés les définissent.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset est exprimé en pixels logiques du contenu.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions configure ScrollAreaKind. La valeur Nil sélectionne un mouvement fluide et une élasticité automatique. Instant supprime également l’animation de ressort et d’accélération-décélération afin de réduire les mouvements ; les tractions directes et les maintiens explicites pour l’actualisation restent disponibles.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea` avec l’un des noms ci-dessus.
