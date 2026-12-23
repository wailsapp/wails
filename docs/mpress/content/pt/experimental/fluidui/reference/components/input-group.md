---
title: "Grupo de entrada"
description: "Um grupo de entrada une um campo de entrada a textos e botões em suas extremidades, como um prefixo de URL ou um botão de envio, para que sejam percebidos como um único controle."
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="Um único controle integrado com o texto https:// à esquerda, um campo de entrada com o texto de espaço reservado example.com e um botão Go à direita, acima da linha Digite um endereço" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="Um único controle integrado com o texto https:// à esquerda, um campo de entrada com o texto de espaço reservado example.com e um botão Go à direita, acima da linha Digite um endereço" width="588" height="147">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup` com qualquer um dos nomes acima.
