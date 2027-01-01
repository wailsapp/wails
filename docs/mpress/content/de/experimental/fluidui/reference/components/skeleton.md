---
title: "Platzhalter"
description: "Ein Platzhalter ist ein hellgrauer Block, der den Platz für noch zu ladende Inhalte freihält, damit die Seite beim Erscheinen der Inhalte nicht springt."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="Ein grauer Kreis mit zwei danebenliegenden grauen Balken unterschiedlicher Länge, die schematische Darstellung eines Avatars mit Titel und Untertitel" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="Ein grauer Kreis mit zwei danebenliegenden grauen Balken unterschiedlicher Länge, die schematische Darstellung eines Avatars mit Titel und Untertitel" width="840" height="134">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erstellt. Er gibt ein `Element` zurück, das überall dort verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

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

Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton` mit einem beliebigen der oben genannten Namen aus.
