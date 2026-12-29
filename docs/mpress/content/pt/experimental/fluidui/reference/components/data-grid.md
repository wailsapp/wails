---
title: "Grade de dados"
description: "Uma grade de dados exibe linhas em colunas que o usuário pode classificar, filtrar, redimensionar e reordenar, uma página por vez. As células podem ser editadas e validadas antes de serem mantidas. Somente as linhas visíveis na tela são desenhadas, portanto ela comporta milhares delas."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="Uma grade de dados de arquivos com as colunas Nome, Tipo, Tamanho e Modificado, um cabeçalho com controles de classificação e redimensionamento e um rodapé com a contagem de linhas, o tamanho da página e os controles de paginação" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="Uma grade de dados de arquivos com as colunas Nome, Tipo, Tamanho e Modificado, um cabeçalho com controles de classificação e redimensionamento e um rodapé com a contagem de linhas, o tamanho da página e os controles de paginação" width="828" height="541">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar onde a árvore de uma janela aceite um.

```go
func dataGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a row", fluidui.TextProps{})
	kinds := []string{"design", "script", "image", "audio", "video", "font"}
	var rows []fluidui.DataGridRow
	for i := range 240 {
		name, kind := fmt.Sprintf("asset-%03d", i), kinds[i%len(kinds)]
		size, day := float64(i*7+9)*1.3, i%28+1
		rows = append(rows, fluidui.DataGridRow{
			ID:    name,
			Cells: []string{name, kind, fmt.Sprintf("%.1f kB", size), fmt.Sprintf("Oct %d, 2026", day)},
			// What each column sorts by: sizes and dates by value, not by their text.
			SortKeys: []string{name, kind, fmt.Sprintf("%08.1f", size), fmt.Sprintf("%02d", day)},
		})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewDataGrid(fluidui.DataGridOptions{
			Columns: []fluidui.DataGridColumn{
				{ID: "name", Title: "Name", Width: 200, MinWidth: 120},
				{ID: "kind", Title: "Kind", Width: 100},
				{ID: "size", Title: "Size", Width: 100, Right: true},
				{ID: "modified", Title: "Modified", Width: 130},
			},
			Rows:     rows,
			PageSize: 50,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(320)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}).ID("files"),
		status)
}
```

## API

### NewDataGrid

```go
func NewDataGrid(o DataGridOptions) Element
```

NewDataGrid é uma grade de linhas e colunas, classificadas, filtradas e paginadas, cujas colunas podem ser redimensionadas e reordenadas e cujas células podem ser editadas. Options.ID é substituído por id. Use Into para acessar seu \*DataGrid.

### DataGridOptions

```go
type DataGridOptions struct {
	ID, Parent string
	Flex       *FlexStyle
	Columns    []DataGridColumn
	Rows       []DataGridRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	FixedRowHeight      bool // preserve intentional fixed row and header heights
	// FontFamily defaults to the UI face. Code grids can choose MonospaceFont;
	// individual numeric columns can override it without affecting prose.
	FontFamily FontFamily
	// PageSize (25) is how many rows a page shows; PageSizes (10, 25, 50, 100)
	// are the choices the footer cycles through.
	PageSize  int
	PageSizes []int
	// Empty is shown when there are no rows ("No rows").
	Empty string
	// ColumnLayout restores a host-owned column order and widths. Missing
	// columns keep their original position and width; unknown IDs are ignored.
	ColumnLayout []DataGridColumnLayout
	// OnColumnsChange receives the display order and widths after a resize or
	// reorder. The slice is detached; the host owns its persistence.
	OnColumnsChange func([]DataGridColumnLayout)
	// Direction defaults to LeftToRight. RightToLeft mirrors the visual column
	// order and flips pointer and keyboard reorder directions while IDs, sort
	// and cell data stay in their logical order.
	Direction Direction

	OnSelect, OnActivate, OnHover func(id string)
	// OnCellCommit reports a validated edit. Rows stay application-owned: the
	// grid updates its own row copy and the application can persist the value,
	// for example by calling SetRows with its updated model.
	OnCellCommit func(rowID, columnID, value string)
}
```

