---
title: "Controle deslizante"
description: "Um controle deslizante seleciona um número em um intervalo arrastando o marcador ou usando as teclas de seta. Ele pode se ajustar a um passo."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Dois controles deslizantes horizontais: o primeiro em 40 de 100, com a linha Volume: 40 abaixo dele; o segundo, um pouco antes do primeiro terço de sua trilha" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Dois controles deslizantes horizontais: o primeiro em 40 de 100, com a linha Volume: 40 abaixo dele; o segundo, um pouco antes do primeiro terço de sua trilha" width="548" height="176">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar onde a árvore de uma janela aceite um.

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

SliderProps usa o intervalo 0..100 quando ambos os limites são zero. O valor padrão de Step é 1.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider` usando qualquer um dos nomes acima.
