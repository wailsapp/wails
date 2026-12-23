---
title: "Таблица данных"
description: "Таблица данных отображает строки постранично. Пользователь может сортировать столбцы, выполнять поиск по всей таблице, отмечать строки и переходить между страницами — выбранные строки при этом сохраняются. Такая таблица подходит для нескольких сотен строк; для большего количества используйте грид данных."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="Таблица данных со счетами, строкой поиска, кнопкой «Столбцы», сортируемыми заголовками столбцов, флажком в каждой строке и нижней панелью с элементами постраничной навигации и количеством выбранных строк" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="Таблица данных со счетами, строкой поиска, кнопкой «Столбцы», сортируемыми заголовками столбцов, флажком в каждой строке и нижней панелью с элементами постраничной навигации и количеством выбранных строк" width="829" height="545">
</figure>

## Пример

Это код, который сформировал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такое значение.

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

NewDataTable — это таблица с фильтрацией, сортировкой, выбором строк и постраничным отображением. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к соответствующему \*DataTable.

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

DataTableColumn идентифицирует столбец независимо от его подписи или положения. Width задаёт его минимальную логическую ширину; видимые столбцы делят дополнительное пространство между собой. Compare переопределяет лексикографический порядок, например для сортировки форматированных чисел. Если хотя бы у одного столбца задано свойство Filterable, глобальный поиск выполняется только по таким столбцам; в противном случае — по всем столбцам. Метод SetColumnFilter позволяет фильтровать любой столбец отдельно.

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

DataTableState — это независимый снимок состояния. Нумерация Page начинается с нуля, а выбранные строки сохраняются при фильтрации и постраничном отображении, поскольку выбор привязан к стабильным идентификаторам строк.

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

DataTable владеет сохраняемым деревом нативных полей ввода, кнопок, флажков и ячеек. При сортировке и фильтрации слоты страницы используются повторно, а виджеты не создаются заново.

#### Методы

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

VisibleRows возвращает копии строк в текущем порядке отфильтрованной и отсортированной страницы.

Чтобы просмотреть документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable`, указав любое из приведённых выше имён.
