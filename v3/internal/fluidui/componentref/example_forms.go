package componentref

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func inputExample() fluidui.Element {
	greeting := fluidui.NewText("greeting", "Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex("input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("name-label", "Your name").For("name"),
		fluidui.NewInput("name", fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}),
		greeting,
		fluidui.NewLabel("email-label", "Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput("email", fluidui.InputProps{Value: "ada@example", Invalid: true}))
}

func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("address-status", "Type an address", fluidui.TextProps{})
	return fluidui.NewFlex("input-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup("address",
			fluidui.NewInputGroupAddon("address-start", fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("scheme", "https://")),
			fluidui.NewInput("address-input", fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon("address-end", fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("go", "Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}

func textareaExample() fluidui.Element {
	count := fluidui.NewText("message-count", "0 characters", fluidui.TextProps{})
	return fluidui.NewFlex("textarea-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("message-label", "Message").For("message"),
		fluidui.NewTextarea("message", fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).WithHeight(fluidui.Px(110)),
		count)
}

func numberInputExample() fluidui.Element {
	status := fluidui.NewText("width-status", "Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex("number-input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput("width", fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput("duration", fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}

func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("search-status", "5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex("search-field-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField("search", fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}

func inputOTPExample() fluidui.Element {
	status := fluidui.NewText("code-status", "Enter the six-digit code", fluidui.TextProps{})
	return fluidui.NewFlex("input-otp-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewInputOTP("code", fluidui.InputOTPProps{
			Value: "428",
			Options: fluidui.InputOTPOptions{
				Groups:     []int{3, 3},
				Pattern:    fluidui.OTPDigits,
				OnComplete: func(code string) { status.Widget.Text = "Code " + code + " entered" },
			},
		}),
		status)
}

func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("continue", "Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex("checkbox-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex("terms-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("terms", fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}),
			fluidui.NewLabel("terms-label", "Accept the terms and conditions").For("terms")),
		fluidui.NewFlex("news-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("news", fluidui.CheckboxProps{Checked: true}),
			fluidui.NewLabel("news-label", "Send me product news").For("news")),
		fluidui.NewFlex("some-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("some", fluidui.CheckboxProps{Indeterminate: true}),
			fluidui.NewLabel("some-label", "Select all (some chosen)").For("some")),
		next)
}

func switchExample() fluidui.Element {
	status := fluidui.NewText("airplane-status", "Airplane mode is off", fluidui.TextProps{})
	return fluidui.NewFlex("switch-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex("airplane-row", fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch("airplane", fluidui.SwitchProps{
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Airplane mode is on"
					} else {
						status.Widget.Text = "Airplane mode is off"
					}
				},
			}),
			fluidui.NewLabel("airplane-label", "Airplane mode").For("airplane")),
		status,
		fluidui.NewFlex("wifi-row", fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch("wifi", fluidui.SwitchProps{Checked: true}),
			fluidui.NewLabel("wifi-label", "Wi-Fi").For("wifi")))
}

func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("plan-status", "Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex("radio-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup("plan", fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}),
		status)
}

func selectExample() fluidui.Element {
	status := fluidui.NewText("fruit-status", "Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex("select-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect("fruit", fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}),
		status)
}

func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("language-status", "Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex("native-select-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect("language", fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}

func comboboxExample() fluidui.Element {
	status := fluidui.NewText("framework-status", "Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex("combobox-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox("framework", fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}),
		status)
}

func sliderExample() fluidui.Element {
	volume := fluidui.NewText("volume-value", "Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex("slider-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider("volume", fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider("speed", fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}

func dialExample() fluidui.Element {
	size := fluidui.NewText("brush-size", "Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex("dial-example", fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial("brush", fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}

func tagInputExample() fluidui.Element {
	return fluidui.NewFlex("tag-input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput("topics", fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}

func datePickerExample() fluidui.Element {
	status := fluidui.NewText("date-status", "No date chosen", fluidui.TextProps{})
	return fluidui.NewFlex("date-picker-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDatePicker("due", fluidui.DatePickerProps{
			Placeholder: "Pick a due date",
			Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{
				Month: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			}},
			OnChange: func(chosen fluidui.CalendarSelection) {
				if len(chosen.Dates) > 0 {
					status.Widget.Text = "Due " + chosen.Dates[0].Format("2 January 2006")
				}
			},
		}),
		status)
}

func calendarExample() fluidui.Element {
	status := fluidui.NewText("range-status", "Pick a range", fluidui.TextProps{})
	return fluidui.NewFlex("calendar-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewCalendarControls("trip", fluidui.CalendarControlsProps{
			StartYear: 2025,
			EndYear:   2030,
			CalendarProps: fluidui.CalendarProps{
				Options: fluidui.CalendarOptions{
					Mode:       fluidui.CalendarRange,
					FixedWeeks: true,
					Month:      time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
					Selected: []time.Time{
						time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
						time.Date(2026, time.October, 16, 0, 0, 0, 0, time.UTC),
					},
				},
				OnChange: func(chosen fluidui.CalendarSelection) {
					status.Widget.Text = fmt.Sprintf("%d days selected", len(chosen.Dates))
				},
			},
		}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(280), NoShrink: true}),
		status)
}

func timePickerExample() fluidui.Element {
	status := fluidui.NewText("alarm-status", "Alarm at 07:30", fluidui.TextProps{})
	return fluidui.NewFlex("time-picker-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewTimePicker("alarm", fluidui.TimePickerProps{
			Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 7, Minute: 30}},
			OnChange: func(t fluidui.TimeOfDay) {
				status.Widget.Text = fmt.Sprintf("Alarm at %02d:%02d", t.Hour, t.Minute)
			},
		}),
		status)
}

func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("accent-status", "Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex("color-picker-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}

func fieldExample() fluidui.Element {
	return fluidui.NewFlex("field-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField("email-field", fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput("email", fluidui.InputProps{Placeholder: "name@example.com"})),
		// Error shows the message and marks the control invalid.
		fluidui.NewField("username-field", fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput("username", fluidui.InputProps{Value: "ab"})),
		fluidui.NewField("notify-field", fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch("notify", fluidui.SwitchProps{Checked: true})))
}

func labelExample() fluidui.Element {
	return fluidui.NewFlex("label-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("email-label", "Email address").For("email"),
		fluidui.NewInput("email", fluidui.InputProps{Placeholder: "name@example.com"}))
}
