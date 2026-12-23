---
title: "Поле со списком"
description: "Поле со списком — это текстовое поле ввода со списком подсказок, который сужается по мере ввода. Оно подходит для длинных списков и позволяет сбросить выбранное значение."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Поле со списком с заполнителем «Найти фреймворк» и открытым под ним списком, в котором показаны Wails, Gio, Ebitengine и Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Поле со списком с заполнителем «Найти фреймворк» и открытым под ним списком, в котором показаны Wails, Gio, Ebitengine и Fyne" width="487" height="315">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions настраивает редактируемое поле со списком, допускающее выбор одного значения. Selected содержит подтверждённое значение Value, а Query — редактируемую метку. Сгенерированный идентификатор ID+"::input" поддерживает обычное выделение текста, историю редактирования и буфер обмена. После Add используйте методы установки значений, а не присваивайте Selected или Query напрямую.

При фильтрации сохраняется порядок вариантов, а совпадения ищутся в метках и Keywords как подстроки без учёта регистра. Filter позволяет реализовать поиск с учётом локали или другую политику; поведение по умолчанию не воспроизводит правила локалей Intl.Collator. MaxHeight ограничивает высоту прокручиваемого списка (по умолчанию 348 логических пикселей). AutoHighlight во время ввода выделяет первый доступный результат; в противном случае результаты выделяются только клавишами со стрелками и при перемещении указателя. По умолчанию навигация выполняется циклически.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption представляет один вариант выбора. Value должен быть непустым и уникальным; по умолчанию Text равен Value. Недоступные варианты остаются видимыми, но выбрать их нельзя.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection — неизменяемый снимок подтверждённого выбора. После сброса оба поля пусты; выделенные результаты не считаются выбранными.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox открывает привязанный список, при этом фокус клавиатуры остаётся в его поле ввода.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox`, указав любое из приведённых выше имён.
