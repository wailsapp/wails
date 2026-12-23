---
title: "Campo"
description: "Um campo agrupa um controle com seu rótulo, sua descrição e sua mensagem de validação, além de indicar explicitamente quando o controle é obrigatório."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Três campos: E-mail com um asterisco indicando que é obrigatório, uma entrada e uma descrição abaixo dela; Nome de usuário com uma entrada contornada em vermelho e uma mensagem em vermelho abaixo dela; e Notificações com um botão de alternância ao lado do rótulo" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Três campos: E-mail com um asterisco indicando que é obrigatório, uma entrada e uma descrição abaixo dela; Nome de usuário com uma entrada contornada em vermelho e uma mensagem em vermelho abaixo dela; e Notificações com um botão de alternância ao lado do rótulo" width="532" height="411">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField adiciona um rótulo a um controle e coloca abaixo dele a descrição e a mensagem de validação, associadas de modo compatível com tecnologias assistivas. Pressionar o rótulo coloca o foco no controle. Um Error não vazio marca o controle como inválido e exibe a mensagem; Required adiciona um asterisco ao rótulo e reserva espaço para a mensagem, evitando que o layout se desloque quando ela aparece. Horizontal coloca o rótulo ao lado do controle.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps associa a um controle um rótulo visível, uma descrição e uma mensagem de validação. Required é indicado explicitamente, em vez de apenas por cor.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError cria uma mensagem de validação na cor destrutiva do tema e a mantém oculta enquanto estiver vazia.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField` usando qualquer um dos nomes acima.
