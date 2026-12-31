---
title: "Time picker"
description: "A time picker edits a time of day in one text field, by typing or with the Up and Down arrow keys. Its precision can be hours, minutes or seconds."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="A time field showing 07:30, above the line Alarm at 07:30" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="A time field showing 07:30, above the line Alarm at 07:30" width="302" height="137">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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

TimePickerProps composes a native time-of-day field. Options carry the controlled value, precision, hour cycle and optional locale formatting. OnChange fires for committed values, including blur, Enter, Up/Down, wheel and stepper changes. OnCommit also reports explicit Enter and step completions.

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
	// MinuteStep, from 2 to 1440 at minute precision, is the minutes Up and
	// Down step by, to the next multiple of it: 10:07 steps up to 10:15
	// and down to 10:00 with 15.
	MinuteStep int

}
```

TimePickerOptions configures a native time-of-day field. Value is controlled by the application and only changes when the user commits a valid entry or presses the step affordances. Precision defaults to minutes. Hour12 displays and accepts a 12-hour clock with AM/PM while still allowing 24-hour entry when no meridiem is present.

Format and Parse supply locale- or platform-specific presentation and entry. When Parse is nil, the default parser accepts "15", "15:04", "15:04:05", "3 PM", "3:04 PM" and "3:04:05 PM", with optional surrounding whitespace and case-insensitive meridiem suffixes. Returning a zero-value TimeOfDay from a custom parser is valid; invalid ranges are rejected before it is used.

The field accepts ordinary text editing (typing, selection, clipboard and undo), Enter commits, Escape reverts, and Up/Down step by the configured precision. Invalid drafts remain visible with Widget.Invalid set and never replace Value.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay is a wall-clock time without a date or location. Fields are validated independently: Hour is 0..23, Minute and Second are 0..59.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision selects the smallest unit a time picker edits and displays. Lower units are normalised to zero, so an hour-precision value always has zero minutes and seconds.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker`, with any name above.
