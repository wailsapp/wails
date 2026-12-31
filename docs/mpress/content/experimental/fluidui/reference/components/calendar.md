---
title: "Calendar"
description: "A calendar shows one month and lets the user choose a day, several days or a range. NewCalendarControls adds month and year drop-downs."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="A calendar for October 2026 with month and year drop-downs and the days 12 to 16 highlighted as a range, above the line Pick a range" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="A calendar for October 2026 with month and year drop-downs and the days 12 to 16 highlighted as a range, above the line Pick a range" width="415" height="581">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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
	// KeepOnReselect keeps a single selection when its date is picked
	// again, instead of clearing it, and emits Commit so a date picker
	// closes: a form's field that starts on today, where Enter on today
	// confirms it. Backspace or Delete clears it unless Required.
	KeepOnReselect bool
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

CalendarOptions configures a single-month calendar. Dates use civil year, month and day (the input time zone and time of day do not affect comparisons). Returned dates are UTC midnights. Month defaults to the first selected date, then Today; Today defaults to the local current day when the widget is added. Selected contains at most one date in single mode, any number in multiple mode, or the start and optional end in range mode. A range's first click selects a complete one-day range; further clicks adjust its endpoints. Outside days are visible by default. FixedWeeks reserves six rows, avoiding month-to-month height changes. Natural size is 248px wide, with 32px square day cells. Tab visits previous month, next month, then the active day, skipping unavailable arrows and an all-disabled grid. UI.Focus(calendarID) targets the date grid; the generated buttons use calendarID+"::previous" and calendarID+"::next".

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

CalendarControlsProps replaces a retained calendar's caption with month/year selectors. The child calendar's ID is id+"::calendar" for UI calendar operations. The inclusive year range defaults to 100 years either side of Today. It is intersected with MinDate/MaxDate. MonthNames is copied by construction.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection is the value of a calendar Change event. Dates is a copied, sorted selection. In range mode From and To also expose the endpoints; To is zero while the user is choosing the end of a range.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`, with any name above.
