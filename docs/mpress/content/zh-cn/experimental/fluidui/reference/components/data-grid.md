---
title: "数据网格"
description: "数据网格以列的形式显示行，用户可以对其进行排序、筛选、调整大小和重新排序，并按页查看。单元格可编辑，并在保存前进行检查。它只绘制屏幕上显示的行，因此可以容纳数千行数据。"
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="文件数据网格，包含名称、类型、大小和修改时间列；表头带有排序控件和调整大小手柄；表尾包含行数、每页行数和翻页控件" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="文件数据网格，包含名称、类型、大小和修改时间列；表头带有排序控件和调整大小手柄；表尾包含行数、每页行数和翻页控件" width="828" height="541">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型值的位置。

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

NewDataGrid 是由行和列组成的网格，支持排序、筛选和分页；列可以调整大小和重新排序，单元格可以编辑。Options.ID 会替换为 id。使用 Into 可访问其\*DataGrid。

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

DataGridOptions 用于配置网格。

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

DataGridColumn 表示网格中的一列。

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

DataGridRow 表示一行；Cells 的顺序与列的顺序一致。

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

与 NewDataGrid 和 AddTree 一样，AddDataGrid 会向 UI 添加一个数据网格。

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid 是一种紧凑表格：可通过表头排序、通过查询筛选并进行分页，且按需绘制行。所有方法都必须在 UI goroutine 上调用。

#### 方法

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout 返回当前显示顺序和列宽。返回的切片是独立副本，宿主可以安全地持久化它。ID 是稳定的列 ID。

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell 开始编辑单元格。如果该行位于其他页面，则会显示该行；没有 Editor 的列或未知行会被拒绝。

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing 返回当前正在编辑的单元格（没有时返回 ""）。

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout 恢复 DataGridOptions 中声明的顺序和列宽。

```go
func (g *DataGrid) Root() *Widget
```

Root 是网格的 widget（包含表头、行和表尾）。

```go
func (g *DataGrid) Select(id string)
```

Select 按 ID 选择一行，并显示包含该行的页面。

```go
func (g *DataGrid) Selected() string
```

Selected 是所选行的 ID（未选择时为 ""）。

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout 恢复宿主所拥有的顺序和列宽。缺失的列保留其原始相对位置和宽度；未知或重复的 ID 会被忽略。传入空布局会恢复 DataGridOptions 中声明的列和列宽。SetColumnLayout 不会调用 OnColumnsChange。

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter 保留至少有一个单元格包含 q 的行（忽略大小写）。

```go
func (g *DataGrid) SetPage(p int)
```

SetPage 显示指定页面（从零开始计数），并将页码限制在现有页面范围内。

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize 设置每页显示的行数。

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows 替换所有行，同时保留筛选、排序以及按 ID 确定的选择。

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort 按指定列对行排序（传入 "" 可恢复给定顺序）。

```go
func (g *DataGrid) State() DataGridState
```

State 是网格当前显示内容的快照。

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible 是当前页面中的行。

要在终端中阅读此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`。
