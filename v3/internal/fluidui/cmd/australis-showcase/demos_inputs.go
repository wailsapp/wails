package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func demoButtonGroup() fluidui.Element {
	status := fluidui.NewText("Nothing yet", fluidui.TextProps{}).ID("buttongroup-status")
	return column("buttongroup-demo",
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("Undo", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Undo" }}).ID("buttongroup-undo"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}).ID("buttongroup-rule"),
			fluidui.NewButton("Redo", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Redo" }}).ID("buttongroup-redo")).ID("buttongroup-group"),
		status)
}

func demoLabel() fluidui.Element {
	return column("label-demo",
		fluidui.NewLabel("Email address").ID("label-text"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("label-input").WithWidth(fluidui.Px(300)))
}

func demoField() fluidui.Element {
	return column("field-demo",
		fluidui.NewField(fluidui.FieldProps{Label: "Email", Description: "We never share it.", Required: true},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("field-email-input")).ID("field-email").WithWidth(fluidui.Px(320)),
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab", Invalid: true}).ID("field-bad-input")).ID("field-bad").WithWidth(fluidui.Px(320)))
}

func demoNativeSelect() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{}).ID("nativeselect-status")
	return column("nativeselect-demo",
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options:     []fluidui.SelectOption{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "ts", Label: "TypeScript"}},
			OnChange:    func(v string) { status.Widget.Text = "Selected: " + v },
		}).ID("nativeselect-select").WithWidth(fluidui.Px(260)),
		status)
}

func demoInputGroup() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{}).ID("inputgroup-status")
	return column("inputgroup-demo",
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{}, fluidui.NewInputGroupText("https://").ID("inputgroup-prefix")).ID("inputgroup-start"),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}).ID("inputgroup-input"),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary, OnClick: func() { status.Widget.Text = "Address submitted" }}}).ID("inputgroup-go")).ID("inputgroup-end")).ID("inputgroup-group").WithWidth(fluidui.Px(380)),
		status)
}

func demoInputOTP() fluidui.Element {
	status := fluidui.NewText("Enter the six-digit code", fluidui.TextProps{}).ID("otp-status")
	return column("otp-demo",
		fluidui.NewInputOTP(fluidui.InputOTPProps{Options: fluidui.InputOTPOptions{
			Groups: []int{3, 3}, Pattern: fluidui.OTPDigits,
			OnComplete: func(code string) { status.Widget.Text = "Complete: " + code },
		}}).ID("otp-input"),
		status)
}

func demoCombobox() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{}).ID("combobox-status")
	return column("combobox-demo",
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework…",
			Options: fluidui.ComboboxOptions{ShowClear: true, AutoHighlight: true, Options: []fluidui.ComboboxOption{
				{Value: "go", Text: "Go"}, {Value: "wails", Text: "Wails"}, {Value: "ebiten", Text: "Ebitengine"}, {Value: "gio", Text: "Gio"}}},
			OnChange: func(v fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + v.Text },
		}).ID("combobox-input").WithWidth(fluidui.Px(300)),
		status)
}

func demoCommand() fluidui.Element {
	status := fluidui.NewText("Press Enter on an action", fluidui.TextProps{}).ID("command-status")
	return column("command-demo",
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{Placeholder: "Search for an action…", Items: []fluidui.CommandItem{
				{ID: "calendar", Text: "Calendar", Shortcut: "Ctrl+C"}, {ID: "search", Text: "Search files", Shortcut: "Ctrl+K"},
				{ID: "settings", Text: "Settings"}, {ID: "help", Text: "Help and documentation"}}},
			OnSelect: func(v fluidui.CommandSelection) { status.Widget.Text = "Invoked: " + v.Text },
		}).ID("command-palette").WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(260)),
		status)
}

func demoDatePicker() fluidui.Element {
	status := fluidui.NewText("No date chosen", fluidui.TextProps{}).ID("datepicker-status")
	return column("datepicker-demo",
		fluidui.NewDatePicker(fluidui.DatePickerProps{OnChange: func(v fluidui.CalendarSelection) {
			status.Widget.Text = fmt.Sprint("Chosen: ", v.Dates)
		}}).ID("datepicker-input"),
		status)
}

func demoCalendar() fluidui.Element {
	status := fluidui.NewText("Pick a range", fluidui.TextProps{}).ID("calendar-status")
	return column("calendar-demo",
		fluidui.NewCalendar(fluidui.CalendarProps{Options: fluidui.CalendarOptions{Mode: fluidui.CalendarRange, FixedWeeks: true},
			OnChange: func(v fluidui.CalendarSelection) { status.Widget.Text = fmt.Sprint("Selected: ", v.Dates) }}).ID("calendar-range"),
		status)
}

func demoTimePicker() fluidui.Element {
	status := fluidui.NewText("Set a time", fluidui.TextProps{}).ID("timepicker-status")
	return column("timepicker-demo",
		fluidui.NewTimePicker(fluidui.TimePickerProps{OnChange: func(v fluidui.TimeOfDay) {
			status.Widget.Text = fmt.Sprint("Time: ", v)
		}}).ID("timepicker-input"),
		status)
}
