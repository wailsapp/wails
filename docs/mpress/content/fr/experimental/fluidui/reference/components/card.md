---
title: "Carte"
description: "Une carte est un panneau bordé qui regroupe du contenu associé. Lorsqu’elle comporte un titre, une description ou des actions, elle affiche un en-tête au-dessus d’un filet fin, tandis que tout le reste se place en dessous."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Une carte intitulée Forfait équipe, avec un badge Populaire à sa droite, une description, un prix, une ligne sur le nombre de places et un bouton Choisir le forfait" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Une carte intitulée Forfait équipe, avec un badge Populaire à sa droite, une description, un prix, une ligne sur le nombre de places et un bouton Choisir le forfait" width="588" height="324">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard est un conteneur : ses enfants participent à la mise en page et aux interactions.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps contrôle la mise en page de l’en-tête et du contenu de la carte.

Avec un Title, une Description ou des Actions, la carte comporte un en-tête : le titre, la description affichée en dessous dans un texte atténué et les actions à l’extrémité, le tout au-dessus d’un filet fin. Si Layout vaut nil, le contenu est disposé en colonne avec une marge intérieure de 16 px et un espacement de 8 px ; sans en-tête, il est disposé en colonne avec une marge intérieure de 24 px et un espacement de 16 px. Toute mise en page fournie est utilisée telle quelle.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard` avec l’un des noms ci-dessus.
