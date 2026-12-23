---
title: "資料網格"
description: "資料網格會以欄顯示資料列，使用者可以排序、篩選、調整欄寬及重新排列欄位，並逐頁瀏覽。儲存儲存格的編輯內容前，可以先進行檢查。系統只會繪製畫面上的資料列，因此可容納數千筆資料。"
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="檔案資料網格，包含名稱、種類、大小和修改時間欄；表頭具有排序與調整欄寬的控點，頁尾則包含資料列數、每頁筆數及分頁控制項" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="檔案資料網格，包含名稱、種類、大小和修改時間欄；表頭具有排序與調整欄寬的控點，頁尾則包含資料列數、每頁筆數及分頁控制項" width="828" height="541">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹接受此類項目的任何位置。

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

NewDataGrid 是由資料列與欄組成的網格，可排序、篩選及分頁；其欄可調整寬度及重新排列，儲存格也可編輯。Options.ID 會由 id 取代。使用 Into 取得其\*DataGrid。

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

DataGridOptions 用於設定網格。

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

DataGridColumn 代表網格中的一個欄。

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

DataGridRow 代表一個資料列；Cells 的順序與欄的順序相同。

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid 會將資料網格加入 UI，方式與 NewDataGrid 和 AddTree 相同。

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid 是緊湊型表格：可透過表頭排序、依查詢條件篩選及分頁，並按需繪製資料列。所有方法都必須在 UI goroutine 上執行。

#### 方法

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout 會傳回目前的顯示順序和欄寬。傳回的 slice 是獨立副本，宿主可安全地將其持久化。ID 是穩定的欄 ID。

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell 會開始編輯儲存格。如果資料列位於其他頁面，系統會顯示該資料列；若欄沒有 Editor 或資料列未知，則會拒絕編輯。

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing 會回報目前正在編輯的儲存格（沒有時為 ""）。

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout 會還原 DataGridOptions 中宣告的欄順序和寬度。

```go
func (g *DataGrid) Root() *Widget
```

Root 是網格的 widget（包含表頭、資料列及頁尾）。

```go
func (g *DataGrid) Select(id string)
```

Select 會依 ID 選取資料列，並顯示包含該資料列的頁面。

```go
func (g *DataGrid) Selected() string
```

Selected 是所選資料列的 ID（未選取時為 ""）。

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout 會還原由宿主擁有的欄順序和寬度。缺少的欄會保留其原始相對位置和寬度；未知或重複的 ID 會被忽略。傳入空的版面配置時，會還原 DataGridOptions 中宣告的欄及其寬度。SetColumnLayout 不會呼叫 OnColumnsChange。

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter 會保留含有包含 q 之儲存格的資料列（不區分大小寫）。

```go
func (g *DataGrid) SetPage(p int)
```

SetPage 會顯示指定頁面（從零開始編號），並將頁碼限制在現有頁面範圍內。

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize 會設定每頁顯示的資料列數。

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows 會取代資料列，同時保留篩選條件、排序及依 ID 識別的選取項目。

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort 會依指定欄排序資料列（傳入 "" 會還原給定的順序）。

```go
func (g *DataGrid) State() DataGridState
```

State 是網格目前顯示內容的快照。

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible 是目前頁面的資料列。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`。
