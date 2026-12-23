---
title: "Icône"
description: "Une icône affiche un glyphe du jeu Lucide intégré sous forme de dessin au trait net. Elle utilise la couleur de texte du thème, sauf si vous lui en attribuez une autre, et s’adapte à la taille que vous définissez."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Quatre icônes alignées : une loupe, un cœur rouge, un engrenage aux traits fins et une étoile plus grande" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Quatre icônes alignées : une loupe, un cœur rouge, un engrenage aux traits fins et une étoile plus grande" width="302" height="115">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon affiche une seule icône Lucide. Sa taille naturelle est de 24×24. Pour placer une icône dans un bouton, un bouton à bascule ou un composant similaire, fournissez plutôt des IconSlots au composant. Element.Icon(name) accepte un nom sous forme de chaîne et convient aux noms connus uniquement à l’exécution.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions suit les valeurs par défaut SVG de Lucide : extrémités et jointures arrondies, aucun remplissage hormis les détails remplis en amont, et une épaisseur de trait de 2 unité(s) de viewBox.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon` avec l’un des noms ci-dessus.
