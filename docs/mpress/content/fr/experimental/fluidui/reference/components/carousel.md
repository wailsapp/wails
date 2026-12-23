---
title: "Carrousel"
description: "Un carrousel est une rangée de diapositives qui défile latéralement par glissement, à l’aide des touches fléchées ou de ses boutons. Il peut défiler en boucle, fonctionner verticalement ou afficher plusieurs diapositives à la fois."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="Une carte intitulée Montagnes, photo 1 sur 4, dans un carrousel, avec de part et d’autre un bouton rond portant respectivement une flèche vers la diapositive précédente et une flèche vers la suivante" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="Une carte intitulée Montagnes, photo 1 sur 4, dans un carrousel, avec de part et d’autre un bouton rond portant respectivement une flèche vers la diapositive précédente et une flèche vers la suivante" width="830" height="280">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions configure les enfants directs d’un carrousel comme des diapositives conservées. Bounds décrit la fenêtre d’affichage rognée des diapositives. Les boutons de navigation standard de 32 px sont placés à 16 px à l’extérieur de celle-ci ; réservez 48 px de chaque côté dans la mise en page environnante. Gap vaut par défaut 16 pixels logiques. Le FlexStyle.Basis d’une diapositive détermine la taille de son emplacement, espacement compris ; auto remplit la fenêtre d’affichage. Percent(50) permet d’afficher deux diapositives. Index est une position d’alignement commençant à zéro ; les extrémités contenues peuvent regrouper plusieurs diapositives. Les diapositives conservent l’état de leurs widgets lorsque la navigation ou le redimensionnement les déplace. Les glissements à la souris utilisent un ressort dont la stabilisation dépend de la vitesse. Les boutons de navigation, les touches et ScrollCarouselTo déclenchent une animation, sauf si ReducedMotion est défini localement ou sur UI. Lorsque la réduction des mouvements est activée, le carrousel suit les déplacements du pointeur et se stabilise immédiatement. La lecture automatique n’est pas disponible.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState décrit l’indice d’alignement actuel, le nombre de positions d’alignement et la disponibilité de la navigation. Count peut être inférieur au nombre de diapositives lorsque plusieurs d’entre elles tiennent dans la fenêtre d’affichage. Les événements Change du carrousel transmettent cette valeur après le changement de la diapositive sélectionnée.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign détermine la position d’une diapositive à son point d’alignement. Aux deux extrémités, les carrousels sans boucle contiennent le contenu afin de ne laisser aucun espace vide en bout.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel` en utilisant l’un des noms ci-dessus.
