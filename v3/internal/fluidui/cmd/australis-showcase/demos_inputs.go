package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func demoButtonGroup() fluidui.Element {
	status := fluidui.NewText("buttongroup-status", "Nothing yet", fluidui.TextProps{})
	return column("buttongroup-demo",
		fluidui.NewButtonGroup("buttongroup-group", fluidui.ButtonGroupOptions{},
			fluidui.NewButton("buttongroup-undo", "Undo", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Undo" }}),
			fluidui.NewButtonGroupSeparator("buttongroup-rule", fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("buttongroup-redo", "Redo", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { status.Widget.Text = "Redo" }})),
		status)
}

func demoLabel() fluidui.Element {
	return column("label-demo",
		fluidui.NewLabel("label-text", "Email address"),
		fluidui.NewInput("label-input", fluidui.InputProps{Placeholder: "name@example.com"}).WithWidth(fluidui.Px(300)))
}

func demoField() fluidui.Element {
	return column("field-demo",
		fluidui.NewField("field-email", fluidui.FieldProps{Label: "Email", Description: "We never share it.", Required: true},
			fluidui.NewInput("field-email-input", fluidui.InputProps{Placeholder: "name@example.com"})).WithWidth(fluidui.Px(320)),
		fluidui.NewField("field-bad", fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput("field-bad-input", fluidui.InputProps{Value: "ab", Invalid: true})).WithWidth(fluidui.Px(320)))
}

func demoNativeSelect() fluidui.Element {
	status := fluidui.NewText("nativeselect-status", "Pick a language", fluidui.TextProps{})
	return column("nativeselect-demo",
		fluidui.NewNativeSelect("nativeselect-select", fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options:     []fluidui.SelectOption{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "ts", Label: "TypeScript"}},
			OnChange:    func(v string) { status.Widget.Text = "Selected: " + v },
		}).WithWidth(fluidui.Px(260)),
		status)
}

func demoInputGroup() fluidui.Element {
	status := fluidui.NewText("inputgroup-status", "Type an address", fluidui.TextProps{})
	return column("inputgroup-demo",
		fluidui.NewInputGroup("inputgroup-group",
			fluidui.NewInputGroupAddon("inputgroup-start", fluidui.InputGroupAddonOptions{}, fluidui.NewInputGroupText("inputgroup-prefix", "https://")),
			fluidui.NewInput("inputgroup-input", fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon("inputgroup-end", fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("inputgroup-go", "Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary, OnClick: func() { status.Widget.Text = "Address submitted" }}}))).WithWidth(fluidui.Px(380)),
		status)
}

func demoInputOTP() fluidui.Element {
	status := fluidui.NewText("otp-status", "Enter the six-digit code", fluidui.TextProps{})
	return column("otp-demo",
		fluidui.NewInputOTP("otp-input", fluidui.InputOTPProps{Options: fluidui.InputOTPOptions{
			Groups: []int{3, 3}, Pattern: fluidui.OTPDigits,
			OnComplete: func(code string) { status.Widget.Text = "Complete: " + code },
		}}),
		status)
}

func demoCombobox() fluidui.Element {
	status := fluidui.NewText("combobox-status", "Search a framework", fluidui.TextProps{})
	return column("combobox-demo",
		fluidui.NewCombobox("combobox-input", fluidui.ComboboxProps{
			Placeholder: "Search a framework…",
			Options: fluidui.ComboboxOptions{ShowClear: true, AutoHighlight: true, Options: []fluidui.ComboboxOption{
				{Value: "go", Text: "Go"}, {Value: "wails", Text: "Wails"}, {Value: "ebiten", Text: "Ebitengine"}, {Value: "gio", Text: "Gio"}}},
			OnChange: func(v fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + v.Text },
		}).WithWidth(fluidui.Px(300)),
		status)
}

func demoCommand() fluidui.Element {
	status := fluidui.NewText("command-status", "Press Enter on an action", fluidui.TextProps{})
	return column("command-demo",
		fluidui.NewCommand("command-palette", fluidui.CommandProps{
			Options: fluidui.CommandOptions{Placeholder: "Search for an action…", Items: []fluidui.CommandItem{
				{ID: "calendar", Text: "Calendar", Shortcut: "Ctrl+C"}, {ID: "search", Text: "Search files", Shortcut: "Ctrl+K"},
				{ID: "settings", Text: "Settings"}, {ID: "help", Text: "Help and documentation"}}},
			OnSelect: func(v fluidui.CommandSelection) { status.Widget.Text = "Invoked: " + v.Text },
		}).WithWidth(fluidui.Px(420)).WithHeight(fluidui.Px(260)),
		status)
}

func demoDatePicker() fluidui.Element {
	status := fluidui.NewText("datepicker-status", "No date chosen", fluidui.TextProps{})
	return column("datepicker-demo",
		fluidui.NewDatePicker("datepicker-input", fluidui.DatePickerProps{OnChange: func(v fluidui.CalendarSelection) {
			status.Widget.Text = fmt.Sprint("Chosen: ", v.Dates)
		}}),
		status)
}

func demoCalendar() fluidui.Element {
	status := fluidui.NewText("calendar-status", "Pick a range", fluidui.TextProps{})
	return column("calendar-demo",
		fluidui.NewCalendar("calendar-range", fluidui.CalendarProps{Options: fluidui.CalendarOptions{Mode: fluidui.CalendarRange, FixedWeeks: true},
			OnChange: func(v fluidui.CalendarSelection) { status.Widget.Text = fmt.Sprint("Selected: ", v.Dates) }}),
		status)
}

func demoTimePicker() fluidui.Element {
	status := fluidui.NewText("timepicker-status", "Set a time", fluidui.TextProps{})
	return column("timepicker-demo",
		fluidui.NewTimePicker("timepicker-input", fluidui.TimePickerProps{OnChange: func(v fluidui.TimeOfDay) {
			status.Widget.Text = fmt.Sprint("Time: ", v)
		}}),
		status)
}
