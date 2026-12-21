---
title: "Выбор времени"
description: "Элемент выбора времени позволяет редактировать время суток по отдельным полям с помощью клавиш со стрелками или ввода с клавиатуры. Точность может составлять часы, минуты или секунды."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="Поле времени со значением 07:30 и сегментами часов и минут, расположенное над строкой «Будильник на 07:30»" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="Поле времени со значением 07:30 и сегментами часов и минут, расположенное над строкой «Будильник на 07:30»" width="302" height="137">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func timePickerExample() fluidui.Element {
	status := fluidui.NewText("Alarm at 07:30", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewTimePicker(fluidui.TimePickerProps{
			Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 7, Minute: 30}},
			OnChange: func(t fluidui.TimeOfDay) {
				status.Widget.Text = fmt.Sprintf("Alarm at %02d:%02d", t.Hour, t.Minute)
			},
		}),
		status)
}
```

## API

### NewTimePicker

```go
func NewTimePicker(props TimePickerProps) Element
```

### TimePickerProps

```go
type TimePickerProps struct {
	Options           TimePickerOptions
	Disabled, Invalid bool
	OnChange          func(TimeOfDay)
	OnCommit          func(TimeOfDay)
}
```

TimePickerProps формирует нативное поле времени суток. Параметры задают управляемое значение, точность, формат часов и необязательное форматирование с учётом локали. OnChange вызывается для подтверждённых значений, в том числе при потере фокуса, нажатии Enter, клавиш со стрелками вверх и вниз, прокрутке колеса и изменениях с помощью пошагового регулятора. OnCommit также сообщает о явном подтверждении клавишей Enter и завершении пошаговых изменений.

### TimePickerOptions

```go
type TimePickerOptions struct {
	// HourCycleExplicit preserves a 24-hour clock when a UI locale is installed.
	HourCycleExplicit bool

	Value     TimeOfDay
	Precision TimePrecision
	Hour12    bool
	Format    func(TimeOfDay) string
	Parse     func(string) (TimeOfDay, error)

}
```

TimePickerOptions настраивает нативное поле времени суток. Значение Value управляется приложением и изменяется, только когда пользователь подтверждает корректно введённое значение или нажимает элементы пошагового изменения. По умолчанию Precision соответствует минутам. Hour12 отображает и принимает 12-часовой формат с AM/PM, но при отсутствии обозначения половины суток также допускает ввод в 24-часовом формате.

Format и Parse обеспечивают представление и ввод с учётом локали или платформы. Если Parse равен nil, стандартный синтаксический анализатор принимает «15», «15:04», «15:04:05», «3 PM», «3:04 PM» и «3:04:05 PM» с необязательными пробельными символами по краям и обозначениями половины суток без учёта регистра. Пользовательский синтаксический анализатор может корректно вернуть нулевое значение TimeOfDay; недопустимые диапазоны отклоняются до его использования.

Поле поддерживает обычное редактирование текста: ввод, выделение, работу с буфером обмена и отмену действий. Enter подтверждает изменения, Escape откатывает их, а клавиши со стрелками вверх и вниз изменяют значение с настроенной точностью. Некорректные черновые значения остаются видимыми с установленным Widget.Invalid и никогда не заменяют Value.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay — это время на часах без даты и часового пояса. Поля проверяются независимо: допустимый диапазон Hour — 0..23, а Minute и Second — 0..59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision выбирает наименьшую единицу времени, которую редактирует и отображает элемент выбора времени. Меньшие единицы нормализуются до нуля, поэтому при точности до часов минуты и секунды всегда равны нулю.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker`, указав любое из приведённых выше имён.
