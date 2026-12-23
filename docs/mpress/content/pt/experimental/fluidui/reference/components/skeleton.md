---
title: "Esqueleto"
description: "Um esqueleto é um bloco cinza-claro que ocupa o lugar do conteúdo que ainda está sendo carregado, evitando que a página salte quando o conteúdo for exibido."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="Um círculo cinza com duas barras cinza de comprimentos diferentes ao lado, representando o contorno de um avatar com título e subtítulo" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="Um círculo cinza com duas barras cinza de comprimentos diferentes ao lado, representando o contorno de um avatar com título e subtítulo" width="840" height="134">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton` usando qualquer um dos nomes acima.
