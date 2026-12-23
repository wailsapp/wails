---
title: "Card"
description: "Um card é um painel com borda que agrupa conteúdo relacionado. Quando tem título, descrição ou ações, ele recebe um cabeçalho sobre uma linha fina, e todo o restante fica abaixo."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Um card intitulado Plano para equipes, com um selo Popular à direita, uma descrição, um preço, uma linha sobre assentos e um botão Escolher plano" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Um card intitulado Plano para equipes, com um selo Popular à direita, uma descrição, um preço, uma linha sobre assentos e um botão Escolher plano" width="588" height="324">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard é um contêiner: seus filhos participam do layout e da interação.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps controla o layout do cabeçalho e do conteúdo do card.

Com Title, Description ou Actions, o card tem um cabeçalho sobre uma linha fina: o título, a descrição abaixo dele em texto atenuado e as ações no final. Nesse caso, um Layout nil organiza o conteúdo em uma coluna com preenchimento de 16px e espaçamento de 8px; sem cabeçalho, em uma coluna com preenchimento de 24px e espaçamento de 16px. Um layout fornecido é usado exatamente como definido.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard` com qualquer um dos nomes acima.
