---
title: "Curseur"
description: "Un curseur permet de choisir un nombre dans une plage en faisant glisser son bouton ou à l’aide des touches fléchées. Il peut s’aligner sur un pas."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Deux curseurs horizontaux, le premier à 40 sur 100, avec la ligne Volume : 40 en dessous, et le second légèrement avant le premier tiers de sa piste" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Deux curseurs horizontaux, le premier à 40 sur 100, avec la ligne Volume : 40 en dessous, et le second légèrement avant le premier tiers de sa piste" width="548" height="176">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider(fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps utilise une plage 0..100 lorsque les deux limites sont égales à zéro. La valeur par défaut de Step est 1.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider` avec l’un des noms ci-dessus.
