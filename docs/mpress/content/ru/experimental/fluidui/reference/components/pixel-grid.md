---
title: "Пиксельная сетка"
description: "Пиксельная сетка — это масштабируемая сетка цветных ячеек для пиксельной графики, редакторов спрайтов и небольших таблиц значений. Ячейки остаются чёткими при любом масштабе, а приложение может разрешать или отклонять изменения."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="Сетка ячеек, в которой красные ячейки образуют сердце, а строка под сеткой показывает, на какую строку и столбец указывает курсор" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="Сетка ячеек, в которой красные ячейки образуют сердце, а строка под сеткой показывает, на какую строку и столбец указывает курсор" width="828" height="415">
</figure>

## Пример

Этот код отрисовал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid создаёт сетку ячеек, которые можно закрашивать. Значения Rows и Cols должны быть положительными. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к соответствующему \*PixelGrid.

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions настраивает двумерную масштабируемую сетку ячеек.

Если содержимое сетки не помещается в виджете, она отрисовывается от левого верхнего угла; если помещается — центрируется. Позиции и размеры ячеек привязываются к сетке физических пикселей средства визуализации, поэтому при любом масштабе и плотности дисплея границы остаются чёткими и между ними не накапливаются дробные зазоры. Cells хранит ячейки построчно и может содержать меньше элементов, чем Rows\*Cols; оставшиеся ячейки будут пустыми.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell представляет одну адресуемую ячейку в PixelGrid. Color задаёт заливку ячейки; при нулевом альфа-канале фон сетки остаётся видимым. Text отрисовывается по центру и также предоставляется для инспектирования, что позволяет одной сетке отображать как пиксельную графику, так и небольшие значения данных.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint адресует ячейку с помощью индексов строки и столбца, начинающихся с нуля.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection содержит курсор и выделение, передаваемые функциям обратного вызова. Курсор всегда находится внутри области.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid добавляет в пользовательский интерфейс сетку пиксельных ячеек. Значения PixelGridOptions.Rows и Cols должны быть положительными; при недопустимых параметрах пользовательский интерфейс не изменяется.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid — это сохраняемая сетка ячеек, управляемая приложением. Она владеет буфером ячеек и выделением, отрисовывается с использованием темы и направляет изменения через OnEdit, чтобы приложение решало, какие из них применить. Все методы должны вызываться в горутине обновления приложения.

Клавиатура: клавиши со стрелками перемещают курсор, Shift+стрелки расширяют выделение, Home/End перемещают к краю строки (Ctrl/Cmd+Home/End — к углу сетки), Page Up/Down перемещают на один экран, а Escape сворачивает выделение. Enter активирует, Space закрашивает выделение текущим цветом, Delete/Backspace очищает его, а Ctrl/Cmd+A выделяет всё. Клавиши +/− цифрового блока изменяют масштаб, а клавиша 0 цифрового блока сбрасывает его до 1. Введённый текст передаётся как изменение PixelGridText.

#### Методы

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell возвращает копию одной ячейки.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt определяет по точке окна соответствующую ячейку и её значение.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds возвращает прямоугольник ячейки в координатах окна. Для точки за пределами сетки возвращается нулевой прямоугольник.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells возвращает копию буфера ячеек, расположенных построчно.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor возвращает текущую ячейку курсора.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink возвращает настроенный цвет рисования. Нулевой альфа-канал означает основной цвет темы.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt определяет ячейку по точке окна. Точки в поле вокруг центрированной сетки или за пределами виджета не соответствуют ни одной ячейке.

```go
func (g *PixelGrid) Root() *Widget
```

Root возвращает сохраняемый виджет сетки.

```go
func (g *PixelGrid) Rows() int
```

Rows и Cols возвращают размеры сетки.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll выделяет все ячейки. Метод не вызывает OnSelect.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection возвращает текущую область выделения, включая её границы.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell заменяет одну ячейку. Метод не вызывает OnEdit.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells заменяет буфер с построчным расположением ячеек. Если срез короче, оставшиеся ячейки очищаются; если число ячеек превышает Rows\*Cols, возникает ошибка. Метод не вызывает OnEdit.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor перемещает курсор и сворачивает выделение. Метод не вызывает OnSelect.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk изменяет цвет, используемый клавишей Space и операциями рисования приложения. Нулевой альфа-канал выбирает основной цвет темы.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection применяет область, включая её границы, и помещает курсор в её правую нижнюю ячейку. Метод не вызывает OnSelect.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom изменяет коэффициент масштаба. Если значение выходит за пределы MinZoom/MaxZoom, метод возвращает ошибку; о принятых изменениях он сообщает через OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom возвращает запрошенный коэффициент масштаба. Шаг сетки привязывается к сетке физических пикселей средства визуализации, поэтому фактический размер отрисованной ячейки может отличаться менее чем на один пиксель.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy умножает текущий масштаб на factor, ограничивает результат настроенным диапазоном и сообщает принятое значение через OnZoom.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`, указав любое из приведённых выше имён.
