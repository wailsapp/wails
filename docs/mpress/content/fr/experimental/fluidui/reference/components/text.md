---
title: "Texte"
description: "Text affiche une suite de mots dans la police du corps du thème. Le texte passe à la ligne selon la largeur qui lui est attribuée ou reste sur une seule ligne et se termine par des points de suspension lorsque sa troncature est demandée."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Trois lignes de texte : une phrase ordinaire, une ligne plus grande en gras et une longue ligne tronquée avec des points de suspension" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Trois lignes de texte : une phrase ordinaire, une ligne plus grande en gras et une longue ligne tronquée avec des points de suspension" width="698" height="161">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps définit le style d’un Text. Un Text passe à la ligne selon la largeur que la mise en page lui attribue, et sa hauteur correspond à celle des lignes ainsi formées ; s’il tient sur une seule ligne, sa largeur correspond à celle de son contenu.

### TextAlign

```go
type TextAlign uint8
```

TextAlign positionne chaque ligne d’un Text sur toute sa largeur. La valeur zéro correspond au bord de début, c’est-à-dire au bord droit pour un texte écrit de droite à gauche.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText` avec l’un des noms ci-dessus.
