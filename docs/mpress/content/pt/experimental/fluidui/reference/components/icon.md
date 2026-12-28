---
title: "Ícone"
description: "Um ícone exibe um glifo do conjunto Lucide integrado como um desenho de linhas nítidas. Ele usa a cor do texto do tema, a menos que você especifique outra, e é dimensionado para o tamanho que você definir."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Quatro ícones em uma linha: uma lupa, um coração vermelho, uma engrenagem com traço fino e uma estrela maior" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Quatro ícones em uma linha: uma lupa, um coração vermelho, uma engrenagem com traço fino e uma estrela maior" width="302" height="115">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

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

NewIcon exibe um único ícone Lucide isoladamente. Seu tamanho natural é 24×24. Para colocar um ícone dentro de um botão, controle de alternância ou componente semelhante, forneça IconSlots ao componente. Element.Icon(name) recebe um nome como string e é adequado para nomes conhecidos somente em tempo de execução.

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

IconOptions segue os padrões de SVG do Lucide: extremidades e junções arredondadas, sem preenchimento, exceto nos detalhes preenchidos definidos no projeto original, e largura de traço de 2 unidades da viewBox.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon` com qualquer um dos nomes acima.
