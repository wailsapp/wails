package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleCalendarFormatters_caption() {
	months := [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	weekdays := [...]string{"di", "lu", "ma", "me", "je", "ve", "sa"}
	labels := fluidui.CalendarFormatters{
		Caption: func(month time.Time) string {
			return fmt.Sprintf("%s %d", months[month.Month()-1], month.Year())
		},
		Weekday: func(day time.Weekday) string { return weekdays[day] },
		// A nil Day keeps the default decimal day number.
	}
	selected := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	app := fluidui.NewUI()
	calendar := &fluidui.Widget{ID: "calendar", Kind: fluidui.CalendarKind,
		Bounds: fluidui.Rect{X: 20, Y: 20, W: 248, H: 332},
		Calendar: &fluidui.CalendarOptions{
			Today: selected, Selected: []time.Time{selected},
			WeekStartsOn: time.Monday, Formatters: labels,
		}}
	picker := &fluidui.Widget{ID: "picker", Kind: fluidui.DatePickerKind,
		Bounds: fluidui.Rect{X: 290, Y: 20, W: 220, H: 36},
		DatePicker: &fluidui.DatePickerOptions{
			Calendar: fluidui.CalendarOptions{Today: selected,
				Selected: []time.Time{selected}, WeekStartsOn: time.Monday, Formatters: labels},
			// Trigger formatting is independent of the popup's labels.
			Format: func(value fluidui.CalendarSelection) string {
				return value.Dates[0].Format("02/01/2006")
			},
		}}
	for _, widget := range []*fluidui.Widget{calendar, picker} {
		if err := app.Add(widget); err != nil {
			panic(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 560, H: 400}); err != nil {
		panic(err)
	}
	app.FocusWidget("calendar::next")
	app.KeyDown(fluidui.KeyEnter, false)
	value, _ := app.CalendarSelection(calendar.ID)
	fmt.Println("navigated month:", labels.Caption(calendar.Calendar.Month))
	fmt.Println("selection:", value.Dates[0].Format("2006-01-02"))
	pickerValue, _ := app.DatePickerSelection(picker.ID)
	fmt.Println("picker trigger:", picker.DatePicker.Format(pickerValue))
	// Output:
	// navigated month: janvier 2027
	// selection: 2026-12-15
	// picker trigger: 15/12/2026
}
