---
title: "Data grid"
description: "A data grid shows rows in columns the user can sort, filter, resize and reorder, a page at a time. Cells can be edited and checked before they are kept. Only the rows on screen are drawn, so it holds thousands."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="A data grid of files with Name, Kind, Size and Modified columns, a header with sort and resize handles, and a footer with the row count, page size and page controls" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="A data grid of files with Name, Kind, Size and Modified columns, a header with sort and resize handles, and a footer with the row count, page size and page controls" width="828" height="541">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func dataGridExample() fluidui.Element {
	status := fluidui.NewText("grid-status", "Choose a row", fluidui.TextProps{})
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
	return fluidui.NewFlex("grid-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewDataGrid("files", fluidui.DataGridOptions{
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
		}),
		status)
}
```

## API

### NewDataGrid

```go
func NewDataGrid(id string, o DataGridOptions) Element
```

NewDataGrid is a grid of rows and columns, sorted, filtered and paged, whose columns can be resized and reordered and whose cells can be edited. Options.ID is replaced by id. Use Into to reach its \*DataGrid.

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

DataGridOptions configure a grid.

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

DataGridColumn is one column of a grid.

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

DataGridRow is one row; Cells are in the order of the columns.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid adds a data grid to the UI, as NewDataGrid and AddTree do.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid is a dense table: sortable by its headers, filtered by a query, and paged, over rows painted on demand. All methods belong on the UI goroutine.

#### Methods

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout returns the current display order and widths. The slice is detached and safe for the host to persist. IDs are the stable column IDs.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell starts editing a cell. The row is revealed when it is on another page; a column without an Editor or an unknown row is rejected.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing reports the cell that is being edited ("" when none).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout restores the order and widths declared in DataGridOptions.

```go
func (g *DataGrid) Root() *Widget
```

Root is the grid's widget (headers, rows and footer).

```go
func (g *DataGrid) Select(id string)
```

Select selects a row by ID, showing the page that holds it.

```go
func (g *DataGrid) Selected() string
```

Selected is the ID of the selected row ("" for none).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout restores a host-owned order and widths. Missing columns keep their original relative position and width; unknown or duplicate IDs are ignored. Passing an empty layout restores the columns and widths declared in DataGridOptions. SetColumnLayout does not call OnColumnsChange.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter keeps the rows with a cell that contains q (ignoring case).

```go
func (g *DataGrid) SetPage(p int)
```

SetPage shows a page (zero-based), clamped to the pages there are.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize sets how many rows a page shows.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows replaces the rows, keeping the filter, the sort and the selection by ID.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort orders the rows by a column ("" restores the given order).

```go
func (g *DataGrid) State() DataGridState
```

State is a snapshot of what the grid shows.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible are the rows of the current page.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`, with any name above.
