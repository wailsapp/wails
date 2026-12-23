---
title: "Carte au survol"
description: "Une carte au survol affiche un aperçu de la cible d’un lien ou d’un nom lorsque le pointeur reste dessus, puis se ferme lorsque le pointeur s’en éloigne. Elle fournit des détails supplémentaires que l’utilisateur peut ignorer."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Une ligne indiquant « Publié par » et un lien @wails, avec sous le lien une carte ouverte intitulée « L’équipe Wails » et une courte description" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Une ligne indiquant « Publié par » et un lien @wails, avec sous le lien une carte ouverte intitulée « L’équipe Wails » et une courte description" width="399" height="230">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions associe un aperçu non modal à un widget existant. Une valeur nil applique les délais d’ouverture de 700 ms et de fermeture de 300 ms définis par défaut dans Radix ; un pointeur vers zéro rend l’action immédiate. Si SideOffset vaut nil, sa valeur est de 4 px. Side et Align prennent respectivement les valeurs bottom et center par défaut. Bounds.W vaut 256 px par défaut, tandis que Bounds.H est déterminé par le contenu. Parent désigne par défaut le parent de l’ancre, ce qui préserve l’appartenance modale tandis que la carte elle-même échappe au rognage par les ancêtres. Text et Content forment un titre et un corps sélectionnables. Les widgets enfants arbitraires sont pris en charge, mais, comme avec Radix HoverCard, ils sont exclus de la navigation séquentielle par Tab.

Manual sert à une carte demandée par l’utilisateur : le pointeur et le focus sur l’ancre n’ont aucun effet, et la carte s’ouvre et se ferme au moyen de OpenHoverCard et CloseHoverCard. Elle reste non modale : une pression à l’extérieur ou sur Échap la ferme toujours, et la pression est ensuite transmise à l’élément sur lequel elle a eu lieu. AlignOffset déplace la carte le long du bord de l’ancre.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard ouvre immédiatement la carte sans déplacer le focus ni interrompre un geste du pointeur. Pour appliquer les délais configurés, utilisez les événements de pointeur et de focus ainsi que StepHoverCards.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard ferme immédiatement la carte. Un pointeur immobile ou un focus inchangé ne rouvre pas un aperçu fermé ; lorsque le pointeur ou le focus quitte puis atteint de nouveau l’ancre, un nouveau délai commence.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard` avec l’un des noms ci-dessus.
