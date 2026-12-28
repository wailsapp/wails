---
title: "Badge"
description: "Un badge est une petite pastille qui caractérise un élément par un ou deux mots, par exemple un état ou un nombre. Sa variante définit son apparence, tandis que sa tonalité le colore selon sa signification."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Une rangée de quatre badges, Par défaut, Secondaire, Contour et Destructif, au-dessus d’une rangée de trois badges teintés : Expédié en vert, En cours de révision en ambre et Bêta en violet" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Une rangée de quatre badges, Par défaut, Secondaire, Contour et Destructif, au-dessus d’une rangée de trois badges teintés : Expédié en vert, En cours de révision en ambre et Bêta en violet" width="485" height="134">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variant sélectionne l’apparence d’un contrôle. Sa valeur zéro équivaut à Default.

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

### Tone

```go
type Tone string
```

Tone est une couleur nommée appliquée à un composant, indépendamment de sa Variant : un badge Success, une alerte Warning, un bouton bascule Purple ou du texte Muted. Chaque tonalité possède une valeur claire et une valeur sombre, choisies dans le thème actif. Utilisez Element.Color pour définir votre propre couleur.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive est la couleur destructive du thème, celle d’un bouton Destructive, dans chaque habillage, clair ou sombre. Elle sert à signaler un état d’erreur, comme le StatusDot d’une tâche ayant échoué. Tones ne la répertorie pas, car la Variant Destructive confère déjà cette apparence à un contrôle.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted est la couleur de texte plus discrète du thème, dans chaque habillage, clair ou sombre. Elle est destinée au texte et à la typographie et ne fournit aucun accent à appliquer à un contrôle.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone recolore un élément avec un accent nommé : Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text et Typography le prennent en charge.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge` avec l’un des noms ci-dessus.
