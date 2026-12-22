---
title: "Компоновка"
description: "Размещение элементов в окне FluidUI: строки и столбцы, интервалы, размеры, перенос, сетки, прокрутка и узкие экраны."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

Компоновка во FluidUI основана на flexbox, как в CSS, но без таблицы стилей. Элементы размещаются в строках и столбцах, а интервалы и размеры задаются вызовами их методов. Если вы ещё не создали окно, начните с раздела [«Быстрый старт»](/experimental/fluidui/first-app/).

## Строки и столбцы

`fluidui.FlexRow` размещает дочерние элементы слева направо, а `fluidui.FlexColumn` — сверху вниз. Каждый из них принимает любое количество элементов, включая другие строки и столбцы:

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

Самый внешний элемент заполняет окно, если вы не зададите ему собственную ширину или высоту.

## Интервалы и внутренние отступы

`Gap` — это расстояние между дочерними элементами. `Padding` — отступ внутри границ элемента, а `Margin` — снаружи. Размеры задаются в логических пикселях, поэтому на экране с высокой плотностью они выглядят так же.

`Padding` и `Margin` принимают одно значение для всех сторон, два — сначала для верхней и нижней, затем для левой и правой, либо четыре — для верхней, правой, нижней и левой сторон. Любое другое количество значений игнорируется. `GapXY(row, column)` задаёт разные интервалы для строк и столбцов.

## Цепочки методов и FlexStyle

В руководствах методы объединяются в цепочки. На страницах [компонентов](/experimental/fluidui/reference/components/) вместо этого часто используется `fluidui.NewFlex` с `fluidui.FlexStyle`. Оба варианта дают одинаковый результат:

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Метод | Поле `FlexStyle` |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` или `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

Пустой `FlexStyle` представляет собой строку. `WithFlex(style)` полностью заменяет стиль компоновки элемента, поэтому неуказанные поля сбрасываются. Чтобы изменить только один параметр, используйте соответствующий метод.

## Размеры

По умолчанию размер элемента определяется его содержимым. Размер задаётся значением `fluidui.Length`:

- `fluidui.Px(280)` — фиксированное количество логических пикселей.
- `fluidui.Percent(50)` — половина размера родительского элемента. Пишите `50`, а не `0.5`.
- `fluidui.TextPx(32)` подобен `Px`, но увеличивается вместе с системным размером текста. Используйте его для высоты элемента управления с текстом.

Передайте такое значение в `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` или `MaxHeight`. Также предусмотрены сокращённые методы:

| Метод | Действие |
| --- | --- |
| `Size(48, 48)` | Задаёт ширину и высоту в пикселях |
| `Fluid()` | Ширина 100% |
| `Fill()` | Ширина и высота 100% |

## Увеличение и уменьшение

В строке или столбце `Grow` распределяет оставшееся пространство. Элемент с `Grow(2)` получает вдвое больше этого пространства, чем элемент с `Grow(1)`. `Basis` задаёт исходный размер элемента вдоль строки или столбца до распределения пространства.

Чтобы столбцы имели одинаковую ширину независимо от содержимого, задайте каждому нулевой исходный размер:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

Если места недостаточно, элементы уменьшаются. Они могут уменьшиться до нуля, поэтому там, где это важно, задайте `MinWidth` или `MinHeight` либо вызовите `NoShrink`, чтобы сохранить размер элемента:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

## Выравнивание

`Justify` размещает дочерние элементы вдоль строки или столбца. `Align` размещает их поперёк него. Оба параметра задаются у родительского элемента.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround` и `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` и `AlignBaseline`. Если не задать ни одного значения, дочерние элементы растянутся поперёк.

Все эти имена находятся в пакете `fluidui`, например `fluidui.SpaceBetween`. `AlignSelf` позволяет выровнять один дочерний элемент иначе, чем остальные, а `Center()` центрирует дочерние элементы в обоих направлениях.

## Перенос

`Wrap()` позволяет продолжить строку на новой линии, если дочерние элементы не помещаются. Задайте каждому дочернему элементу `Basis` — желаемую ширину — и `Grow(1)`, чтобы он заполнял свою линию.

## Сетки

Для взаимно выровненных строк и столбцов используйте `fluidui.NewGrid`. Укажите ширину каждого столбца, и дочерние элементы последовательно заполнят ячейки:

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

`FixedTrack` задаёт ширину в пикселях, `FractionTrack` — долю оставшегося пространства, а `ContentTrack` — ширину по содержимому. `InGrid` размещает один дочерний элемент. Столбцы нумеруются с единицы, а `ColumnSpan` со значением `-1` растягивается до последнего столбца.

## Прокрутка

Само по себе окно не прокручивается. Поместите содержимое, которое может не поместиться, в `fluidui.ScrollArea`:

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- Начальный размер области прокрутки — 300 на 200. Задайте ей размер с помощью `Fill`, `Size` или `Height`.
- Поместите внутрь одну строку или один столбец, а все остальные элементы добавляйте к нему.
- Ширина содержимого определяется только запрошенным им размером, поэтому добавьте `Fluid()`, чтобы заполнить область.

Для длинного списка записей используйте `fluidui.List`. Он прокручивается самостоятельно и создаёт только видимые строки: см. [приложение для заметок](/experimental/fluidui/notes-app/).

## Узкие окна и телефоны

Одна и та же компоновка работает на настольном компьютере и телефоне, поэтому разрешите перенос. В этой программе рядом с карточками расположена боковая панель. В широком окне они находятся рядом. Когда места для обоих элементов недостаточно, содержимое перемещается под боковую панель:

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- Боковая панель запрашивает 200 пикселей, а содержимое — 400. Когда ширина окна меньше 600, `Wrap` размещает их на двух линиях. Затем `Grow` растягивает каждый элемент на ширину окна.
- В широком окне содержимое увеличивается в четыре раза сильнее, чем боковая панель.
- Карточки переносятся таким же образом: по три, две или одной на строку.
- `MinHeight(fluidui.Percent(100))` делает высоту страницы не меньше высоты окна.

Чтобы увидеть узкую компоновку без изменения размера окна, сделайте её снимок:

```sh
wails3 shot --width 390 --height 800
```

В разделе [«Телефоны и планшеты»](/experimental/fluidui/mobile/) рассказано, как запустить программу на устройстве.

Далее: [«Состояние и привязка»](/experimental/fluidui/state/).
