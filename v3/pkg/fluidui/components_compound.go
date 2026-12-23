package fluidui

import (
	"slices"
	"time"
)

type CalendarProps struct {
	Options       CalendarOptions
	Disabled      bool
	OnChange      func(CalendarSelection)
	OnMonthChange func(time.Time)
}

func NewCalendar(props CalendarProps) Element {
	return idNewCalendar(placeholderID(), props)
}

// idNewCalendar is NewCalendar with the ID it is given.
func idNewCalendar(id string, props CalendarProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: CalendarKind, Calendar: cloneElementCalendar(&props.Options),
		Disabled: props.Disabled, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(CalendarMonthChange, props.OnMonthChange))}}
}

type DatePickerProps struct {
	Options           DatePickerOptions
	Placeholder       string
	Disabled, Invalid bool
	OnChange          func(CalendarSelection)
	OnOpenChange      func(bool)
}

func NewDatePicker(props DatePickerProps) Element {
	return idNewDatePicker(placeholderID(), props)
}

// idNewDatePicker is NewDatePicker with the ID it is given.
func idNewDatePicker(id string, props DatePickerProps) Element {
	props.Options.Calendar = *cloneElementCalendar(&props.Options.Calendar)
	return Element{Widget: &Widget{ID: id, Kind: DatePickerKind, DatePicker: &props.Options, Placeholder: props.Placeholder,
		Disabled: props.Disabled, Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(OpenChange, props.OnOpenChange))}}
}

// TimePickerProps composes a native time-of-day field. Options carry the
// controlled value, precision, hour cycle and optional locale formatting.
// OnChange fires for committed values, including blur, Enter, Up/Down, wheel
// and stepper changes. OnCommit also reports explicit Enter and step
// completions.
type TimePickerProps struct {
	Options           TimePickerOptions
	Disabled, Invalid bool
	OnChange          func(TimeOfDay)
	OnCommit          func(TimeOfDay)
}

func NewTimePicker(props TimePickerProps) Element {
	return idNewTimePicker(placeholderID(), props)
}

// idNewTimePicker is NewTimePicker with the ID it is given.
func idNewTimePicker(id string, props TimePickerProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: TimePickerKind, TimePicker: &props.Options,
		Disabled: props.Disabled, Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnCommit))}}
}

type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}

func NewCommand(props CommandProps) Element {
	return idNewCommand(placeholderID(), props)
}

// idNewCommand is NewCommand with the ID it is given.
func idNewCommand(id string, props CommandProps) Element {
	return Element{Widget: &Widget{ID: id, Kind: CommandKind, Command: cloneElementCommand(&props.Options), Disabled: props.Disabled,
		OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnSelect))}}
}

type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}

func NewCombobox(props ComboboxProps) Element {
	return idNewCombobox(placeholderID(), props)
}

// idNewCombobox is NewCombobox with the ID it is given.
func idNewCombobox(id string, props ComboboxProps) Element {
	options := cloneElementWidget(&Widget{Combobox: &props.Options}).Combobox
	return Element{Widget: &Widget{ID: id, Kind: ComboboxKind, Combobox: options, Placeholder: props.Placeholder,
		Disabled: props.Disabled, Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange),
			elementValue(Commit, props.OnCommit), elementValue(ComboboxQueryChange, props.OnQueryChange), elementValue(OpenChange, props.OnOpenChange))}}
}

type InputOTPProps struct {
	Value              string
	Options            InputOTPOptions
	Disabled, Invalid  bool
	OnChange, OnCommit func(string)
}

func NewInputOTP(props InputOTPProps) Element {
	return idNewInputOTP(placeholderID(), props)
}

// idNewInputOTP is NewInputOTP with the ID it is given.
func idNewInputOTP(id string, props InputOTPProps) Element {
	props.Options.Groups = slices.Clone(props.Options.Groups)
	return Element{Widget: &Widget{ID: id, Kind: InputOTPKind, Text: props.Value, InputOTP: &props.Options, Disabled: props.Disabled,
		Invalid: props.Invalid, OnEvent: elementEvents(elementValue(Change, props.OnChange), elementValue(Commit, props.OnCommit))}}
}
