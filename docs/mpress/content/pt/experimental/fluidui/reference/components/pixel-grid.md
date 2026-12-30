---
title: "Grade de pixels"
description: "Uma grade de pixels é uma grade ampliável de células coloridas para pixel art, editores de sprites e pequenas tabelas de valores. As células permanecem nítidas em qualquer nível de zoom, e o aplicativo pode permitir ou rejeitar edições."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="Uma grade de células na qual células vermelhas formam um coração, com uma linha abaixo indicando a linha e a coluna sob o ponteiro" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="Uma grade de células na qual células vermelhas formam um coração, com uma linha abaixo indicando a linha e a coluna sob o ponteiro" width="828" height="415">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser inserido
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid é uma grade de células que podem ser pintadas. Rows e Cols devem ser positivos. Options.ID é substituído por id. Use Into para acessar seu \*PixelGrid.

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions configura uma grade bidimensional e ampliável de células.

A grade é desenhada a partir do canto superior esquerdo quando seu conteúdo excede o widget e é centralizada quando cabe nele. As posições e os tamanhos das células são alinhados à grade de pixels do dispositivo do renderizador; assim, os limites permanecem nítidos em qualquer nível de zoom e densidade de exibição, sem acumular emendas fracionárias. Cells usa a ordem por linhas e pode ter menos elementos que Rows\*Cols; as células restantes ficam vazias.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell é uma célula endereçável de um PixelGrid. Color é o preenchimento da célula; um alfa igual a zero mantém visível o plano de fundo da grade. Text é desenhado centralizado e também é disponibilizado para inspeção, permitindo que a mesma grade exiba pixel art e pequenos valores de dados.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint endereça uma célula usando índices de linha e coluna baseados em zero.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection representa o cursor e a seleção informados aos callbacks. O cursor está sempre dentro da região.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid adiciona à interface uma grade de células de pixels. PixelGridOptions.Rows e Cols devem ser positivos; opções inválidas não alteram a interface.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid é uma grade de células retida e controlada pelo aplicativo. Ela possui o buffer de células e a seleção, é desenhada com o tema e encaminha as edições por OnEdit para que o aplicativo decida quais alterações entram em vigor. Todos os métodos devem ser executados na goroutine de atualização do aplicativo.

Teclado: as setas movem o cursor; Shift+setas amplia a seleção; Home/End move para uma extremidade da linha (Ctrl/Cmd+Home/End move para um canto da grade); Page Up/Down move por uma área de visualização; e Escape recolhe a seleção. Enter ativa, Espaço pinta a seleção com a tinta atual, Delete/Backspace a limpa e Ctrl/Cmd+A seleciona tudo. +/− do teclado numérico controla o zoom, e 0 do teclado numérico redefine o zoom como 1. O texto digitado é entregue como uma edição PixelGridText.

#### Métodos

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell retorna uma cópia de uma célula.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt resolve um ponto da janela para sua célula e o valor dessa célula.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds retorna o retângulo de uma célula na janela. Para um ponto fora da grade, retorna um retângulo de dimensões zero.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells retorna uma cópia do buffer de células em ordem por linhas.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor retorna a célula atual do cursor.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink retorna a cor de pintura configurada. Um alfa igual a zero representa a cor primária do tema.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt resolve um ponto da janela para uma célula. Pontos na margem ao redor de uma grade centralizada ou fora do widget não identificam uma célula.

```go
func (g *PixelGrid) Root() *Widget
```

Root retorna o widget retido da grade.

```go
func (g *PixelGrid) Rows() int
```

Rows e Cols retornam as dimensões da grade.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll seleciona todas as células. Ele não chama OnSelect.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection retorna a região de seleção inclusiva atual.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell substitui uma célula. Ele não invoca OnEdit.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells substitui o buffer em ordem por linhas. Um slice menor limpa as células restantes; fornecer mais células que Rows\*Cols causa um erro. Ele não invoca OnEdit.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor move o cursor e recolhe a seleção. Ele não chama OnSelect.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk altera a cor usada pela tecla Espaço e pelas edições de pintura do aplicativo. Um alfa igual a zero seleciona a cor primária do tema.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection aplica uma região inclusiva e posiciona o cursor em sua célula inferior direita. Ele não chama OnSelect.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom altera o fator de zoom. Ele retorna um erro para valores fora de MinZoom/MaxZoom e informa as alterações aceitas por OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom retorna o fator de zoom solicitado. O espaçamento é alinhado à grade de pixels do dispositivo do renderizador; portanto, o tamanho desenhado da célula pode diferir em menos de um pixel.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy multiplica o zoom atual por factor, limitado ao intervalo configurado, e informa o valor aceito por OnZoom.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid` com qualquer um dos nomes acima.
