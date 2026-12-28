package fluidui

import (
	"strings"
	"testing"
)

func timeOfDay(hour, minute, second int) TimeOfDay {
	return TimeOfDay{Hour: hour, Minute: minute, Second: second}
}

func timePickerFixture(t *testing.T, options TimePickerOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 500, 300}
	w := &Widget{ID: "time", Kind: TimePickerKind, Bounds: Rect{20, 20, 200, 36}, TimePicker: &options}
	addWidget(t, ui, w)
	if err := ui.Focus("time"); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func enterTime(t *testing.T, ui *UI, text string) {
	t.Helper()
	if err := ui.SetSelection("time", 0, len([]rune(text))); err != nil {
		t.Fatal(err)
	}
	// Select the complete committed value rather than only the new text.
	w, _ := ui.Lookup("time")
	if err := ui.SetSelection("time", 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	ui.TextInput(text)
	ui.KeyDown(KeyEnter, false)
}

func TestTimeOfDayFormattingAndValidation(t *testing.T) {
	tests := []struct {
		name      string
		value     TimeOfDay
		precision TimePrecision
		hour12    bool
		want      string
	}{
		{"24-hour hour", timeOfDay(9, 5, 7), TimePrecisionHour, false, "09"},
		{"24-hour minute", timeOfDay(9, 5, 7), TimePrecisionMinute, false, "09:05"},
		{"24-hour second", timeOfDay(9, 5, 7), TimePrecisionSecond, false, "09:05:07"},
		{"12-hour hour", timeOfDay(21, 5, 7), TimePrecisionHour, true, "9 PM"},
		{"12-hour minute", timeOfDay(0, 5, 7), TimePrecisionMinute, true, "12:05 AM"},
		{"12-hour second", timeOfDay(12, 5, 7), TimePrecisionSecond, true, "12:05:07 PM"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := formatTimeOfDay(test.value, test.precision, test.hour12); got != test.want {
				t.Fatalf("format = %q, want %q", got, test.want)
			}
		})
	}
	for _, value := range []TimeOfDay{{Hour: -1}, {Hour: 24}, {Minute: 60}, {Second: -1}} {
		if value.Valid() {
			t.Fatalf("%+v reported valid", value)
		}
	}
}

