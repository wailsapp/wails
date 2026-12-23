---
title: "Visualização de Markdown"
description: "Uma visualização de Markdown exibe texto formatado: títulos, listas, tabelas, blocos de código, links e imagens. Ela ajusta o texto à sua largura, permite rolagem e seleção de texto pelo usuário e encaminha os cliques em links ao seu código, em vez de abri-los."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="Um documento Markdown com o título Primeiros passos, um link, uma tabela de comandos com duas colunas, um bloco de código Go e, abaixo, uma linha para o último link" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="Um documento Markdown com o título Primeiros passos, um link, uma tabela de comandos com duas colunas, um bloco de código Go e, abaixo, uma linha para o último link" width="723" height="469">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite um.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView é um documento Markdown dentro de uma área de rolagem normal ou, com Options.AutoHeight, uma coluna com a mesma altura do documento. Options.ID é substituído por id. Use Into para acessar o \*MarkdownView correspondente.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions configura um documento Markdown somente leitura. O visualizador faz rolagem vertical, ajusta o texto à sua área de exibição e renderiza textos e formas usando o mesmo desenho por GPU que o restante da biblioteca de componentes.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView monta um documento Markdown nativo dentro de uma área de rolagem normal. O texto é disposto com o medidor da UI ou com uma alternativa determinística quando um chamador sem interface gráfica não fornece um.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView é um documento nativo persistente. SetText reanalisa o código-fonte e retorna a área de exibição ao topo, como TextView.

#### Métodos

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection grava no clipboard do sistema host o Markdown original dos blocos abrangidos, quando o mapeamento para o código-fonte está disponível.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection grava o texto sem formatação selecionado no clipboard do sistema host. Uma seleção vazia não altera o clipboard. O visualizador nunca grava HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images retorna as imagens do layout atual. Chame Layout após WaitForImages para observar os carregamentos concluídos e seus limites finais.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll seleciona todo o texto sem formatação do documento.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown retorna o Markdown original normalizado que abrange as linhas visuais selecionadas. Seleções parciais são expandidas para todo o bloco de origem que corresponde a cada linha abrangida, portanto o resultado é sempre um Markdown válido. O valor booleano é false quando alguma linha abrangida não tem um intervalo de origem.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText retorna o texto selecionado na ordem do documento. As linhas visuais quebradas automaticamente são unidas; quebras explícitas e limites de blocos permanecem como novas linhas.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection retorna a âncora e o cursor ativo como deslocamentos em runas no texto sem formatação linearizado do documento.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection posiciona a âncora e o cursor ativo. Os deslocamentos são limitados ao texto sem formatação atual. A seleção exige que o documento já tenha sido medido; chame o método após o layout ou em um callback de evento.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText substitui o código-fonte e retorna o visualizador ao topo. Uma visualização com AutoHeight assume a altura do novo documento no próximo layout.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages bloqueia até que todos os carregamentos de imagens pendentes terminem ou ctx seja encerrado. Chame-o em uma goroutine da aplicação; a decodificação de imagens nunca é executada na goroutine da UI, portanto a visualização pode continuar renderizando seus espaços reservados enquanto isso.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` com qualquer um dos nomes acima.
