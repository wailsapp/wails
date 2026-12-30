---
title: "Сетка"
description: "Сетка размещает дочерние элементы в выровненных строках и столбцах с дорожками фиксированного, долевого размера или размера по содержимому. Дочерний элемент может начинаться в заданной ячейке и занимать несколько столбцов или строк."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Три одинаковые карточки в ряд — «Посетители», «Заказы» и «Выручка», каждая с крупным числом, а под ними — четвёртая карточка «Сводка» со строкой текста, занимающая всю ширину" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Три одинаковые карточки в ряд — «Посетители», «Заказы» и «Выручка», каждая с крупным числом, а под ними — четвёртая карточка «Сводка» со строкой текста, занимающая всю ширину" width="828" height="387">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle задаёт явные дорожки и дорожки, создаваемые при автоматическом размещении. Если Columns пуст, изначально создаётся один столбец. Размер отсутствующих строк определяется их содержимым. JustifyItems выравнивает дочерние элементы по горизонтали, а Flex.AlignItems — по вертикали. Dense заполняет ранее оставленные пустые места; по умолчанию сохраняется прямой порядок чтения.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack описывает дорожку фиксированного, долевого размера или размера по содержимому. Min задаёт нижнюю границу в логических пикселях. При нулевом значении размер определяется содержимым.

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell использует начальные позиции с нумерацией от единицы; ноль означает автоматическое размещение. Нулевой размер охвата означает одну дорожку, а -1 расширяет элемент до конца явной оси.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`, указав любое из приведённых выше имён.
