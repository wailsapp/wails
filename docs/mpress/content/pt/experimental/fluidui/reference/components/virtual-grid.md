---
title: "Grade virtual"
description: "Uma grade virtual exibe muitos cartões do mesmo tamanho no maior número de colunas possível e os reorganiza quando a janela é redimensionada. Assim como a lista virtual, ela renderiza apenas os cartões visíveis na tela, mantendo ágil até mesmo uma coleção com milhares de itens."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="Uma grade de cartões de fotos, cada um com uma prévia colorida e um nome de arquivo, com um cartão selecionado e uma linha abaixo indicando qual" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="Uma grade de cartões de fotos, cada um com uma prévia colorida e um nome de arquivo, com um cartão selecionado e uma linha abaixo indicando qual" width="827" height="516">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite um.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid é uma grade responsiva que renderiza apenas os cartões visíveis. Options.ID é substituído por id. Use Into para acessar seu \*VirtualGrid.

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions configura uma grade responsiva que renderiza apenas as linhas contidas em sua área de visualização. Os cartões têm o mesmo tamanho, reorganizam-se em colunas à medida que a área de visualização é redimensionada e são referenciados por um ID de item estável. O aplicativo mantém os dados e renderiza um cartão por vez; por isso, uma coleção de cem mil cartões não custa mais do que sua área de visualização.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem é um cartão de uma VirtualGrid. ID deve ser exclusivo e não pode estar vazio: ele é a identidade estável do item entre atualizações, de modo que substituir ou reordenar a coleção mantém a seleção e o foco no mesmo cartão. Data é opaco para a grade; o callback Paint do aplicativo pode usá-lo para renderizar o cartão.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState contém as informações sobre o cartão fornecidas à função que o renderiza.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid adiciona uma grade de cartões responsiva e virtualizada.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid é uma grade de cartões uniformes, com seleção única, navegação por teclado e renderização sob demanda. As colunas se reorganizam conforme a área de visualização. Todos os métodos devem ser executados na goroutine da UI.

Teclado: as teclas de seta percorrem a grade (Esquerda/Direita, um cartão por vez; Cima/Baixo, uma linha por vez), Home/End saltam para o primeiro e o último cartão, Page Up/Page Down avançam ou recuam o equivalente a uma área de visualização de linhas, Enter ativa e Espaço seleciona.

#### Métodos

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt retorna o cartão sob um ponto nas coordenadas da janela ("" se não houver nenhum).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds retorna o retângulo de um cartão na área de visualização (vazio se o cartão estiver fora dela).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal rola a grade para trazer um cartão para a área de visualização.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select seleciona um cartão pelo ID e o traz para a área de visualização; "" limpa a seleção. Ele não invoca OnSelect.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems substitui a coleção e mantém a seleção, o foco e o estado de ponteiro sobre o item quando os respectivos IDs ainda existem. Ele não invoca callbacks. IDs inválidos ou duplicados deixam a grade inalterada e retornam um erro.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid` com qualquer um dos nomes acima.
