---
title: "데이터 그리드"
description: "데이터 그리드는 사용자가 정렬, 필터링, 크기 조절 및 순서 변경을 할 수 있는 열에 행을 페이지 단위로 표시합니다. 셀은 저장하기 전에 편집하고 검사할 수 있습니다. 화면에 있는 행만 그리므로 수천 개의 행을 처리할 수 있습니다."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="이름, 종류, 크기 및 수정일 열이 있고, 정렬 및 크기 조절 핸들이 있는 머리글과 행 수, 페이지 크기 및 페이지 컨트롤이 있는 바닥글을 갖춘 파일 데이터 그리드" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="이름, 종류, 크기 및 수정일 열이 있고, 정렬 및 크기 조절 핸들이 있는 머리글과 행 수, 페이지 크기 및 페이지 컨트롤이 있는 바닥글을 갖춘 파일 데이터 그리드" width="828" height="541">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 어느 곳에나 넣을 수 있습니다.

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

NewDataGrid는 행과 열로 구성된 그리드로, 정렬, 필터링 및 페이지 분할이 가능하며 열의 크기와 순서를 변경하고 셀을 편집할 수 있습니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*DataGrid에 접근하십시오.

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

DataGridOptions는 그리드를 구성합니다.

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

DataGridColumn은 그리드의 열 하나입니다.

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

DataGridRow는 행 하나이며, Cells는 열 순서대로 배치됩니다.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid는 NewDataGrid 및 AddTree와 마찬가지로 UI에 데이터 그리드를 추가합니다.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid는 필요할 때 그리는 행을 표시하는 조밀한 테이블로, 머리글을 기준으로 정렬하고 쿼리로 필터링하며 페이지로 나눌 수 있습니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

#### 메서드

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout은 현재 표시 순서와 너비를 반환합니다. 반환된 슬라이스는 분리되어 있으므로 호스트가 안전하게 영구 저장할 수 있습니다. ID는 변경되지 않는 열 ID입니다.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell은 셀 편집을 시작합니다. 행이 다른 페이지에 있으면 해당 행이 표시됩니다. Editor가 없는 열이나 알 수 없는 행은 거부됩니다.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing은 현재 편집 중인 셀을 반환합니다. 편집 중인 셀이 없으면 ""을 반환합니다.

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout은 DataGridOptions에 선언된 순서와 너비를 복원합니다.

```go
func (g *DataGrid) Root() *Widget
```

Root는 그리드의 위젯이며 머리글, 행 및 바닥글로 구성됩니다.

```go
func (g *DataGrid) Select(id string)
```

Select는 ID로 행을 선택하고 해당 행이 있는 페이지를 표시합니다.

```go
func (g *DataGrid) Selected() string
```

Selected는 선택된 행의 ID이며, 선택된 행이 없으면 ""입니다.

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout은 호스트가 소유한 순서와 너비를 복원합니다. 누락된 열은 원래의 상대적 위치와 너비를 유지하며, 알 수 없거나 중복된 ID는 무시됩니다. 빈 레이아웃을 전달하면 DataGridOptions에 선언된 열과 너비가 복원됩니다. SetColumnLayout은 OnColumnsChange를 호출하지 않습니다.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter는 대소문자를 구분하지 않고 q를 포함하는 셀이 있는 행만 유지합니다.

```go
func (g *DataGrid) SetPage(p int)
```

SetPage는 0부터 시작하는 페이지 번호로 페이지를 표시하며, 존재하는 페이지 범위로 제한합니다.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize는 페이지에 표시할 행 수를 설정합니다.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows는 행을 교체하면서 필터, 정렬 및 ID별 선택 상태를 유지합니다.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort는 열을 기준으로 행을 정렬합니다. ""을 지정하면 주어진 순서로 복원합니다.

```go
func (g *DataGrid) State() DataGridState
```

State는 그리드에 표시되는 내용의 스냅샷입니다.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible은 현재 페이지의 행입니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`을 실행하십시오.
