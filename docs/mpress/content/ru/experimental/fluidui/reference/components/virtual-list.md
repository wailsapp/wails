---
title: "Виртуальный список"
description: "Виртуальный список позволяет прокручивать очень длинный набор строк. Данные хранятся в приложении, а строки отрисовываются по одной и только тогда, когда находятся на экране, поэтому сто тысяч строк требуют не больше ресурсов, чем десяток."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="Прокручиваемый список пронумерованных строк журнала, набранных моноширинным шрифтом, с подписью внизу, указывающей, какая из них" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="Прокручиваемый список пронумерованных строк журнала, набранных моноширинным шрифтом, с подписью внизу, указывающей, какая из них" width="826" height="427">
</figure>

## Пример

Ниже приведён код, создавший изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList отрисовывает только видимые строки длинного списка. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к его \*VirtualList.

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions настраивает список, в котором отрисовываются только видимые строки. Строки адресуются по индексу; приложение хранит данные, а функция отрисовки рисует по одной строке за раз, поэтому список из ста тысяч строк требует не больше ресурсов, чем его область просмотра.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState содержит сведения о строке, передаваемые функции её отрисовки.

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList — это список однородных строк с одиночным выбором, навигацией с клавиатуры и отрисовкой по требованию. Все методы должны выполняться в горутине UI.

#### Методы

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal прокручивает список так, чтобы строка оказалась в области просмотра.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt возвращает строку под точкой, заданной в координатах окна, или -1, если строки там нет.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds возвращает прямоугольник строки в области просмотра (пустой для строки за её пределами).

```go
func (l *VirtualList) Select(index int)
```

Select выбирает строку и прокручивает список до неё, не вызывая OnSelect; значение -1 снимает выбор.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount изменяет количество строк, сохраняя выбор, если выбранная строка по-прежнему существует. Обратные вызовы при этом не выполняются.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList`, указав любое из приведённых выше имён.
