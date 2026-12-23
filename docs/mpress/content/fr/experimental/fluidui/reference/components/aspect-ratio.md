---
title: "Rapport d’aspect"
description: "Un conteneur de rapport d’aspect conserve une hauteur proportionnelle à sa largeur, afin qu’une vidéo ou une image garde ses proportions quelle que soit sa taille. Son élément enfant le remplit si celui-ci utilise .Fill()."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="Une carte portant le texte 16 : 9, plus large que haute, avec un rapport de 16 à 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="Une carte portant le texte 16 : 9, plus large que haute, avec un rapport de 16 à 9" width="503" height="308">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio` avec l’un des noms ci-dessus.
