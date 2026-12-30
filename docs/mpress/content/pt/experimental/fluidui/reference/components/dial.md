---
title: "Seletor circular"
description: "Um seletor circular permite escolher um número em um intervalo arrastando-o ou usando as teclas de seta, sendo adequado para controles compactos, como o tamanho de um pincel."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="Um seletor circular definido no ponto médio, ao lado do texto Tamanho do pincel: 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="Um seletor circular definido no ponto médio, ao lado do texto Tamanho do pincel: 50" width="268" height="114">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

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

NewDial é um controle deslizante desenhado como um seletor circular: arraste sobre ele ou use as teclas de seta, Home e End do controle deslizante. Seu valor, intervalo, incremento e callbacks são os mesmos de um Slider.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps usa o intervalo 0..100 quando ambos os limites são zero. O incremento padrão é 1.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial` usando qualquer um dos nomes acima.
