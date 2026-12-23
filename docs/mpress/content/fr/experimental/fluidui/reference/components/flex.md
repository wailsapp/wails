---
title: "Flex"
description: "Un conteneur flex dispose ses enfants sur une ligne ou une colonne, les espace et répartit l’espace libre. C’est l’élément de base de la plupart des mises en page ; il gère le retour à la ligne, l’alignement et la justification comme CSS Flexbox."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="Une carte de version : une ligne avec le titre Version 2.4 et les boutons Partager et Publier à droite, une ligne d’étiquettes avec retour à la ligne, un séparateur, puis un pied de page avec une date à gauche et une taille à droite" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="Une carte de version : une ligne avec le titre Version 2.4 et les boutons Partager et Publier à droite, une ligne d’étiquettes avec retour à la ligne, un séparateur, puis un pied de page avec une date à gauche et une taille à droite" width="829" height="219">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arbre d’une fenêtre en accepte un.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex organise ses enfants à l’aide du moteur de mise en page flex existant.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle fournit à la fois les propriétés du conteneur et celles des éléments. FlexKind organise ses enfants ; les autres types de widgets utilisent uniquement les propriétés des éléments. Width et Height sont des longueurs de boîte de bordure. Les dimensions minimales automatiques sont nulles. La valeur zéro de Shrink signifie 1 ; NoShrink désactive explicitement la réduction. La mise en page n’utilise aucun moteur externe, ni Rust, ni Cgo, ni bibliothèque native supplémentaire.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

La valeur zéro de Length correspond à auto. Percent utilise des valeurs telles que Percent(50), et non .5.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex` avec l’un des noms ci-dessus.
