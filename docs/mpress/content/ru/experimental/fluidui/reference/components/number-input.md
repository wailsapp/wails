---
title: "Числовое поле ввода"
description: "Поле ввода чисел позволяет изменять число с помощью клавиатуры, клавиш со стрелками или перетаскивания в поле. Оно может поддерживать единицу измерения, ключевые слова, такие как auto, шаг изменения и ограничения."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Два числовых поля ввода: первое отображает 240 с раскрывающимся списком единиц px, а второе — 0.3 с суффиксом s; ниже расположена строка «Ширина: 240px»" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Два числовых поля ввода: первое отображает 240 с раскрывающимся списком единиц px, а второе — 0.3 с суффиксом s; ниже расположена строка «Ширина: 240px»" width="392" height="214">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой элемент.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput позволяет изменять число, обычно с единицей измерения. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к соответствующему \*NumberInput.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions настраивает числовое поле с необязательной единицей измерения рядом, объединённой с ним в один элемент управления. Units добавляет раскрывающийся список, а Suffix служит альтернативой для одной фиксированной единицы. Keywords задаёт значения без числа, например auto: они добавляются в раскрывающийся список, и при выборе одного из них число отключается до следующего выбора единицы.

По умолчанию Step равен 1, а Precision задаёт максимальное количество знаков после запятой, сохраняемых в значении, но не меньше необходимого для Step. Если Min или Max равен nil, соответствующая граница отсутствует. Значение ограничивается при вводе или перетаскивании, а не при присваивании, поэтому значение из файла, выходящее за допустимый диапазон, всё равно отображается.

OnChange срабатывает для каждого значения, через которое проходит жест, а OnCommit — один раз по его завершении, поэтому один вызов OnCommit соответствует одному шагу отмены. Перетаскивание, редактирование вводом, нажатие клавиши со стрелкой и каждый шаг колеса считаются отдельными жестами. Нажатие Escape во время перетаскивания восстанавливает значение; об этом сообщает OnChange, а OnCommit завершает жест как обычно. Сам по себе ввод не вызывает ничего до нажатия Enter или выхода из поля.

AllowEmpty позволяет очистить поле, в результате чего оно получает значение Empty, а Default задаёт исходное значение для пошагового изменения, когда поле пусто. OnText получает введённый текст, который не является значением, например calc(100% - 8px); возврат true принимает его, иначе поле помечается как недопустимое, а текст остаётся для исправления.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue — это значение, которое хранит NumberInput: число с единицей измерения, ключевое слово без числа, например auto, либо, при включённом AllowEmpty, ничего. Если задан Keyword или Empty имеет значение true, поля Number и Unit не имеют смысла.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit представляет один из вариантов в раскрывающемся списке единиц NumberInput. Value — это значение, которое хранится в NumberValue и которое пользователь вводит после числа; по умолчанию Label совпадает с ним. Step и Precision для этой единицы заменяют соответствующие параметры поля: шаг в rem меньше шага в пикселях. Factor задаёт размер единицы относительно любой общей для списка базовой единицы, например px 1 и rem 16. Две единицы с заданным Factor преобразуются друг в друга при выборе единицы и в введённых математических выражениях, например 1rem+4px. Если у единицы Factor не задан, число остаётся неизменным.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit задаёт ограничение Min или Max для NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput монтирует числовое поле ввода и возвращает его контроллер.

Чтобы прочитать документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput`, указав любое из приведённых выше имён.
