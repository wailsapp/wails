---
title: "データグリッド"
description: "データグリッドは、ユーザーが並べ替え、絞り込み、サイズ変更、並べ替えを行える列に行をページ単位で表示します。セルは確定前に編集および検証できます。画面上の行だけを描画するため、数千行を保持できます。"
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="名前、種類、サイズ、更新日時の列、並べ替えとサイズ変更のハンドルを備えたヘッダー、および行数、ページサイズ、ページ操作を備えたフッターがあるファイルのデータグリッド" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="名前、種類、サイズ、更新日時の列、並べ替えとサイズ変更のハンドルを備えたヘッダー、および行数、ページサイズ、ページ操作を備えたフッターがあるファイルのデータグリッド" width="828" height="541">
</figure>

## 例

これは上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

NewDataGridは、並べ替え、絞り込み、ページ分割が可能な行と列のグリッドです。列はサイズ変更と並べ替えが可能で、セルは編集できます。Options.IDはidに置き換えられます。Intoを使用して、その\*DataGridにアクセスします。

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

DataGridOptionsはグリッドを構成します。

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

DataGridColumnはグリッドの1列を表します。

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

DataGridRowは1行を表します。Cellsは列と同じ順序です。

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGridは、NewDataGridやAddTreeと同様に、UIにデータグリッドを追加します。

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGridは高密度のテーブルです。必要に応じて描画される行に対して、ヘッダーによる並べ替え、クエリによる絞り込み、ページ分割を行えます。すべてのメソッドはUI goroutine上で呼び出す必要があります。

#### メソッド

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayoutは、現在の表示順序と幅を返します。スライスは独立しているため、ホストが安全に永続化できます。IDsは安定した列IDです。

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCellはセルの編集を開始します。行が別のページにある場合は、その行が表示されます。Editorのない列または不明な行は拒否されます。

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editingは編集中のセルを報告します（編集中のセルがない場合は""）。

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayoutは、DataGridOptionsで宣言された順序と幅を復元します。

```go
func (g *DataGrid) Root() *Widget
```

Rootはグリッドのウィジェット（ヘッダー、行、フッター）です。

```go
func (g *DataGrid) Select(id string)
```

SelectはIDで行を選択し、その行を含むページを表示します。

```go
func (g *DataGrid) Selected() string
```

Selectedは選択された行のIDです（選択されていない場合は""）。

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayoutは、ホストが所有する順序と幅を復元します。指定されていない列は、元の相対位置と幅を維持します。不明なIDまたは重複したIDは無視されます。空のレイアウトを渡すと、DataGridOptionsで宣言された列と幅が復元されます。SetColumnLayoutはOnColumnsChangeを呼び出しません。

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilterは、qを含むセルがある行だけを残します（大文字と小文字は区別しません）。

```go
func (g *DataGrid) SetPage(p int)
```

SetPageはページ（0始まり）を表示します。値は存在するページの範囲内に制限されます。

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSizeは、1ページに表示する行数を設定します。

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRowsは行を置き換え、絞り込み、並べ替え、およびIDによる選択を維持します。

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSortは列で行を並べ替えます（""を指定すると、与えられた順序に戻します）。

```go
func (g *DataGrid) State() DataGridState
```

Stateは、グリッドの表示内容のスナップショットです。

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visibleは現在のページの行です。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`を実行します。
