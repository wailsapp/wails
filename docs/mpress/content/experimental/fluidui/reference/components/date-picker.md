---
title: "Date picker"
description: "A date picker is a button that opens a calendar in a popup, and shows the chosen date on the button."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="A button reading Pick a due date with a calendar popup open under it, showing October 2026, above the line No date chosen" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="A button reading Pick a due date with a calendar popup open under it, showing October 2026, above the line No date chosen" width="420" height="515">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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
	// Clearable shows a small Clear button at the trigger's end while a date
	// is chosen and the calendar isn't Required, so a mouse can empty the
	// field too (date_picker_clear.go).
	Clearable bool

}
```

DatePickerOptions composes an outline trigger, anchored popover and Calendar. Calendar has the same civil-date semantics as CalendarOptions. Single-date selection closes the popup unless KeepOpen is true. Range and multiple modes stay open so the user can adjust the selection; Escape/outside click dismisses. Format receives a copy of the selection. The empty value uses Widget.Placeholder ("Pick a date" by default), regardless of Format.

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

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker anchors and opens the popup, focusing its calendar. The selected date's month is shown on each open (or the configured month for an empty value).

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker`, with any name above.
