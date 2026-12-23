---
title: "Tabela de dados"
description: "Uma tabela de dados exibe uma página de linhas por vez. O usuário pode ordenar uma coluna, pesquisar em toda a tabela, marcar linhas e navegar entre páginas, e a seleção é preservada durante todas essas ações. Ela é adequada para algumas centenas de linhas; para quantidades maiores, use uma grade de dados."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="Uma tabela de dados de faturas com uma caixa de pesquisa, um botão Colunas, cabeçalhos de coluna ordenáveis, uma caixa de seleção em cada linha e um rodapé com os controles de página e a contagem de itens selecionados" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="Uma tabela de dados de faturas com uma caixa de pesquisa, um botão Colunas, cabeçalhos de coluna ordenáveis, uma caixa de seleção em cada linha e um rodapé com os controles de página e a contagem de itens selecionados" width="829" height="545">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar na árvore de uma janela que aceite esse tipo de elemento.

```go
func dataTableExample() fluidui.Element {
	status := fluidui.NewText("Search, sort or select rows", fluidui.TextProps{})
	customers := []string{"Northwind Traders", "Contoso Ltd", "Fabrikam", "Adventure Works", "Tailspin Toys"}
	states := []string{"Paid", "Pending", "Overdue"}
	var rows []fluidui.DataTableRow
	for i := range 48 {
		rows = append(rows, fluidui.DataTableRow{
			ID: fmt.Sprintf("inv-%d", 1000+i),
			Cells: map[string]string{
				"invoice":  fmt.Sprintf("INV-%d", 1000+i),
				"customer": customers[i%len(customers)],
				"status":   states[i%len(states)],
				"amount":   strconv.Itoa(120 + i*37),
			},
		})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewDataTable(fluidui.DataTableOptions{
			Columns: []fluidui.DataTableColumn{
				{ID: "invoice", Label: "Invoice", Width: 120, Sortable: true},
				{ID: "customer", Label: "Customer", Width: 180, Sortable: true, Filterable: true},
				{ID: "status", Label: "Status", Width: 100, Sortable: true, Filterable: true},
				{ID: "amount", Label: "Amount ($)", Width: 100, Right: true, Sortable: true,
					// Sort the numbers by value, not by their text.
					Compare: func(a, b string) int {
						x, _ := strconv.Atoi(a)
						y, _ := strconv.Atoi(b)
						return x - y
					}},
			},
			Rows:              rows,
			PageSize:          5,
			Selectable:        true,
			FilterPlaceholder: "Search customers or status",
			OnChange: func(s fluidui.DataTableState) {
				status.Widget.Text = fmt.Sprintf("%d of %d rows, %d selected", s.FilteredRows, s.TotalRows, len(s.SelectedIDs))
			},
		}),
		status)
}
```

## API

### NewDataTable

```go
func NewDataTable(options DataTableOptions) Element
```

NewDataTable é uma tabela com filtragem, ordenação, seleção e paginação. Options.ID é substituído por id. Use Into para acessar o \*DataTable correspondente.

### DataTableOptions

```go
type DataTableOptions struct {
	ID, Parent        string
	Bounds            Rect
	Flex              *FlexStyle
	Columns           []DataTableColumn
	Rows              []DataTableRow
	PageSize          int // Defaults to 10; supported range is 1..1000.
	Selectable        bool
	FilterPlaceholder string
	OnChange          func(DataTableState)
}
```

### DataTableColumn

```go
type DataTableColumn struct {
	ID, Label                   string
	Width                       float64
	Right, Sortable, Filterable bool
	Compare                     func(a, b string) int
}
```

DataTableColumn identifica uma coluna independentemente de seu rótulo ou de sua posição. Width é a largura lógica mínima da coluna; as colunas visíveis compartilham o espaço adicional. Compare substitui a ordenação lexicográfica, por exemplo, para ordenar números formatados. Se alguma coluna for Filterable, a pesquisa global usará apenas essas colunas; caso contrário, pesquisará em todas as colunas. SetColumnFilter permite filtrar qualquer coluna individualmente.

### DataTableRow

```go
type DataTableRow struct {
	ID    string
	Cells map[string]string
}
```

### DataTableState

```go
type DataTableState struct {
	Filter                                             string
	ColumnFilters                                      map[string]string
	Sort                                               DataTableSort
	Page, PageSize, TotalRows, FilteredRows, PageCount int
	SelectedIDs, HiddenColumns                         []string
}
```

DataTableState é um instantâneo independente. Page usa índice baseado em zero, e a seleção é preservada durante a filtragem e a paginação porque está associada a IDs de linha estáveis.

### UI.AddDataTable

```go
func (ui *UI) AddDataTable(options DataTableOptions) (*DataTable, error)
```

### DataTable

```go
type DataTable struct {
	// contains filtered or unexported fields
}
```

DataTable mantém uma árvore persistente de campos de entrada, botões, caixas de seleção e células nativos. A ordenação e a filtragem reutilizam os espaços reservados às linhas da página em vez de recriar widgets.

#### Métodos

```go
func (t *DataTable) Root() *Widget
```

```go
func (t *DataTable) SelectPage(selected bool)
```

```go
func (t *DataTable) SetColumnFilter(id, query string) error
```

```go
func (t *DataTable) SetColumnVisible(id string, visible bool) error
```

```go
func (t *DataTable) SetFilter(query string)
```

```go
func (t *DataTable) SetPage(page int) error
```

```go
func (t *DataTable) SetPageSize(size int) error
```

```go
func (t *DataTable) SetRowSelected(id string, selected bool) error
```

```go
func (t *DataTable) SetRows(rows []DataTableRow) error
```

```go
func (t *DataTable) SetSort(order DataTableSort) error
```

```go
func (t *DataTable) State() DataTableState
```

```go
func (t *DataTable) VisibleRows() []DataTableRow
```

VisibleRows retorna cópias das linhas na ordem atual da página após a filtragem e a ordenação.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable` usando qualquer um dos nomes acima.
