---
title: "Proporção de tela"
description: "Uma caixa de proporção mantém a altura proporcional à largura, para que um vídeo ou uma imagem preserve seu formato em qualquer tamanho. O elemento filho preenche a caixa se usar .Fill()."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="Um cartão com o texto 16 : 9, mais largo do que alto, na proporção de 16 para 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="Um cartão com o texto 16 : 9, mais largo do que alto, na proporção de 16 para 9" width="503" height="308">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite esse elemento.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio` com qualquer um dos nomes acima.
