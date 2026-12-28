---
title: "Squelette"
description: "Un squelette est un bloc gris clair qui réserve l’espace du contenu encore en cours de chargement, afin que la page ne se décale pas lorsque celui-ci apparaît."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="Un cercle gris accompagné de deux barres grises de longueurs différentes, représentant la silhouette d’un avatar avec un titre et un sous-titre" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="Un cercle gris accompagné de deux barres grises de longueurs différentes, représentant la silhouette d’un avatar avec un titre et un sous-titre" width="840" height="134">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton` avec l’un des noms ci-dessus.