DataGridOptions configura uma grade.

### DataGridColumn

```go
type DataGridColumn struct {
	ID, Title string
	// Width seeds the column width (80 by default) and Grow shares the rest of
	// the width between the columns (1 by default). A user resize updates the
	// live width without changing the identity of the column.
	Width, Grow float64
	// MinWidth and MaxWidth bound pointer and keyboard resizing. MinWidth
	// defaults to 32 logical pixels; zero MaxWidth means the available width.
	// The grid still shrinks columns proportionally in a window too narrow for
	// all of their minimums.
	MinWidth, MaxWidth float64
	// Right aligns the cells to the trailing edge (numbers).
	Right bool
	// Muted de-emphasizes metadata such as a row number. Content columns use
	// the normal foreground, including the first column.
	Muted bool
	// FontFamily overrides the grid's typeface for this column's cells.
	FontFamily FontFamily
	// Editor opts the column into in-place editing. Enter or F2 starts an edit
	// on the current cell and a double-click starts one under the pointer.
	Editor DataGridCellEditor
	// Validate checks a committed value. A non-nil error keeps the editor open,
	// marks it invalid, and shows the error until the next commit attempt or
	// until the edit is cancelled. Nil accepts every value.
	Validate func(value string) error
}
```

DataGridColumn representa uma coluna de uma grade.

### DataGridRow

```go
type DataGridRow struct {
	ID    string
	Cells []string
	// SortKeys, when given, are what a column sorts by in place of its cell's
	// text (a byte count shown as "12.3 kB" sorts by 12300).
	SortKeys []string
	// Link marks the row as something that can be revealed elsewhere.
	Link bool
}
```

DataGridRow representa uma linha; Cells seguem a ordem das colunas.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid adiciona uma grade de dados à interface do usuário, assim como NewDataGrid e AddTree.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid é uma tabela compacta: classificável por seus cabeçalhos, filtrada por uma consulta e paginada, com linhas desenhadas sob demanda. Todos os métodos devem ser executados na goroutine da interface do usuário.

#### Métodos

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout retorna a ordem de exibição e as larguras atuais. O slice é independente e pode ser persistido com segurança pelo host. Os IDs são os identificadores estáveis das colunas.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell inicia a edição de uma célula. A linha é exibida quando está em outra página; uma coluna sem Editor ou uma linha desconhecida é rejeitada.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing informa a célula que está sendo editada ("" quando não há nenhuma).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout restaura a ordem e as larguras declaradas em DataGridOptions.

```go
func (g *DataGrid) Root() *Widget
```

Root é o widget da grade (cabeçalhos, linhas e rodapé).

```go
func (g *DataGrid) Select(id string)
```

Select seleciona uma linha pelo ID e exibe a página que a contém.

```go
func (g *DataGrid) Selected() string
```

Selected é o ID da linha selecionada ("" quando não há nenhuma).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout restaura uma ordem e larguras pertencentes ao host. As colunas ausentes mantêm sua posição relativa e largura originais; IDs desconhecidos ou duplicados são ignorados. Passar um layout vazio restaura as colunas e larguras declaradas em DataGridOptions. SetColumnLayout não chama OnColumnsChange.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter mantém as linhas que tenham uma célula contendo q (sem diferenciar maiúsculas de minúsculas).

```go
func (g *DataGrid) SetPage(p int)
```

SetPage exibe uma página (com índice iniciado em zero), limitando o valor ao intervalo de páginas existentes.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize define quantas linhas uma página exibe.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows substitui as linhas, mantendo o filtro, a classificação e a seleção por ID.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort ordena as linhas por uma coluna ("" restaura a ordem fornecida).

```go
func (g *DataGrid) State() DataGridState
```

State é um instantâneo do que a grade exibe.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible contém as linhas da página atual.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` com qualquer um dos nomes acima.
