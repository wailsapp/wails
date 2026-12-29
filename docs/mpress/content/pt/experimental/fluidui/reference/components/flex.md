---
title: "Flex"
description: "Um contêiner flex organiza seus filhos em uma linha ou coluna, com um espaçamento entre eles, e distribui o espaço livre. Ele é o componente básico da maioria dos layouts e faz quebra de linha, alinhamento e justificação como o flexbox do CSS."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="Um cartão de versão: uma linha com o título Versão 2.4 e os botões Compartilhar e Publicar à direita, uma linha de etiquetas com quebra automática, uma linha divisória e um rodapé com uma data à esquerda e um tamanho à direita" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="Um cartão de versão: uma linha com o título Versão 2.4 e os botões Compartilhar e Publicar à direita, uma linha de etiquetas com quebra automática, uma linha divisória e um rodapé com uma data à esquerda e um tamanho à direita" width="829" height="219">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex organiza seus filhos usando o mecanismo de layout flex existente.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle fornece propriedades de contêiner e de item. FlexKind organiza seus filhos; outros tipos de widget usam apenas as propriedades de item. Width e Height são comprimentos da caixa de borda. As dimensões mínimas automáticas são zero. O valor zero de Shrink significa 1; NoShrink desativa explicitamente a redução. O layout não usa nenhum mecanismo externo, Rust, Cgo ou biblioteca nativa adicional.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

O valor zero de Length é auto. Percent usa valores como Percent(50), e não .5.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex` com qualquer um dos nomes acima.
