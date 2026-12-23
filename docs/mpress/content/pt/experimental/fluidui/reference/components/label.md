---
title: "Rótulo"
description: "Um rótulo é o nome visível de um controle. Associá-lo ao controle com For faz com que um clique no rótulo coloque o controle em foco e atribui ao controle seu nome acessível."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="O rótulo Endereço de e-mail acima de um campo de texto vazio com o placeholder name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="O rótulo Endereço de e-mail acima de um campo de texto vazio com o placeholder name@example.com" width="475" height="134">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For faz com que um Label funcione como o rótulo do controle com o ID fornecido: pressionar o rótulo coloca o controle em foco e, no caso de Checkbox, Switch, Radio ou Toggle, ativa-o como se o próprio controle tivesse sido clicado.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` usando qualquer um dos nomes acima.
