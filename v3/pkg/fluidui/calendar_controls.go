package fluidui

import (
	"fmt"
	"strconv"
	"time"
)

// CalendarControlsProps replaces a retained calendar's caption with month/year selectors.
// The child calendar's ID is id+"::calendar" for UI calendar operations.
// The inclusive year range defaults to 100 years either side of Today.
// It is intersected with MinDate/MaxDate. MonthNames is copied by construction.
type CalendarControlsProps struct {
	CalendarProps
	StartYear, EndYear int
	MonthNames         []string
}

func NewCalendarControls(props CalendarControlsProps) Element {
	return idNewCalendarControls(placeholderID(), props)
}

// idNewCalendarControls is NewCalendarControls with the ID it is given.
func idNewCalendarControls(id string, props CalendarControlsProps) Element {
	root := idFlexColumn(id).Gap(8).NoShrink()
	root.Widget.Disabled = props.Disabled
	calendar := idNewCalendar(id+"::calendar", props.CalendarProps).Fluid().NoShrink()
	start, end, err := calendarControlYears(calendar.Widget.Calendar, props)
	if err != nil {
		root.err = err
		return root
	}
	calendar.Widget.Calendar.HideNavigation = true
	calendar.Widget.Calendar.captionControls = true
	var months, years []SelectOption
	for month := 1; month <= 12; month++ {
		label := time.Month(month).String()
		if len(props.MonthNames) == 12 {
			label = props.MonthNames[month-1]
		}
		months = append(months, SelectOption{Value: strconv.Itoa(month), Label: label})
	}
	for year := start; year <= end; year++ {
		label := strconv.Itoa(year)
		years = append(years, SelectOption{Value: label, Label: label})
	}
	month := idSelect(id + "::month").Options(months).Disabled(props.Disabled).WithFlex(FlexStyle{Height: Px(32), MinWidth: Px(0)})
	year := idSelect(id + "::year").Options(years).Disabled(props.Disabled).Height(Px(32)).NoShrink()
	caption := idNewFlex(id+"::caption", FlexStyle{Direction: Row, Gap: 6, Justify: JustifyCenter, AlignItems: AlignCenter,
		Position: Absolute, Left: Px(calendarPadding), Right: Px(calendarPadding), Height: Px(32), Order: 1}, month, year)
	state := &calendarControls{calendar: calendar.Widget, month: month.Widget, year: year.Widget}
	root.Widget.component = &componentHooks{state: state, beforeLayout: func(ui *UI, _ *Widget) {
		state.layout(ui, caption.Widget)
	}}
	callback := calendar.Widget.OnEvent
	calendar.Widget.OnEvent = func(event Event) {
		state.sync()
		if callback != nil {
			callback(event)
		}
		state.sync()
	}
	// Register selectors before the grid for Tab order; paint their absolute
	// caption after the calendar surface using its flex order.
	return root.WithChildren(caption, calendar)
}

func calendarControlYears(c *CalendarOptions, props CalendarControlsProps) (int, int, error) {
	today := props.Options.Today
	if today.IsZero() {
		today = time.Now()
	}
	start, end := props.StartYear, props.EndYear
	if start == 0 {
		start = max(1, today.Year()-100)
	}
	if end == 0 {
		end = min(9999, today.Year()+100)
	}
	if start < 1 || end > 9999 || start > end || len(props.MonthNames) != 0 && len(props.MonthNames) != 12 {
		return 0, 0, fmt.Errorf("calendar controls require an ordered year range within 1..9999 and zero or twelve month names")
	}
	first, last := time.Date(start, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(end, 12, 31, 0, 0, 0, 0, time.UTC)
	if c.MinDate.IsZero() || calendarDate(c.MinDate).Before(first) {
		c.MinDate = first
	}
	if c.MaxDate.IsZero() || calendarDate(c.MaxDate).After(last) {
		c.MaxDate = last
	}
	if err := validateCalendar(&Widget{Calendar: c}); err != nil {
		return 0, 0, err
	}
	return c.MinDate.Year(), c.MaxDate.Year(), nil
}

type calendarControls struct {
	calendar, month, year *Widget
	owner                 *UI
}

func (c *calendarControls) layout(ui *UI, caption *Widget) {
	c.bind(ui)
	c.sync()
	caption.Flex.Top = Px(calendarPadding + (c.calendar.Calendar.cellSize()-32)/2)
	for _, selector := range []*Widget{c.month, c.year} {
		measure := componentTextMeasurer(ui, selector, 14, 400)
		selector.Flex.Width = Px(measure(selectLabel(selector)) + selectTriggerReservedWidth)
	}
}

func (c *calendarControls) sync() {
	date := c.calendar.Calendar.Month
	c.month.Choice, c.year.Choice = strconv.Itoa(int(date.Month())), strconv.Itoa(date.Year())
	c.month.Disabled, c.year.Disabled = c.calendar.Disabled, c.calendar.Disabled
	for index := range c.month.Options {
		month := time.Date(date.Year(), time.Month(index+1), 1, 0, 0, 0, 0, time.UTC)
		c.month.Options[index].Disabled = !c.calendar.Calendar.clampMonth(month).Equal(month)
	}
	for index := range c.year.Options {
		year, _ := strconv.Atoi(c.year.Options[index].Value)
		c.year.Options[index].Disabled = year < c.calendar.Calendar.MinDate.Year() || year > c.calendar.Calendar.MaxDate.Year()
	}
}

func (c *calendarControls) bind(ui *UI) {
	if c.owner == ui {
		return
	}
	c.owner = ui
	for _, selector := range []*Widget{c.month, c.year} {
		selector.OnEvent = func(event Event) {
			if event.Type != Change || ui.byID[c.calendar.ID] != c.calendar || !ui.available(c.calendar) {
				return
			}
			value, err := strconv.Atoi(event.Value.(string))
			if err != nil {
				return
			}
			date := c.calendar.Calendar.Month
			month, year := date.Month(), date.Year()
			if selector == c.month {
				month = time.Month(value)
			} else {
				year = value
			}
			_ = ui.SetCalendarMonth(c.calendar.ID, time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
			c.sync()
		}
	}
}
