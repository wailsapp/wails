---
title: "資料表格"
description: "資料表格一次顯示一頁的資料列。使用者可以排序欄、搜尋整個表格、勾選資料列及切換頁面，而且在這些操作後仍會保留選取狀態。它適合數百列資料；若資料更多，請使用資料網格。"
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="發票資料表格，包含搜尋方塊、「欄」按鈕、可排序的欄標題、每列的核取方塊，以及含有分頁控制項與選取數量的頁尾" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="發票資料表格，包含搜尋方塊、「欄」按鈕、可排序的欄標題、每列的核取方塊，以及含有分頁控制項與選取數量的頁尾" width="829" height="545">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何可接受此項目的位置。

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

NewDataTable 是具備篩選、排序、選取和分頁功能的表格。Options.ID 會由 id 取代。請使用 Into 存取其\*DataTable。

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

DataTableColumn 可獨立於欄的標籤或位置識別該欄。Width 是其最小邏輯寬度；可見欄會共用額外空間。Compare 會覆寫字典順序，例如用於排序已格式化的數字。如果有任何欄的 Filterable 已啟用，全域搜尋只會使用這些欄；否則會搜尋所有欄。SetColumnFilter 可以個別篩選任何欄。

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

DataTableState 是獨立的快照。Page 從零開始計數；由於選取狀態屬於穩定的資料列 ID，因此經過篩選和分頁後仍會保留。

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

DataTable 擁有由原生輸入控制項、按鈕、核取方塊和儲存格組成的保留式樹狀結構。排序和篩選會重複使用頁面槽位，而不會重新建立小工具。

#### 方法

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

VisibleRows 會依目前頁面經篩選及排序後的順序，傳回資料列的複本。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable`，並使用上方任一名稱。
