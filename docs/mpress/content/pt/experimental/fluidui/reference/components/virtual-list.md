---
title: "Lista virtual"
description: "Uma lista virtual permite percorrer uma lista muito longa de linhas. Você mantém os dados e renderiza uma linha por vez; somente as linhas visíveis na tela são renderizadas, portanto, cem mil linhas não custam mais do que uma dúzia."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="Uma lista rolável de linhas de log numeradas em fonte monoespaçada, com uma linha abaixo indicando qual delas" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="Uma lista rolável de linhas de log numeradas em fonte monoespaçada, com uma linha abaixo indicando qual delas" width="826" height="427">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite um.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList renderiza apenas as linhas visíveis de uma lista longa. Options.ID é substituído por id. Use Into para acessar sua \*VirtualList.

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions configura uma lista que renderiza apenas as linhas visíveis. As linhas são acessadas por índice; a aplicação mantém os dados, e o renderizador desenha uma linha por vez, portanto, uma lista de cem mil linhas não custa mais do que sua área de visualização.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState contém as informações fornecidas ao renderizador de uma linha sobre essa linha.

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList é uma lista de linhas uniformes, renderizadas sob demanda, que permite seleção única e navegação pelo teclado. Todos os métodos devem ser executados na goroutine da UI.

#### Métodos

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal rola a lista para exibir uma linha na área de visualização.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt é a linha localizada sob um ponto nas coordenadas da janela; retorna -1 quando não há nenhuma.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds é o retângulo de uma linha na área de visualização (vazio quando a linha está fora dela).

```go
func (l *VirtualList) Select(index int)
```

Select seleciona e exibe uma linha (-1 limpa a seleção) sem invocar OnSelect.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount altera o número de linhas e mantém a seleção quando ela ainda existe. Ele não invoca callbacks.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList` com qualquer um dos nomes acima.
