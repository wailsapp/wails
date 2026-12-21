---
title: "数据表"
description: "数据表每次显示一页数据行。用户可以对列进行排序、在整个表中搜索、勾选行以及切换页面，并且在这些操作过程中会保留选择状态。它适合几百行的数据；数据量更大时，请使用数据网格。"
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="一个发票数据表，其中包含搜索框、“列”按钮、可排序的列标题、每行的复选框，以及带有分页控件和已选数量的页脚" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="一个发票数据表，其中包含搜索框、“列”按钮、可排序的列标题、每行的复选框，以及带有分页控件和已选数量的页脚" width="829" height="545">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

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

NewDataTable 是一个支持筛选、排序、选择和分页的表。Options.ID 会被 id 替换。使用 Into 可访问其\*DataTable。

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

DataTableColumn 用于标识列，不受其标签或位置影响。Width 是该列的最小逻辑宽度；可见列会共享额外空间。Compare 会覆盖字典序，例如可用于对格式化后的数字排序。如果有任何列的 Filterable 为 true，全局搜索将只使用这些列；否则会搜索所有列。SetColumnFilter 可以单独筛选任意列。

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

DataTableState 是一个独立的快照。Page 从零开始计数；由于选择状态与稳定的行 ID 关联，因此经过筛选和分页后仍会保留。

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

DataTable 拥有一棵由原生输入控件、按钮、复选框和单元格组成的保留式树。排序和筛选会复用页面槽位，而不会重新创建控件。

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

VisibleRows 按当前页面经过筛选和排序后的顺序返回各行的副本。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable`，并使用上面的任意名称。
