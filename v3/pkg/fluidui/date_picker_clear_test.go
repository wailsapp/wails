package fluidui

import (
	"testing"
	"time"
)

// TestDatePickerClearButton: a Clearable date picker shows its Clear
// button only while a date is chosen and the calendar isn't Required; a
// click on it empties the field and emits Change, without opening the
// calendar; a screen reader reaches it as a button named for the field,
// and it is no Tab stop.
func TestDatePickerClearButton(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	day := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	name := "Paid on"
	picker := &Widget{ID: "paid", Kind: DatePickerKind, Bounds: Rect{20, 20, 240, 36},
		DatePicker:    &DatePickerOptions{Clearable: true, Calendar: CalendarOptions{Month: day, Today: day, Selected: []time.Time{day}, KeepOnReselect: true}},
		Accessibility: &AccessibilityOptions{Label: &name}}
	var changes []CalendarSelection
	picker.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value.(CalendarSelection))
		}
	}
	if err := ui.Add(picker); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	clear := datePickerClearID(picker)
	if !ui.visible(ui.byID[clear]) {
		t.Fatal("the Clear button is hidden while a date is chosen")
	}
	bounds, _ := ui.Bounds(clear)
	if bounds.X+bounds.W > 260 || bounds.X < 200 || bounds.Y < 20 || bounds.Y+bounds.H > 56 {
		t.Fatalf("the Clear button sits at %+v, outside the trigger's end", bounds)
	}
	n := accessibleNode(t, ui, clear)
	if n.Role != AccessibilityButton || n.Name != "Clear Paid on" {
		t.Fatalf("clear node: %+v", n)
	}
	if ui.tabStop(ui.byID[clear]) {
		t.Fatal("the Clear button is a Tab stop")
	}
	clickElement(t, ui, clear)
	if ui.byID["paid::popover"].Open {
		t.Fatal("clearing opened the calendar")
	}
	if len(picker.DatePicker.Calendar.Selected) != 0 || len(changes) != 1 || len(changes[0].Dates) != 0 {
		t.Fatalf("after Clear: selected %v, changes %+v", picker.DatePicker.Calendar.Selected, changes)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if ui.visible(ui.byID[clear]) {
		t.Fatal("the Clear button shows on an empty field")
	}
	if err := ui.SetDatePickerSelection("paid", day); err != nil {
		t.Fatal(err)
	}
	picker.DatePicker.Calendar.Required = true
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if ui.visible(ui.byID[clear]) {
		t.Fatal("a required date shows a Clear button")
	}
	// Without Clearable there is no button at all.
	plain := &Widget{ID: "plain", Kind: DatePickerKind, Bounds: Rect{20, 80, 240, 36}, DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Month: day, Selected: []time.Time{day}}}}
	if err := ui.Add(plain); err != nil {
		t.Fatal(err)
	}
	if ui.byID["plain::clear"] != nil {
		t.Fatal("a date picker that doesn't ask for one has a Clear button")
	}
}
