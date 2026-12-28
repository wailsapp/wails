---
title: "Выбор даты"
description: "Элемент выбора даты — это кнопка, которая открывает календарь во всплывающем окне и отображает выбранную дату на кнопке."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="Кнопка с надписью «Выбрать срок» и открытым под ней всплывающим календарём, в котором показан октябрь 2026; ниже расположена строка «Дата не выбрана»" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="Кнопка с надписью «Выбрать срок» и открытым под ней всплывающим календарём, в котором показан октябрь 2026; ниже расположена строка «Дата не выбрана»" width="420" height="515">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такое значение.

```go
func datePickerExample() fluidui.Element {
	status := fluidui.NewText("No date chosen", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDatePicker(fluidui.DatePickerProps{
			Placeholder: "Pick a due date",
			Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{
				Month: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			}},
			OnChange: func(chosen fluidui.CalendarSelection) {
				if len(chosen.Dates) > 0 {
					status.Widget.Text = "Due " + chosen.Dates[0].Format("2 January 2006")
				}
			},
		}).ID("due"),
		status)
}
```

## API

### NewDatePicker

```go
func NewDatePicker(props DatePickerProps) Element
```

### DatePickerProps

```go
type DatePickerProps struct {
	Options           DatePickerOptions
	Placeholder       string
	Disabled, Invalid bool
	OnChange          func(CalendarSelection)
	OnOpenChange      func(bool)
}
```

### DatePickerOptions

```go
type DatePickerOptions struct {
	Calendar CalendarOptions
	Format   func(CalendarSelection) string
	KeepOpen bool
	// contains filtered or unexported fields
}
```

DatePickerOptions объединяет три компонента: кнопку с контурным оформлением, привязанное всплывающее окно и Calendar. Для Calendar действуют те же правила работы с календарными датами, что и для CalendarOptions. При выборе одной даты всплывающее окно закрывается, если KeepOpen не имеет значения true. В режимах выбора диапазона и нескольких дат окно остаётся открытым, чтобы пользователь мог скорректировать выбор; оно закрывается по нажатию Escape или щелчку за его пределами. Format получает копию выбранного значения. При пустом значении используется Widget.Placeholder (по умолчанию «Выбрать дату») независимо от Format.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection — это значение события Change календаря. Dates содержит скопированный и отсортированный набор выбранных дат. В режиме диапазона From и To также предоставляют доступ к его границам; пока пользователь выбирает конец диапазона, To имеет нулевое значение.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker привязывает и открывает всплывающее окно, устанавливая фокус на его календаре. При каждом открытии отображается месяц выбранной даты (либо настроенный месяц, если значение пусто).

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker`, указав любое из приведённых выше имён.
