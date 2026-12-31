---
title: "Paginação"
description: "A paginação permite que o usuário percorra uma lista longa, uma página por vez, usando páginas numeradas. A numeração das páginas começa em um."
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="Uma linha de números de página de 1 a 12, com a página 4 contornada como a página atual, acima de uma linha com o texto Página 4 de 12" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="Uma linha de números de página de 1 a 12, com a página 4 contornada como a página atual, acima de uma linha com o texto Página 4 de 12" width="704" height="147">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationProps usa números de página baseados em um; o valor zero em Page seleciona a página um.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination` com qualquer um dos nomes acima.