func TestTimePickerParsesDocumentedForms(t *testing.T) {
	tests := []struct {
		text      string
		precision TimePrecision
		want      TimeOfDay
		invalid   bool
	}{
		{"15", TimePrecisionMinute, timeOfDay(15, 0, 0), false},
		{"15:04", TimePrecisionMinute, timeOfDay(15, 4, 0), false},
		{"15:04:05", TimePrecisionSecond, timeOfDay(15, 4, 5), false},
		{"3 PM", TimePrecisionMinute, timeOfDay(15, 0, 0), false},
		{"3:04 pm", TimePrecisionMinute, timeOfDay(15, 4, 0), false},
		{"12:05 AM", TimePrecisionSecond, timeOfDay(0, 5, 0), false},
		{"12:05 PM", TimePrecisionSecond, timeOfDay(12, 5, 0), false},
		{" 09:30 ", TimePrecisionMinute, timeOfDay(9, 30, 0), false},
		{"09:30:45", TimePrecisionMinute, timeOfDay(9, 30, 0), false},
		{"24:00", TimePrecisionMinute, TimeOfDay{}, true},
		{"12:60", TimePrecisionMinute, TimeOfDay{}, true},
		{"0:30 PM", TimePrecisionMinute, TimeOfDay{}, true},
		{"13 PM", TimePrecisionMinute, TimeOfDay{}, true},
		{"9:3x", TimePrecisionMinute, TimeOfDay{}, true},
		{"", TimePrecisionMinute, TimeOfDay{}, true},
	}
	for _, test := range tests {
		t.Run(strings.ReplaceAll(test.text, " ", "_"), func(t *testing.T) {
			got, err := parseTimeOfDay(test.text, test.precision)
			if test.invalid {
				if err == nil {
					t.Fatalf("parse(%q) = %+v, want an error", test.text, got)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("parse(%q) = %+v, %v; want %+v", test.text, got, err, test.want)
			}
		})
	}
}

func TestTimePickerTypingCommitAndInvalidDraft(t *testing.T) {
	ui, picker := timePickerFixture(t, TimePickerOptions{Value: timeOfDay(8, 15, 0)})
	var changes []TimeOfDay
	var commits []TimeOfDay
	picker.OnEvent = func(e Event) {
		switch e.Type {
		case Change:
			changes = append(changes, e.Value.(TimeOfDay))
		case Commit:
			commits = append(commits, e.Value.(TimeOfDay))
		}
	}
	if picker.Text != "08:15" {
		t.Fatalf("initial text = %q", picker.Text)
	}
	enterTime(t, ui, "17:45")
	if picker.Invalid || picker.TimePicker.Value != timeOfDay(17, 45, 0) || len(changes) != 1 || changes[0] != timeOfDay(17, 45, 0) || len(commits) != 1 {
		t.Fatalf("valid commit failed: value=%+v invalid=%v changes=%v commits=%v", picker.TimePicker.Value, picker.Invalid, changes, commits)
	}
	if picker.Text != "17:45" {
		t.Fatalf("committed text = %q", picker.Text)
	}
	enterTime(t, ui, "25:90")
	if !picker.Invalid || picker.TimePicker.Value != timeOfDay(17, 45, 0) || len(changes) != 1 || picker.Text != "25:90" {
		t.Fatalf("invalid draft was accepted: value=%+v invalid=%v changes=%v text=%q", picker.TimePicker.Value, picker.Invalid, changes, picker.Text)
	}
	enterTime(t, ui, "07:05")
	if picker.Invalid || picker.TimePicker.Value != timeOfDay(7, 5, 0) || len(changes) != 2 {
		t.Fatalf("correction failed: value=%+v invalid=%v changes=%v", picker.TimePicker.Value, picker.Invalid, changes)
	}
}

func TestTimePickerHour12EntryAndDisplay(t *testing.T) {
	ui, picker := timePickerFixture(t, TimePickerOptions{Value: timeOfDay(14, 30, 0), Hour12: true})
	if picker.Text != "2:30 PM" {
		t.Fatalf("initial text = %q", picker.Text)
	}
	enterTime(t, ui, "12:05 AM")
	if picker.TimePicker.Value != timeOfDay(0, 5, 0) || picker.Text != "12:05 AM" {
		t.Fatalf("12-hour AM entry = %+v %q", picker.TimePicker.Value, picker.Text)
	}
	enterTime(t, ui, "9:40 PM")
	if picker.TimePicker.Value != timeOfDay(21, 40, 0) || picker.Text != "9:40 PM" {
		t.Fatalf("12-hour PM entry = %+v %q", picker.TimePicker.Value, picker.Text)
	}
}

func TestTimePickerPrecisionSteppingAndWrapping(t *testing.T) {
	_, picker := timePickerFixture(t, TimePickerOptions{Value: timeOfDay(23, 59, 30), Precision: TimePrecisionMinute})
	if picker.Text != "23:59" {
		t.Fatalf("minute precision text = %q", picker.Text)
	}
	ui, _ := timePickerFixture(t, TimePickerOptions{Value: timeOfDay(23, 59, 0), Precision: TimePrecisionMinute})
	if err := ui.StepTimePicker("time", 1); err != nil {
		t.Fatal(err)
	}
	value, _ := ui.TimePickerValue("time")
	if value != timeOfDay(0, 0, 0) {
		t.Fatalf("minute wrap = %+v", value)
	}
	if err := ui.StepTimePicker("time", -1); err != nil {
		t.Fatal(err)
	}
	value, _ = ui.TimePickerValue("time")
	if value != timeOfDay(23, 59, 0) {
		t.Fatalf("minute reverse wrap = %+v", value)
	}

	ui, picker = timePickerFixture(t, TimePickerOptions{Value: timeOfDay(10, 20, 58), Precision: TimePrecisionSecond})
	ui.KeyDown(KeyUp, false)
	value, _ = ui.TimePickerValue("time")
	if value != timeOfDay(10, 20, 57) || picker.Text != "10:20:57" {
		t.Fatalf("Up step = %+v %q", value, picker.Text)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyDown, false)
	value, _ = ui.TimePickerValue("time")
	if value != timeOfDay(10, 20, 59) {
		t.Fatalf("Down step = %+v", value)
	}
}

func TestTimePickerEscapeBlurAndControlledValue(t *testing.T) {
	ui, picker := timePickerFixture(t, TimePickerOptions{Value: timeOfDay(6, 0, 0)})
	if err := ui.SetSelection("time", 0, len([]rune(picker.Text))); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("11:11")
	ui.KeyDown(KeyEscape, false)
	if picker.TimePicker.Value != timeOfDay(6, 0, 0) || picker.Text != "06:00" || picker.Invalid || ui.focused != "" {
		t.Fatalf("Escape did not restore: value=%+v text=%q invalid=%v focus=%q", picker.TimePicker.Value, picker.Text, picker.Invalid, ui.focused)
	}

	if err := ui.Focus("time"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetSelection("time", 0, len([]rune(picker.Text))); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("09:20")
	other := &Widget{ID: "other", Kind: ButtonKind, Bounds: Rect{300, 200, 80, 30}}
	addWidget(t, ui, other)
	if err := ui.Focus("other"); err != nil {
		t.Fatal(err)
	}
	if picker.TimePicker.Value != timeOfDay(9, 20, 0) {
		t.Fatalf("blur did not commit: %+v", picker.TimePicker.Value)
	}

	var changes []TimeOfDay
	picker.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value.(TimeOfDay))
		}
	}
	if err := ui.SetTimePickerValue("time", timeOfDay(22, 4, 59)); err != nil {
		t.Fatal(err)
	}
	if picker.TimePicker.Value != timeOfDay(22, 4, 0) || picker.Text != "22:04" || len(changes) != 1 {
		t.Fatalf("programmatic value = %+v %q changes=%v", picker.TimePicker.Value, picker.Text, changes)
	}
	if err := ui.SetTimePickerValue("time", timeOfDay(24, 0, 0)); err == nil {
		t.Fatal("out-of-range programmatic value accepted")
	}
	if _, err := ui.TimePickerValue("other"); err == nil {
		t.Fatal("non-time-picker resolved as a time picker")
	}
}

func TestTimePickerCustomFormatAndParse(t *testing.T) {
	ui, picker := timePickerFixture(t, TimePickerOptions{
		Value: timeOfDay(13, 5, 0),
		Format: func(value TimeOfDay) string {
			return strings.TrimSuffix(value.TimeOn(testDate(2026, 1, 1)).Format("03:04 pm"), " pm") + "h"
		},
		Parse: func(text string) (TimeOfDay, error) {
			if !strings.HasSuffix(text, "h") {
				return TimeOfDay{}, errInvalidTime
			}
			return parseTimeOfDay(strings.TrimSuffix(text, "h"), TimePrecisionMinute)
		},
	})
	if picker.Text != "01:05h" {
		t.Fatalf("custom format = %q", picker.Text)
	}
	if err := ui.SetSelection("time", 0, len([]rune(picker.Text))); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("16:42h")
	ui.KeyDown(KeyEnter, false)
	if picker.TimePicker.Value != timeOfDay(16, 42, 0) || picker.Text != "04:42h" {
		t.Fatalf("custom parse = %+v %q", picker.TimePicker.Value, picker.Text)
	}
}

var errInvalidTime = &timeError{"expected the custom h suffix"}

type timeError struct{ message string }

func (e *timeError) Error() string { return e.message }
