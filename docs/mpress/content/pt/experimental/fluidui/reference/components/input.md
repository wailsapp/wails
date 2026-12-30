---
title: "Entrada"
description: "Uma entrada é um campo de texto de uma única linha. Ela informa todas as alterações, pode exibir um texto de espaço reservado e pode ser marcada como inválida."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="Uma entrada de texto com o rótulo Seu nome e o texto de espaço reservado Ada Lovelace, uma linha de saudação abaixo dela e uma entrada com o rótulo E-mail contendo ada@example, contornada em vermelho para indicar que é inválida" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="Uma entrada de texto com o rótulo Seu nome e o texto de espaço reservado Ada Lovelace, uma linha de saudação abaixo dela e uma entrada com o rótulo E-mail contendo ada@example, contornada em vermelho para indicar que é inválida" width="503" height="268">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput` com qualquer um dos nomes acima.
