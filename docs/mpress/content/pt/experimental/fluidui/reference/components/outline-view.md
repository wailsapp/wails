---
title: "Visão de estrutura de tópicos"
description: "Uma visão de estrutura de tópicos mostra uma árvore grande cujos nós você fornece sob demanda, como os elementos de um documento. Nós fechados mostram um resumo, e nós abertos mostram sua linha de fechamento."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="Uma visão de estrutura de tópicos de um documento HTML com html, body e main abertos, cada elemento representado como uma tag e, abaixo, uma linha indicando qual elemento está selecionado" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="Uma visão de estrutura de tópicos de um documento HTML com html, body e main abertos, cada elemento representado como uma tag e, abaixo, uma linha indicando qual elemento está selecionado" width="417" height="237">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView é uma árvore dos nós de um documento, lidos de Source à medida que as linhas entram em exibição, mantendo a rapidez independentemente da quantidade de nós. Options.ID é substituído por id. Use Into para acessar seu \*OutlineView.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource fornece sob demanda os nós de uma estrutura de tópicos, por meio de IDs estáveis. Os filhos são solicitados quando um nó é expandido, portanto uma árvore grande só consome recursos para a parte que está aberta.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow é o que uma estrutura de tópicos desenha para um nó.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView adiciona uma visão de estrutura de tópicos à UI, assim como NewOutlineView e AddTree.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView é uma árvore virtualizada cujas linhas são segmentos coloridos de texto monoespaçado, com linhas de fechamento e resumos recolhidos, como um inspetor de marcação exibe um documento. Todos os métodos devem ser executados na goroutine da UI.

#### Métodos

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll abre um nó e seus descendentes até a quantidade de níveis indicada por depth (0: somente o nó), sem invocar OnExpand.

```go
func (t *OutlineView) Expanded() []string
```

Expanded lista os nós abertos, sem uma ordem específica.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh relê a origem, preservando a expansão e a seleção por ID.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal abre os ancestrais de um nó e rola sua linha para dentro da área visível, sem alterar a seleção.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds é o retângulo da linha de um nó dentro da área de exibição.

```go
func (t *OutlineView) RowID(index int) string
```

RowID é o nó correspondente ao índice da linha (uma linha de fechamento retorna seu nó).

```go
func (t *OutlineView) Select(id string)
```

Select revela um nó (abrindo seus ancestrais) e o seleciona sem invocar OnSelect; "" limpa a seleção.

```go
func (t *OutlineView) Selected() string
```

Selected é o ID do nó selecionado ("" quando não há nenhum); Hovered é o ID do nó sob o ponteiro.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded abre ou fecha um nó sem invocar OnExpand.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights marca nós (correspondências de pesquisa) com uma linha tonalizada.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource substitui a origem dos nós e reconstrói as linhas; a expansão e a seleção dos IDs que ainda existem na nova origem são preservadas.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView` com qualquer um dos nomes acima.
