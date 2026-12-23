---
title: "Molette"
description: "Une molette permet de sélectionner un nombre dans une plage en la faisant glisser ou à l’aide des touches fléchées, pour des contrôles compacts tels que la taille d’un pinceau."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="Une molette ronde réglée au milieu, à côté du texte Taille du pinceau : 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="Une molette ronde réglée au milieu, à côté du texte Taille du pinceau : 50" width="268" height="114">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(p SliderProps) Element
```

NewDial est un curseur représenté sous forme de molette ronde : faites glisser le pointeur dessus ou utilisez les touches fléchées, Début et Fin du curseur. Sa valeur, sa plage, son pas et ses fonctions de rappel sont ceux d’un Slider.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps utilise une plage 0..100 lorsque les deux limites valent zéro. La valeur par défaut de Step est 1.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial` avec l’un des noms ci-dessus.
