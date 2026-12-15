package fluidui

import (
	"strconv"
	"time"
)

// CalendarFormatters customizes visible calendar labels. Nil callbacks use
// English captions/weekday names and decimal day numbers; an empty returned
// string intentionally hides that label. Dates are civil UTC midnights, with
// captions receiving the first day of the displayed month. Formatting does not
// change selection, WeekStartsOn, or inherited text direction. DatePickerOptions
// uses these callbacks for its calendar and Format for its selected-value text.
// Callbacks run while painting and must not mutate the UI.
type CalendarFormatters struct {
	Caption    func(time.Time) string
	Weekday    func(time.Weekday) string
	Day        func(time.Time) string
	WeekNumber func(time.Time) string
}

func (f CalendarFormatters) caption(month time.Time) string {
	if f.Caption != nil {
		return f.Caption(month)
	}
	return month.Format("January 2006")
}

func (f CalendarFormatters) weekday(day time.Weekday) string {
	if f.Weekday != nil {
		return f.Weekday(day)
	}
	return day.String()[:2]
}

func (f CalendarFormatters) day(date time.Time) string {
	if f.Day != nil {
		return f.Day(date)
	}
	return strconv.Itoa(date.Day())
}
