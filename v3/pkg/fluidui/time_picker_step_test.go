package fluidui

import "testing"

// TestTimePickerMinuteStep: with a MinuteStep, Up and Down land on its
// multiples, a time between two first stepping to the next one that way,
// across midnight too; without one they step a minute.
func TestTimePickerMinuteStep(t *testing.T) {
	ui := NewUI()
	picker := &Widget{ID: "clock", Kind: TimePickerKind, TimePicker: &TimePickerOptions{Value: TimeOfDay{Hour: 10, Minute: 7}, MinuteStep: 15}}
	if err := ui.Add(picker); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key  Key
		want string
	}{{KeyDown, "10:15"}, {KeyDown, "10:30"}, {KeyUp, "10:15"}, {KeyUp, "10:00"}} {
		ui.timePickerKey(picker, step.key, Modifiers{})
		if picker.Text != step.want {
			t.Fatalf("%v gave %s, want %s", step.key, picker.Text, step.want)
		}
	}
	picker.TimePicker.Value = TimeOfDay{Hour: 10, Minute: 7}
	ui.timePickerKey(picker, KeyUp, Modifiers{})
	if picker.Text != "10:00" {
		t.Fatalf("Up from 10:07 gave %s", picker.Text)
	}
	picker.TimePicker.Value = TimeOfDay{Hour: 0, Minute: 5}
	ui.timePickerKey(picker, KeyUp, Modifiers{})
	ui.timePickerKey(picker, KeyUp, Modifiers{})
	if picker.Text != "23:45" {
		t.Fatalf("two Ups from 00:05 gave %s", picker.Text)
	}
	picker.TimePicker.MinuteStep = 0
	ui.timePickerKey(picker, KeyDown, Modifiers{})
	if picker.Text != "23:46" {
		t.Fatalf("a minute's step gave %s", picker.Text)
	}
}
