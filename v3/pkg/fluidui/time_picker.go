package fluidui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TimePrecision selects the smallest unit a time picker edits and displays.
// Lower units are normalised to zero, so an hour-precision value always has
// zero minutes and seconds.
type TimePrecision string

const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)

// TimeOfDay is a wall-clock time without a date or location. Fields are
// validated independently: Hour is 0..23, Minute and Second are 0..59.
type TimeOfDay struct {
	Hour, Minute, Second int
}

// Valid reports whether every field is inside its clock range.
func (t TimeOfDay) Valid() bool {
	return t.Hour >= 0 && t.Hour < 24 && t.Minute >= 0 && t.Minute < 60 && t.Second >= 0 && t.Second < 60
}

// Duration returns the time since midnight.
func (t TimeOfDay) Duration() time.Duration {
	return time.Duration(t.Hour)*time.Hour + time.Duration(t.Minute)*time.Minute + time.Duration(t.Second)*time.Second
}

// TimeOn combines the wall-clock value with date's calendar date and location.
func (t TimeOfDay) TimeOn(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), t.Hour, t.Minute, t.Second, 0, date.Location())
}

// TimeOfDayFromTime discards the date, location and sub-second component.
func TimeOfDayFromTime(value time.Time) TimeOfDay {
	return TimeOfDay{Hour: value.Hour(), Minute: value.Minute(), Second: value.Second()}
}

// String formats the value as a zero-padded 24-hour clock.
func (t TimeOfDay) String() string {
	return fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second)
}

// TimePickerOptions configures a native time-of-day field. Value is controlled
// by the application and only changes when the user commits a valid entry or
// presses the step affordances. Precision defaults to minutes. Hour12 displays
// and accepts a 12-hour clock with AM/PM while still allowing 24-hour entry
// when no meridiem is present.
//
// Format and Parse supply locale- or platform-specific presentation and entry.
// When Parse is nil, the default parser accepts "15", "15:04", "15:04:05",
// "3 PM", "3:04 PM" and "3:04:05 PM", with optional surrounding whitespace and
// case-insensitive meridiem suffixes. Returning a zero-value TimeOfDay from a
// custom parser is valid; invalid ranges are rejected before it is used.
//
// The field accepts ordinary text editing (typing, selection, clipboard and
// undo), Enter commits, Escape reverts, and Up/Down step by the configured
// precision. Invalid drafts remain visible with Widget.Invalid set and never
// replace Value.
type TimePickerOptions struct {
	// HourCycleExplicit preserves a 24-hour clock when a UI locale is installed.
	HourCycleExplicit bool
	locale            *Locale
	Value             TimeOfDay
	Precision         TimePrecision
	Hour12            bool
	Format            func(TimeOfDay) string
	Parse             func(string) (TimeOfDay, error)
	// MinuteStep, from 2 to 1440 at minute precision, is the minutes Up and
	// Down step by, to the next multiple of it: 10:07 steps up to 10:15
	// and down to 10:00 with 15.
	MinuteStep int
}

func (o *TimePickerOptions) precision() TimePrecision {
	if o == nil || o.Precision == "" {
		return TimePrecisionMinute
	}
	return o.Precision
}

func normalizeTimeOfDay(value TimeOfDay, precision TimePrecision) TimeOfDay {
	switch precision {
	case TimePrecisionHour:
		value.Minute, value.Second = 0, 0
	case TimePrecisionMinute:
		value.Second = 0
	}
	return value
}

func formatTimeOfDay(value TimeOfDay, precision TimePrecision, hour12 bool) string {
	if hour12 {
		hour := value.Hour % 12
		if hour == 0 {
			hour = 12
		}
		meridiem := "AM"
		if value.Hour >= 12 {
			meridiem = "PM"
		}
		switch precision {
		case TimePrecisionHour:
			return fmt.Sprintf("%d %s", hour, meridiem)
		case TimePrecisionSecond:
			return fmt.Sprintf("%d:%02d:%02d %s", hour, value.Minute, value.Second, meridiem)
		}
		return fmt.Sprintf("%d:%02d %s", hour, value.Minute, meridiem)
	}
	switch precision {
	case TimePrecisionHour:
		return fmt.Sprintf("%02d", value.Hour)
	case TimePrecisionSecond:
		return fmt.Sprintf("%02d:%02d:%02d", value.Hour, value.Minute, value.Second)
	}
	return fmt.Sprintf("%02d:%02d", value.Hour, value.Minute)
}

