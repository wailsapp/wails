---
title: "Item"
description: "Um item é uma linha de uma lista: um ícone, um título e uma descrição. Use-o em configurações, resultados de pesquisa e qualquer lista em que cada entrada nomeie algo."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Duas linhas de lista: Documentação com um ícone e um contorno, e Notas de versão sem ícone nem contorno" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Duas linhas de lista: Documentação com um ícone e um contorno, e Notas de versão sem ícone nem contorno" width="644" height="263">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem` com qualquer um dos nomes acima.
