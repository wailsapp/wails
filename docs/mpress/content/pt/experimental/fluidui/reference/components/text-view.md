---
title: "Visualização de texto"
description: "Uma visualização de texto exibe texto somente para leitura em fonte monoespaçada, opcionalmente com números de linha e cores de sintaxe. O usuário pode rolar e selecionar o texto, enquanto o código mantém a cópia."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="Um arquivo-fonte Go com números de linha e palavras-chave, strings e chamadas de função coloridas conforme a sintaxe" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="Um arquivo-fonte Go com números de linha e palavras-chave, strings e chamadas de função coloridas conforme a sintaxe" width="814" height="425">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView é um documento de texto rolável e somente para leitura. Options.ID é substituído por id. Use Into para acessar o respectivo \*TextView.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions configura um documento monoespaçado, sem quebra de linha e somente para leitura. A aplicação é responsável pela cópia; Text retorna exatamente o texto original, incluindo as quebras de linha.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView renderiza apenas as linhas visíveis e usa as barras de rolagem nativas padrão. Trata-se de uma visualização prévia de documento, não de um editor; não há interface para seleção nem alteração.

#### Métodos

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText substitui o documento e retorna a rolagem ao canto superior esquerdo.

```go
func (v *TextView) Text() string
```


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView` com qualquer um dos nomes acima.
