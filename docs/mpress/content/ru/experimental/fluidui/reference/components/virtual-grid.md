---
title: "Виртуальная сетка"
description: "Виртуальная сетка отображает множество карточек одинакового размера в столько столбцов, сколько помещается по ширине, и перераспределяет их при изменении размера окна. Как и виртуальный список, она отрисовывает только видимые на экране карточки, поэтому даже коллекция из тысяч элементов работает быстро."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="Сетка фотокарточек, каждая с цветным превью и именем файла; одна карточка выбрана, а строка ниже указывает, какая именно" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="Сетка фотокарточек, каждая с цветным превью и именем файла; одна карточка выбрана, а строка ниже указывает, какая именно" width="827" height="516">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где допустим такой элемент.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid — адаптивная сетка, которая отрисовывает только видимые карточки. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к её \*VirtualGrid.

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions настраивает адаптивную сетку, которая отрисовывает только строки в своей области просмотра. Карточки имеют одинаковый размер, распределяются по столбцам при изменении размера области просмотра и адресуются по стабильным идентификаторам элементов. Приложение хранит данные и отрисовывает по одной карточке за раз, поэтому коллекция из ста тысяч карточек требует не больше ресурсов, чем её область просмотра.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem — одна карточка в VirtualGrid. ID должен быть уникальным и непустым: это стабильный идентификатор элемента при обновлениях, поэтому после замены или изменения порядка коллекции выбор и фокус сохраняются на той же карточке. Для сетки содержимое Data непрозрачно; обработчик Paint приложения может использовать его для отрисовки карточки.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState содержит сведения о карточке, передаваемые функции её отрисовки.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid добавляет адаптивную виртуализированную сетку карточек.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid — сетка единообразных карточек с одиночным выбором и навигацией с клавиатуры, отрисовываемых по запросу. Столбцы перераспределяются в соответствии с областью просмотра. Все методы должны выполняться в горутине UI.

Клавиатура: клавиши со стрелками перемещают по сетке (Left/Right — на одну карточку, Up/Down — на одну строку), Home/End переходят к первой и последней карточкам, Page Up/Down перемещают на число строк, равное высоте области просмотра, Enter активирует карточку, а Space выбирает её.

#### Методы

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt возвращает карточку под указанной точкой в координатах окна ("", если карточки нет).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds возвращает прямоугольник карточки в области просмотра (пустой для карточки за её пределами).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal прокручивает содержимое так, чтобы карточка оказалась в области просмотра.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select выбирает карточку по ID и прокручивает к ней содержимое; "" снимает выбор. Метод не вызывает OnSelect.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems заменяет коллекцию, сохраняя выбор, фокус и состояние наведения, если соответствующие ID по-прежнему существуют. Метод не вызывает функции обратного вызова. При недопустимых или повторяющихся ID сетка остаётся без изменений, а метод возвращает ошибку.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid`, указав любое из приведённых выше имён.
