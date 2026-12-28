---
title: "Campo de pesquisa"
description: "Um campo de pesquisa é uma entrada de texto com uma lupa e um botão para limpar, criada para localizar itens em um documento. Ele informa a consulta e oferece ações para avançar e voltar entre as correspondências."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="Um campo de pesquisa com um ícone de lupa, o texto de espaço reservado Localizar um arquivo e, à direita, setas para avançar e voltar, acima de uma linha de status que exibe 5 arquivos" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="Um campo de pesquisa com um ícone de lupa, o texto de espaço reservado Localizar um arquivo e, à direita, setas para avançar e voltar, acima de uma linha de status que exibe 5 arquivos" width="511" height="137">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField retorna o SearchField como um elemento. Use Into para acessar seu \*SearchField.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps configura um campo de pesquisa: uma entrada de consulta com uma legenda de status e ações para avançar e voltar. Enter avança para a próxima correspondência, Shift+Enter volta para a anterior e Escape limpa a consulta.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField é um elemento composto; use Element para montá-lo e, depois, os métodos para lê-lo e atualizá-lo.

#### Métodos

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus exibe uma contagem de correspondências, como "3 de 12".

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`, usando qualquer um dos nomes acima.
