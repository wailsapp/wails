---
title: "Trilha de navegação"
description: "Um breadcrumb mostra a posição do usuário em uma hierarquia como uma sequência de links e permite que ele retorne aos níveis anteriores. O item marcado como Atual corresponde à página atual."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="Uma trilha com Início, Componentes e Trilha de navegação separados por divisas, com o último item em negrito, acima de uma linha que instrui a clicar em um item da trilha" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="Uma trilha com Início, Componentes e Trilha de navegação separados por divisas, com o último item em negrito, acima de uma linha que instrui a clicar em um item da trilha" width="411" height="114">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite um.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb` com qualquer um dos nomes acima.
