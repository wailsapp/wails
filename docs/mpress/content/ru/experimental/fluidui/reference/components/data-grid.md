---
title: "Таблица данных"
description: "Таблица данных постранично отображает строки в столбцах, которые пользователь может сортировать, фильтровать, изменять в размере и переставлять. Ячейки можно редактировать и проверять перед сохранением. Отрисовываются только строки на экране, поэтому таблица вмещает тысячи строк."
slug: "experimental/fluidui/reference/components/data-grid"
sourcePath: "experimental/fluidui/reference/components/data-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/data-grid-dark.webp?theme=dark" alt="Таблица данных с файлами и столбцами «Имя», «Тип», «Размер» и «Изменён», заголовком с элементами управления сортировкой и изменением размера, а также нижней панелью с количеством строк, размером страницы и элементами постраничной навигации" width="828" height="541">
<img src="/assets/fluidui/reference/data-grid-light.webp?theme=light" alt="Таблица данных с файлами и столбцами «Имя», «Тип», «Размер» и «Изменён», заголовком с элементами управления сортировкой и изменением размера, а также нижней панелью с количеством строк, размером страницы и элементами постраничной навигации" width="828" height="541">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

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

NewDataGrid — это таблица из строк и столбцов с сортировкой, фильтрацией и постраничным выводом. Размер и порядок её столбцов можно изменять, а ячейки — редактировать. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к соответствующему \*DataGrid.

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

DataGridOptions настраивает таблицу.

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

DataGridColumn представляет один столбец таблицы.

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

DataGridRow представляет одну строку; элементы Cells расположены в порядке столбцов.

### UI.AddDataGrid

```go
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error)
```

AddDataGrid добавляет таблицу данных в пользовательский интерфейс аналогично NewDataGrid и AddTree.

### DataGrid

```go
type DataGrid struct {
	// contains filtered or unexported fields
}
```

DataGrid — это компактная таблица со строками, отрисовываемыми по мере необходимости. Её можно сортировать по заголовкам, фильтровать с помощью запроса и выводить постранично. Все методы должны выполняться в горутине пользовательского интерфейса.

#### Методы

```go
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout
```

ColumnLayout возвращает текущий порядок отображения и ширину столбцов. Возвращаемый срез независим, поэтому хост может безопасно сохранить его. Значения IDs — это стабильные идентификаторы столбцов.

```go
func (g *DataGrid) EditCell(rowID, column string) error
```

EditCell начинает редактирование ячейки. Если строка находится на другой странице, открывается содержащая её страница; столбец без Editor или неизвестная строка отклоняются.

```go
func (g *DataGrid) Editing() (rowID, columnID string, ok bool)
```

Editing сообщает, какая ячейка редактируется ("", если никакая).

```go
func (g *DataGrid) ResetColumnLayout()
```

ResetColumnLayout восстанавливает порядок и ширину столбцов, заданные в DataGridOptions.

```go
func (g *DataGrid) Root() *Widget
```

Root — это виджет таблицы, включающий заголовки, строки и нижнюю панель.

```go
func (g *DataGrid) Select(id string)
```

Select выбирает строку по ID и отображает содержащую её страницу.

```go
func (g *DataGrid) Selected() string
```

Selected содержит ID выбранной строки ("", если строка не выбрана).

```go
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout)
```

SetColumnLayout восстанавливает принадлежащие хосту порядок и ширину столбцов. Отсутствующие столбцы сохраняют исходные относительное положение и ширину; неизвестные и повторяющиеся IDs игнорируются. Передача пустого макета восстанавливает столбцы и их ширину, заданные в DataGridOptions. SetColumnLayout не вызывает OnColumnsChange.

```go
func (g *DataGrid) SetFilter(q string)
```

SetFilter оставляет строки, в которых хотя бы одна ячейка содержит q без учёта регистра.

```go
func (g *DataGrid) SetPage(p int)
```

SetPage отображает страницу с нумерацией от нуля, ограничивая номер диапазоном существующих страниц.

```go
func (g *DataGrid) SetPageSize(n int)
```

SetPageSize задаёт количество строк, отображаемых на странице.

```go
func (g *DataGrid) SetRows(rows []DataGridRow)
```

SetRows заменяет строки, сохраняя фильтр, сортировку и выбор по ID.

```go
func (g *DataGrid) SetSort(column string, descending bool)
```

SetSort упорядочивает строки по столбцу ("" восстанавливает заданный порядок).

```go
func (g *DataGrid) State() DataGridState
```

State — это снимок состояния отображаемых в таблице данных.

```go
func (g *DataGrid) Visible() []DataGridRow
```

Visible содержит строки текущей страницы.

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`, указав любое из приведённых выше имён.
