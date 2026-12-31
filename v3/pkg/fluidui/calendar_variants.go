package fluidui

import (
	"fmt"
	"time"
)

// CalendarDayState describes the day passed to CalendarOptions.PaintDay.
type CalendarDayState struct {
	Date                                        time.Time
	Selected, RangeStart, RangeEnd, RangeMiddle bool
	State
}

func validateCalendarPresentation(c *CalendarOptions) error {
	if c.WeekStartsOn < time.Sunday || c.WeekStartsOn > time.Saturday {
		return fmt.Errorf("calendar WeekStartsOn must be a weekday")
	}
	if !finite(c.CellSize) || c.CellSize < 0 || c.CellSize > 512 {
		return fmt.Errorf("calendar cell size must be finite, nonnegative and at most 512")
	}
	if c.FirstWeekContainsDate < 0 || c.FirstWeekContainsDate > 7 {
		return fmt.Errorf("calendar FirstWeekContainsDate must be between 1 and 7, or zero for the default")
	}
	return nil
}

func (c *CalendarOptions) cellSize() float64 {
	if c.CellSize > 0 {
		return c.CellSize
	}
	return calendarCell * c.fontScale()
}

func (c *CalendarOptions) gridY() float64 {
	return calendarGridY + c.cellSize() - calendarCell + calendarWeekday*(c.fontScale()-1)
}

// Calendar height follows square day cells after flex has assigned a width.
func calendarMeasure(ui *UI, w *Widget, width, _ float64) (float64, float64) {
	naturalWidth, _ := calendarSize(w)
	measuredWidth := naturalWidth
	style := flexStyle(w)
	stretch := false
	if parent := ui.byID[w.Parent]; parent != nil && isFlexKind(parent.Kind) {
		parentStyle := flexStyle(parent)
		stretch = !horizontal(parentStyle.Direction) && alignment(&style, &parentStyle) == AlignStretch
	}
	if w.preferred.W > 0 {
		measuredWidth = w.preferred.W
	}
	if finite(width) && width > 0 && (stretch || style.Width.Unit != AutoLength || style.Grow > 0 || w.preferred.W > 0) {
		measuredWidth = width
	}
	_, rows := w.Calendar.grid()
	last := w.Calendar.cellBounds(Rect{W: measuredWidth}, (rows-1)*7, LeftToRight)
	height := last.Y + last.H + calendarPadding
	if w.preferred.H > 0 {
		height = w.preferred.H
	}
	return measuredWidth, height
}

func (c *CalendarOptions) cellBounds(b Rect, index int, direction Direction) Rect {
	offset := 0.
	if c.ShowWeekNumbers {
		offset = c.cellSize()
	}
	width := max(c.cellSize(), (b.W-2*calendarPadding-offset)/7)
	box := Rect{b.X + calendarPadding + offset + float64(index%7)*width, b.Y + c.gridY() + float64(index/7)*(width+8), width, width}
	return calendarMirrorBox(box, b, direction)
}

func (ui *UI) calendarDayBounds(w *Widget, b Rect, index int) Rect {
	return w.Calendar.cellBounds(b, index, widgetDirection(w))
}

func calendarMirrorBox(box, b Rect, direction Direction) Rect {
	if direction == RightToLeft {
		box.X = b.X + b.W - (box.X - b.X) - box.W
	}
	return box
}

func (c *CalendarOptions) navBounds(b Rect, delta int, direction Direction) Rect {
	box := Rect{b.X + calendarPadding, b.Y + calendarPadding, c.cellSize(), c.cellSize()}
	if delta > 0 {
		box.X = b.X + b.W - calendarPadding - box.W
	}
	return calendarMirrorBox(box, b, direction)
}

func (c *CalendarOptions) weekStartsOn() time.Weekday {
	if c.ISOWeek {
		return time.Monday
	}
	if c.locale != nil && !c.WeekStartsOnExplicit && c.WeekStartsOn == time.Sunday {
		return c.locale.FirstWeekday
	}
	return c.WeekStartsOn
}

func (c *CalendarOptions) monthLabel(month time.Time) string {
	if c.Formatters.Caption == nil && c.FormatMonth != nil {
		return c.FormatMonth(month)
	}
	if c.Formatters.Caption == nil && c.locale != nil {
		return c.locale.month(month)
	}
	return c.Formatters.caption(month)
}

func (c *CalendarOptions) weekdayLabel(day time.Weekday) string {
	if c.Formatters.Weekday == nil && c.FormatWeekday != nil {
		return c.FormatWeekday(day)
	}
	if c.Formatters.Weekday == nil && c.locale != nil {
		return c.locale.weekday(day)
	}
	return c.Formatters.weekday(day)
}

func (c *CalendarOptions) dayLabel(day time.Time) string {
	if c.Formatters.Day == nil && c.FormatDay != nil {
		return c.FormatDay(day)
	}
	return c.Formatters.day(day)
}

func (c *CalendarOptions) weekLabel(start time.Time) string {
	if c.Formatters.WeekNumber != nil {
		return c.Formatters.WeekNumber(start)
	}
	if c.WeekNumber != nil {
		return c.WeekNumber(start)
	}
	if c.ISOWeek {
		_, week := start.ISOWeek()
		return fmt.Sprintf("%02d", week)
	}
	year := start.Year()
	first := c.weekYearStart(year)
	if start.Before(first) {
		first = c.weekYearStart(year - 1)
	} else if next := c.weekYearStart(year + 1); !start.Before(next) {
		first = next
	}
	week := int(start.Sub(first).Hours()/24)/7 + 1
	return fmt.Sprintf("%02d", week)
}

func (c *CalendarOptions) weekYearStart(year int) time.Time {
	day := max(1, c.FirstWeekContainsDate)
	date := time.Date(year, time.January, day, 0, 0, 0, 0, time.UTC)
	return date.AddDate(0, 0, -(int(date.Weekday())-int(c.weekStartsOn())+7)%7)
}

func (ui *UI) drawCalendarWeeks(r *Renderer, w *Widget, start time.Time, rows int) {
	c := w.Calendar
	if !c.ShowWeekNumbers {
		return
	}
	for row := 0; row < rows; row++ {
		cell := c.cellBounds(w.Bounds, row*7, LeftToRight)
		box := Rect{w.Bounds.X + calendarPadding, cell.Y, c.cellSize(), c.cellSize()}
		box = calendarMirrorBox(box, w.Bounds, widgetDirection(w))
		r.Text(box, c.weekLabel(start.AddDate(0, 0, row*7)), 12.8, 400, r.Theme.MutedForeground, true)
	}
}

func (c *CalendarOptions) fontScale() float64 {
	if c.textScale == 0 {
		return 1
	}
	return c.textScale
}