// parseTimeOfDay accepts the documented 12- and 24-hour forms. It does not
// accept fractional, signed or out-of-range fields.
func parseTimeOfDay(text string, precision TimePrecision) (TimeOfDay, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return TimeOfDay{}, fmt.Errorf("time is empty")
	}
	upper := strings.ToUpper(text)
	meridiem := 0 // -1 AM, 1 PM
	for _, suffix := range []string{"AM", "PM"} {
		if strings.HasSuffix(upper, suffix) {
			upper = strings.TrimSpace(strings.TrimSuffix(upper, suffix))
			if suffix == "AM" {
				meridiem = -1
			} else {
				meridiem = 1
			}
			break
		}
	}
	upper = strings.ReplaceAll(upper, " ", "")
	parts := strings.Split(upper, ":")
	if len(parts) > 3 {
		return TimeOfDay{}, fmt.Errorf("time %q has too many fields", text)
	}
	fields := [3]int{}
	for i, part := range parts {
		if part == "" || len(part) > 2 {
			return TimeOfDay{}, fmt.Errorf("time %q has an invalid field", text)
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return TimeOfDay{}, fmt.Errorf("time %q has a non-numeric field", text)
			}
		}
		number, err := strconv.Atoi(part)
		if err != nil {
			return TimeOfDay{}, fmt.Errorf("time %q has an invalid field", text)
		}
		fields[i] = number
	}
	hour, minute, second := fields[0], fields[1], fields[2]
	if meridiem != 0 {
		if hour < 1 || hour > 12 {
			return TimeOfDay{}, fmt.Errorf("hour %d is outside 1..12 for a 12-hour time", hour)
		}
		if hour == 12 {
			hour = 0
		}
		if meridiem > 0 {
			hour += 12
		}
	} else if hour > 23 {
		return TimeOfDay{}, fmt.Errorf("hour %d is outside 0..23", hour)
	}
	if minute > 59 {
		return TimeOfDay{}, fmt.Errorf("minute %d is outside 0..59", minute)
	}
	if second > 59 {
		return TimeOfDay{}, fmt.Errorf("second %d is outside 0..59", second)
	}
	return normalizeTimeOfDay(TimeOfDay{Hour: hour, Minute: minute, Second: second}, precision), nil
}

func validateTimePicker(w *Widget) error {
	if w.TimePicker == nil {
		return nil
	}
	switch w.TimePicker.precision() {
	case TimePrecisionHour, TimePrecisionMinute, TimePrecisionSecond:
	default:
		return fmt.Errorf("unsupported time picker precision %q", w.TimePicker.Precision)
	}
	if !w.TimePicker.Value.Valid() {
		return fmt.Errorf("time picker value requires an hour 0..23, minute 0..59 and second 0..59")
	}
	return nil
}

func (ui *UI) initTimePicker(w *Widget) error {
	if w.TimePicker == nil {
		w.TimePicker = &TimePickerOptions{}
	}
	options := w.TimePicker
	options.Value = normalizeTimeOfDay(options.Value, options.precision())
	w.Text = ui.timePickerText(options)
	return nil
}

func (ui *UI) timePicker(id string) (*Widget, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != TimePickerKind {
		return nil, fmt.Errorf("%q is not a time picker", id)
	}
	return w, nil
}

func (ui *UI) timePickerText(options *TimePickerOptions) string {
	if options.Format != nil {
		return options.Format(options.Value)
	}
	hour12 := options.Hour12
	if options.locale != nil && !options.HourCycleExplicit && !options.Hour12 {
		hour12 = !options.locale.Hour24
	}
	return formatTimeOfDay(options.Value, options.precision(), hour12)
}

func (ui *UI) parseTimePicker(options *TimePickerOptions, text string) (TimeOfDay, error) {
	if options.Parse != nil {
		value, err := options.Parse(text)
		if err != nil {
			return TimeOfDay{}, err
		}
		if !value.Valid() {
			return TimeOfDay{}, fmt.Errorf("time %q is outside the clock range", text)
		}
		return normalizeTimeOfDay(value, options.precision()), nil
	}
	return parseTimeOfDay(text, options.precision())
}

func (ui *UI) setTimePickerText(w *Widget) {
	w.Text = ui.timePickerText(w.TimePicker)
	w.cursor = len([]rune(w.Text))
	w.selectionAnchor = w.cursor
	ui.textEditResetColumn(w)
}

// TimePickerValue returns the committed time without invoking callbacks.
func (ui *UI) TimePickerValue(id string) (TimeOfDay, error) {
	w, err := ui.timePicker(id)
	if err != nil {
		return TimeOfDay{}, err
	}
	return w.TimePicker.Value, nil
}

// SetTimePickerValue validates and applies a controlled value, normalising
// lower units to the picker's precision. It emits Change when the value differs
// and clears an invalid draft, including its uncommitted text.
func (ui *UI) SetTimePickerValue(id string, value TimeOfDay) error {
	w, err := ui.timePicker(id)
	if err != nil {
		return err
	}
	if !value.Valid() {
		return fmt.Errorf("time requires an hour 0..23, minute 0..59 and second 0..59")
	}
	value = normalizeTimeOfDay(value, w.TimePicker.precision())
	changed := value != w.TimePicker.Value
	w.TimePicker.Value = value
	w.Invalid = false
	ui.setTimePickerText(w)
	if changed {
		ui.emit(w, Change, value)
	}
	return nil
}

