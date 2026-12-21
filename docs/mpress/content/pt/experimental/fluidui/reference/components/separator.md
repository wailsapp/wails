---
title: "Separador"
description: "Um separador é uma linha fina que divide o conteúdo, atravessando uma coluna ou entre elementos adjacentes em uma linha. Defina uma altura de um pixel para que ele atravesse o conteúdo ou uma largura de um pixel e uma altura para que fique entre os itens."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="Um título e uma frase de destaque, uma linha horizontal e, abaixo dela, três links — Docs, Source e Blog — separados por linhas verticais curtas" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="Um título e uma frase de destaque, uma linha horizontal e, abaixo dela, três links — Docs, Source e Blog — separados por linhas verticais curtas" width="503" height="189">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar em que a árvore de uma janela aceite esse elemento.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator` com qualquer um dos nomes acima.
