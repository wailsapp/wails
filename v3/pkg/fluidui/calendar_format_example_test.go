package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleCalendarFormatters() {
	months := [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	weekdays := [...]string{"di", "lu", "ma", "me", "je", "ve", "sa"}
	formatters := fluidui.CalendarFormatters{
		Caption: func(date time.Time) string {
			return fmt.Sprintf("%s %d", months[date.Month()-1], date.Year())
		},
		Weekday: func(day time.Weekday) string { return weekdays[day] },
		// A nil Day formatter keeps decimal day numbers.
	}
	selected := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	options := fluidui.CalendarOptions{
		Today: selected, Month: selected, Selected: []time.Time{selected},
		WeekStartsOn: time.Monday, Formatters: formatters,
	}
	calendar := fluidui.NewCalendar(fluidui.CalendarProps{Options: options}).ID("calendar")
	picker := fluidui.NewDatePicker(fluidui.DatePickerProps{
		Options: fluidui.DatePickerOptions{
			Calendar: options,
			Format: func(selection fluidui.CalendarSelection) string {
				return selection.Dates[0].Format("02/01/2006")
			},
		},
	}).ID("date")
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Gap: 16}, calendar, picker).ID("dates")); err != nil {
		panic(err)
	}
	selection, err := app.DatePickerSelection("date")
	if err != nil {
		panic(err)
	}
	fmt.Println(formatters.Caption(calendar.Widget.Calendar.Month))
	fmt.Println(picker.Widget.DatePicker.Format(selection))
	// Output:
	// décembre 2026
	// 15/12/2026
}
