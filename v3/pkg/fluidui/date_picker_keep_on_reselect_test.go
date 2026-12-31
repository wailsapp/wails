package fluidui

import (
	"testing"
	"time"
)

// TestDatePickerKeepsTodayWhenPickedAgain: a form's date picker starts
// on today (KeepOnReselect). Enter on today, or a click on today's cell,
// keeps the date and closes the popup, where it used to clear the date;
// Backspace empties it, and a Required one keeps it.
func TestDatePickerKeepsTodayWhenPickedAgain(t *testing.T) {
	today := testDate(2026, time.October, 15)
	for _, by := range []string{"enter", "click"} {
		t.Run(by, func(t *testing.T) {
			ui, picker := datePickerFixture(t, &DatePickerOptions{Calendar: CalendarOptions{Selected: []time.Time{today}, KeepOnReselect: true}})
			changes := 0
			picker.OnEvent = func(e Event) {
				if e.Type == Change {
					changes++
				}
			}
			ui.PointerDown(40, 80)
			ui.PointerUp(40, 80)
			calendar := ui.byID[picker.ID+"::calendar"]
			if !picker.Open || ui.focused != calendar.ID {
				t.Fatalf("the click didn't open the calendar: open=%v focus=%s", picker.Open, ui.focused)
			}
			if by == "enter" {
				ui.KeyDown(KeyEnter, false)
			} else {
				b, ok := ui.CalendarDateBounds(calendar.ID, today)
				if !ok {
					t.Fatal("today has no cell")
				}
				ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
				ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
			}
			value, err := ui.DatePickerSelection(picker.ID)
			if err != nil || len(value.Dates) != 1 || !value.Dates[0].Equal(today) {
				t.Fatalf("picking today again left %v, %v", value.Dates, err)
			}
			if picker.Open || ui.byID[picker.ID+"::popover"].Open {
				t.Fatal("picking today again left the calendar open")
			}
			if changes != 0 {
				t.Fatalf("picking the same day reported %d changes", changes)
			}
		})
	}

	// Without KeepOnReselect, the calendar still toggles the day off.
	ui, picker := datePickerFixture(t, &DatePickerOptions{Calendar: CalendarOptions{Selected: []time.Time{today}}})
	ui.PointerDown(40, 80)
	ui.PointerUp(40, 80)
	ui.KeyDown(KeyEnter, false)
	if value, _ := ui.DatePickerSelection(picker.ID); len(value.Dates) != 0 {
		t.Fatalf("a plain date picker kept %v when its day was picked again", value.Dates)
	}

	// Backspace in the open calendar empties it and closes it; a Required
	// one keeps its date.
	for _, required := range []bool{false, true} {
		ui, picker := datePickerFixture(t, &DatePickerOptions{Calendar: CalendarOptions{Selected: []time.Time{today}, KeepOnReselect: true, Required: required}})
		ui.PointerDown(40, 80)
		ui.PointerUp(40, 80)
		ui.KeyDown(KeyBackspace, false)
		value, _ := ui.DatePickerSelection(picker.ID)
		if required && len(value.Dates) != 1 || !required && len(value.Dates) != 0 {
			t.Fatalf("Backspace (required %v) left %v", required, value.Dates)
		}
		if !required && picker.Open {
			t.Fatal("Backspace left the emptied calendar open")
		}
	}
}
