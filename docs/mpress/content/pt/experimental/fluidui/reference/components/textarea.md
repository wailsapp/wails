---
title: "Área de texto"
description: "Uma área de texto é um campo de texto com várias linhas. Ela permite rolagem quando o texto ultrapassa seu tamanho e pode permitir que o usuário arraste seu canto para redimensioná-la."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="Uma área de texto com o rótulo Mensagem, texto de espaço reservado e um canto de redimensionamento, com uma linha abaixo indicando 0 caracteres" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="Uma área de texto com o rótulo Mensagem, texto de espaço reservado e um canto de redimensionamento, com uma linha abaixo indicando 0 caracteres" width="588" height="274">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea` com qualquer um dos nomes acima.
