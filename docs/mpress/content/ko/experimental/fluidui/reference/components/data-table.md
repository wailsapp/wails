---
title: "데이터 테이블"
description: "데이터 테이블은 한 번에 한 페이지씩 행을 표시합니다. 사용자는 열을 정렬하고, 테이블 전체를 검색하고, 행을 선택하고, 페이지 사이를 이동할 수 있으며 이 모든 작업 중에도 선택 상태가 유지됩니다. 수백 개 정도의 행에 적합하며, 그보다 많으면 데이터 그리드를 사용하세요."
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="검색 상자, 열 버튼, 정렬 가능한 열 머리글, 각 행의 체크박스, 페이지 컨트롤과 선택 개수가 있는 바닥글로 구성된 송장 데이터 테이블" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="검색 상자, 열 버튼, 정렬 가능한 열 머리글, 각 행의 체크박스, 페이지 컨트롤과 선택 개수가 있는 바닥글로 구성된 송장 데이터 테이블" width="829" height="545">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하므로 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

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

NewDataTable은 필터링, 정렬, 선택, 페이지 이동 기능을 제공하는 테이블입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*DataTable에 접근하세요.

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

DataTableColumn은 레이블이나 위치와 무관하게 열을 식별합니다. Width는 열의 최소 논리 너비이며, 표시되는 열들이 여분의 공간을 나누어 사용합니다. Compare는 사전식 정렬을 재정의하며, 예를 들어 형식이 지정된 숫자를 정렬할 때 사용합니다. Filterable인 열이 하나라도 있으면 전역 검색은 해당 열만 검색하고, 그렇지 않으면 모든 열을 검색합니다. SetColumnFilter를 사용하면 어떤 열이든 개별적으로 필터링할 수 있습니다.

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

DataTableState는 분리된 스냅샷입니다. Page는 0부터 시작하며, 선택 상태는 안정적인 행 ID에 속하므로 필터링하거나 페이지를 이동해도 유지됩니다.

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

DataTable은 네이티브 입력 필드, 버튼, 체크박스, 셀로 구성된 유지형 트리를 소유합니다. 정렬과 필터링 시 위젯을 다시 생성하지 않고 페이지 슬롯을 재사용합니다.

#### 메서드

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

VisibleRows는 현재 필터링 및 정렬된 페이지 순서대로 행의 복사본을 반환합니다.

터미널에서 이 API를 확인하려면 위에 나온 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable`을 실행하세요.
