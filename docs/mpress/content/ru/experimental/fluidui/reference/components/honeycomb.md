---
title: "Сотовая диаграмма"
description: "Сотовая диаграмма отображает по одному значению на плитку в виде сетки шестиугольников, окрашенных по шкале от низких значений к высоким, с легендой и всплывающей подсказкой, которая при наведении показывает название плитки. Пользователь может выбрать плитку указателем или клавишами со стрелками, а Enter или Space активирует её. Задайте Colors или ColorMap, иначе будут использованы цвета диаграмм из темы."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="Сетка шестиугольных плиток с заголовком, по одной для каждого города; на каждой показано количество заказов, а оттенок меняется от светло-фиолетового к насыщенному фиолетовому в зависимости от этого количества; внизу расположена легенда от 18 до 95" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="Сетка шестиугольных плиток с заголовком, по одной для каждого города; на каждой показано количество заказов, а оттенок меняется от светло-фиолетового к насыщенному фиолетовому в зависимости от этого количества; внизу расположена легенда от 18 до 95" width="737" height="471">
</figure>

## Пример

Этот код создаёт изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой объект.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb отображает значения в виде диаграммы из шестиугольных плиток, окрашенных по шкале от низких значений к высоким, с легендой, всплывающей подсказкой при наведении и выделением, которое можно перемещать с клавиатуры. Функция хранит собственную копию плиток.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps настраивает NewHoneycomb. Label и Description задают название и описание диаграммы для вспомогательных технологий; по умолчанию Label совпадает с заголовком. OnChange вызывается при выборе другой плитки, OnClear — при снятии выделения, а OnActivate — при нажатии Enter или Space на выбранной плитке.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	Hover                               *HoneycombSelection
}
```

HoneycombOptions описывает управляемую данными диаграмму из шестиугольных плиток. Если задан ColorMap, значения преобразуются в цвета с его помощью; в противном случае используются Colors, а если не заданы и они — палитра диаграмм темы. Colors интерпретируется как градиент от низких значений к высоким с линейной интерполяцией. Min и Max позволяют переопределить границы диапазона значений. В тёмном режиме стандартная палитра темы инвертируется, чтобы большие значения оставались яркими.

При наведении временно отображаются подробности; щелчок или навигация с клавиатуры обновляет Selection и создаёт событие Change. Нажатие Enter или Space создаёт событие Commit. При пустом Tiles явно отображается состояние отсутствия данных. Options и данные нельзя изменять во время Draw.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile представляет одно значение в структуре из шестиугольных плиток. Key должен быть уникальным и непустым; по умолчанию Label совпадает с Key. Color и DarkColor позволяют переопределить для этой плитки преобразование значения в цвет. Нулевая альфа означает «использовать преобразование».

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection определяет плитку по её индексу в наборе данных. Key, Label и Value обновляются из набора данных, поэтому в них никогда не остаются устаревшие значения приложения.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection возвращает выбранную плитку сотовой диаграммы с идентификатором id, а не плитку под указателем, либо false, если ни одна плитка не выбрана.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection выбирает плитку с индексом index в сотовой диаграмме с идентификатором id и создаёт событие Change, если выбор изменился. Передайте -1, чтобы снять выделение.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb` с любым из указанных выше имён.