// StepTimePicker advances a controlled value by delta units of its precision,
// wrapping at midnight, and emits Change. Callbacks may replace or remove the
// widget, so widgets are re-resolved after the callback.
func (ui *UI) StepTimePicker(id string, delta int) error {
	w, err := ui.timePicker(id)
	if err != nil {
		return err
	}
	if !ui.available(w) {
		return fmt.Errorf("time picker %q is unavailable", id)
	}
	ui.stepTimePicker(w, delta, true)
	return nil
}

func (ui *UI) stepTimePicker(w *Widget, delta int, commit bool) {
	if w == nil || w.TimePicker == nil || delta == 0 {
		return
	}
	unit := 60
	switch w.TimePicker.precision() {
	case TimePrecisionHour:
		unit = 3600
	case TimePrecisionSecond:
		unit = 1
	}
	seconds := w.TimePicker.Value.Hour*3600 + w.TimePicker.Value.Minute*60 + w.TimePicker.Value.Second
	seconds = timePickerStepped(w.TimePicker, seconds, delta, unit) % 86400 // time_picker_step.go
	if seconds < 0 {
		seconds += 86400
	}
	value := TimeOfDay{Hour: seconds / 3600, Minute: seconds % 3600 / 60, Second: seconds % 60}
	value = normalizeTimeOfDay(value, w.TimePicker.precision())
	if value == w.TimePicker.Value && w.Text == ui.timePickerText(w.TimePicker) {
		return
	}
	changed := value != w.TimePicker.Value
	w.TimePicker.Value = value
	w.Invalid = false
	ui.setTimePickerText(w)
	if changed {
		ui.emit(w, Change, value)
	}
	if commit {
		ui.emit(w, Commit, value)
	}
}

func (ui *UI) commitTimePicker(w *Widget, commit bool) error {
	if w == nil || w.TimePicker == nil {
		return nil
	}
	value, err := ui.parseTimePicker(w.TimePicker, w.Text)
	if err != nil {
		w.Invalid = true
		return err
	}
	changed := value != w.TimePicker.Value
	w.TimePicker.Value = value
	w.Invalid = false
	ui.setTimePickerText(w)
	if changed {
		ui.emit(w, Change, value)
	}
	if commit {
		ui.emit(w, Commit, value)
	}
	return nil
}

func (ui *UI) resetTimePicker(w *Widget) {
	w.Invalid = false
	ui.setTimePickerText(w)
}

func (ui *UI) timePickerKey(w *Widget, key Key, modifiers Modifiers) bool {
	if modifiers.Control || modifiers.Meta || modifiers.Alt {
		return false
	}
	switch key {
	case KeyUp, KeyDown:
		delta := 1
		if key == KeyUp {
			delta = -1
		}
		ui.stepTimePicker(w, delta, true)
		return true
	case KeyEnter:
		_ = ui.commitTimePicker(w, true)
		return true
	case KeyEscape:
		ui.resetTimePicker(w)
		ui.setFocus(nil, false)
		return true
	}
	return false
}

func (ui *UI) timePickerPointerDown(w *Widget, x, y float64) bool {
	if w == nil || w.Kind != TimePickerKind {
		return false
	}
	bounds := ui.worldBounds(w)
	if x < bounds.X+bounds.W-30 {
		return false
	}
	ui.setFocus(w, false)
	delta := 1
	if y < bounds.Y+bounds.H/2 {
		delta = -1
	}
	ui.stepTimePicker(w, delta, true)
	ui.captured = ""
	return true
}

func (ui *UI) drawTimePicker(r *Renderer, w *Widget, s State) {
	s.Focused = ui.focused == w.ID
	ui.drawTextControl(r, w, s)
	b := w.Bounds
	ink := r.Theme.MutedForeground
	ink.A = uint8(float64(ink.A) * s.DisabledOpacity(.4))
	icon := Rect{X: b.X + 12, Y: b.Y + (b.H-16)/2, W: 16, H: 16}
	r.Border(icon, 8, 1.5, ink)
	r.svgLine(icon.X, icon.Y, 16, [][2]float64{{8, 4}, {8, 8}, {11, 10}}, ink)
	x, cy := b.X+b.W-24, b.Y+b.H/2
	r.svgLine(x, cy-5, 10, [][2]float64{{2, 6}, {5, 3}, {8, 6}}, ink)
	r.svgLine(x, cy+5, 10, [][2]float64{{2, 4}, {5, 7}, {8, 4}}, ink)
}
