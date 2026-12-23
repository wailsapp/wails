---
title: "Календарь"
description: "Календарь показывает один месяц и позволяет пользователю выбрать один день, несколько дней или диапазон. NewCalendarControls добавляет раскрывающиеся списки для выбора месяца и года."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="Календарь на октябрь 2026 с раскрывающимися списками для выбора месяца и года; дни с 12 по 16 выделены как диапазон над строкой «Выберите диапазон»" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="Календарь на октябрь 2026 с раскрывающимися списками для выбора месяца и года; дни с 12 по 16 выделены как диапазон над строкой «Выберите диапазон»" width="415" height="581">
</figure>

## Пример

Это код, который создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такое значение.

```go
func calendarExample() fluidui.Element {
	status := fluidui.NewText("Pick a range", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewCalendarControls(fluidui.CalendarControlsProps{
			StartYear: 2025,
			EndYear:   2030,
			CalendarProps: fluidui.CalendarProps{
				Options: fluidui.CalendarOptions{
					Mode:       fluidui.CalendarRange,
					FixedWeeks: true,
					Month:      time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
					Selected: []time.Time{
						time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
						time.Date(2026, time.October, 16, 0, 0, 0, 0, time.UTC),
					},
				},
				OnChange: func(chosen fluidui.CalendarSelection) {
					status.Widget.Text = fmt.Sprintf("%d days selected", len(chosen.Dates))
				},
			},
		}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewCalendar

```go
func NewCalendar(props CalendarProps) Element
```

### CalendarProps

```go
type CalendarProps struct {
	Options       CalendarOptions
	Disabled      bool
	OnChange      func(CalendarSelection)
	OnMonthChange func(time.Time)
}
```

### CalendarOptions

```go
type CalendarOptions struct {
	// WeekStartsOnExplicit preserves Sunday when a UI locale is installed.
	WeekStartsOnExplicit bool

	Month, Today                    time.Time
	Mode                            CalendarSelectionMode
	Selected                        []time.Time
	MinDate, MaxDate                time.Time
	DisabledDate                    func(time.Time) bool
	Formatters                      CalendarFormatters
	WeekStartsOn                    time.Weekday
	HideOutsideDays, FixedWeeks     bool
	Required, ExcludeDisabled       bool
	ShowWeekNumbers, HideNavigation bool
	// CellSize defaults to 32 logical pixels. ISOWeek uses Monday and the
	// first week containing January 4; otherwise FirstWeekContainsDate
	// defaults to 1 and WeekStartsOn determines the week boundary.
	CellSize              float64
	ISOWeek               bool
	FirstWeekContainsDate int
	// Formatters takes precedence over these callbacks retained from the
	// published Windows API. Prefer Formatters in new code.
	FormatMonth   func(time.Time) string
	FormatWeekday func(time.Weekday) string
	FormatDay     func(time.Time) string
	WeekNumber    func(time.Time) string
	// PaintDay replaces the day label within the cell's clip, after the
	// themed selection/focus background. It must not mutate the UI.
	PaintDay func(*Renderer, Rect, CalendarDayState)
	// ResetOnSelect starts a pending range on its first click and after each
	// complete range, matching react-day-picker's resetOnSelect option.
	ResetOnSelect bool

}
```

CalendarOptions настраивает календарь на один месяц. Даты задаются календарным годом, месяцем и днём (часовой пояс и время суток во входных значениях не влияют на сравнение). Возвращаемые даты соответствуют полуночи по UTC. По умолчанию Month соответствует первой выбранной дате, а если её нет — Today; по умолчанию Today соответствует текущему дню по местному времени на момент добавления виджета. Selected содержит не более одной даты в режиме single, любое количество дат в режиме multiple либо начало и необязательный конец в режиме range. Первый щелчок при выборе диапазона создаёт полный диапазон продолжительностью в один день; последующие щелчки изменяют его границы. По умолчанию отображаются дни соседних месяцев. FixedWeeks резервирует шесть строк, предотвращая изменение высоты при переходе между месяцами. Естественный размер составляет 248 пикселей в ширину, а ячейки дней имеют квадратную форму со стороной 32 пикселей. При нажатии Tab фокус последовательно переходит на предыдущий месяц, следующий месяц и активный день, пропуская недоступные стрелки и сетку, в которой отключены все дни. UI.Focus(calendarID) устанавливает фокус на сетке дат; сгенерированные кнопки используют идентификаторы calendarID+"::previous" и calendarID+"::next".

### NewCalendarControls

```go
func NewCalendarControls(props CalendarControlsProps) Element
```

### CalendarControlsProps

```go
type CalendarControlsProps struct {
	CalendarProps
	StartYear, EndYear int
	MonthNames         []string
}
```

CalendarControlsProps заменяет заголовок сохраняющего состояние календаря элементами выбора месяца и года. Идентификатор дочернего календаря для операций с календарём UI — id+"::calendar". По умолчанию включительный диапазон лет охватывает по 100 лет до и после Today. Он пересекается с диапазоном MinDate/MaxDate. MonthNames копируется при создании.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection — значение события Change календаря. Dates содержит копию выбранных дат, отсортированную по порядку. В режиме range поля From и To также предоставляют границы диапазона; пока пользователь выбирает конец диапазона, To содержит нулевое значение.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`, указав любое из приведённых выше имён.
