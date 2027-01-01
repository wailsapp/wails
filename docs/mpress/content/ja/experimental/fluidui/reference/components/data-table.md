---
title: "データテーブル"
description: "データテーブルは、行を1ページずつ表示します。ユーザーは列の並べ替え、テーブル全体の検索、行の選択、ページ間の移動を行うことができ、その間も選択状態は維持されます。数百行程度に適しています。それ以上の場合はデータグリッドを使用してください。"
slug: "experimental/fluidui/reference/components/data-table"
sourcePath: "experimental/fluidui/reference/components/data-table.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-table-dark.webp?theme=dark" alt="検索ボックス、［列］ボタン、並べ替え可能な列ヘッダー、各行のチェックボックス、およびページ操作と選択件数を表示するフッターを備えた請求書のデータテーブル" width="829" height="545">
<img src="/assets/fluidui/reference/data-table-light.webp?theme=light" alt="検索ボックス、［列］ボタン、並べ替え可能な列ヘッダー、各行のチェックボックス、およびページ操作と選択件数を表示するフッターを備えた請求書のデータテーブル" width="829" height="545">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーがその型を受け取る任意の場所に配置できます。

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

NewDataTable は、フィルタリング、並べ替え、選択、ページングに対応したテーブルです。Options.ID は id に置き換えられます。内部の \*DataTable にアクセスするには Into を使用します。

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

DataTableColumn は、ラベルや位置に依存せずに列を識別します。Width は列の論理上の最小幅です。余分なスペースは表示されている列で分配されます。Compare を指定すると辞書順の並べ替えを上書きできます。たとえば、書式設定された数値の並べ替えに使用します。Filterable の列が1つでもある場合、グローバル検索ではそれらの列だけが使用されます。それ以外の場合は、すべての列が検索されます。SetColumnFilter を使用すると、任意の列を個別にフィルタリングできます。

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

DataTableState は、切り離されたスナップショットです。Page はゼロ始まりです。選択状態は安定した行 ID に属するため、フィルタリングやページ移動を行っても維持されます。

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

DataTable は、ネイティブの入力欄、ボタン、チェックボックス、セルで構成される保持型ツリーを所有します。並べ替えとフィルタリングでは、ウィジェットを再作成せずにページスロットを再利用します。

#### メソッド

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

VisibleRows は、現在のフィルタリングおよび並べ替え後のページ順で、行のコピーを返します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataTable` を実行します。
