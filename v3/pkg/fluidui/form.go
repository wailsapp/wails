package fluidui

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// numberForm is what a number field accepts. strconv alone also takes hexadecimal
// and "inf", which nobody means.
var numberForm = regexp.MustCompile(`^[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?$`)

// ParseFieldNumber reads a number the way a number field does.
func ParseFieldNumber(text string) (float64, bool) {
	number, err := strconv.ParseFloat(text, 64)
	return number, err == nil && numberForm.MatchString(text)
}

// FieldRules says what a field accepts. An empty value only ever fails Required.
type FieldRules struct {
	Required bool
	// RequiredMessage replaces the default message.
	RequiredMessage string
	// Format is "email", "url" or empty.
	Format string
	// Number accepts only numbers, as Min, Max and Step need.
	Number bool
	// Whole accepts only whole numbers, as an int field does: 1.5 is refused, where
	// it would otherwise wait unsaved for the fraction to go.
	Whole bool
	// Pattern must match. Anchor it to match the whole value.
	Pattern              *regexp.Regexp
	MinLength, MaxLength int
	Min, Max, Step       *float64
	// Earliest and Latest bound a date, as YYYY-MM-DD, or a time, as HH:MM.
	Earliest, Latest string
}

// Problem is what is wrong with a value, or "" when nothing is.
func (r FieldRules) Problem(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		switch {
		case !r.Required:
			return ""
		case r.RequiredMessage != "":
			return r.RequiredMessage
		}
		return "This field is required."
	}
	switch {
	case r.Earliest != "" && trimmed < r.Earliest:
		return "Choose " + r.Earliest + " or later."
	case r.Latest != "" && trimmed > r.Latest:
		return "Choose " + r.Latest + " or earlier."
	case r.Format == "email" && !isEmail(trimmed):
		return "Enter an email address."
	case r.Format == "url" && !isURL(trimmed):
		return "Enter a full address, such as https://example.com."
	case r.Pattern != nil && !r.Pattern.MatchString(value):
		return "Enter a value in the expected format."
	case r.MinLength > 0 && utf8.RuneCountInString(value) < r.MinLength:
		return fmt.Sprintf("Use at least %d characters.", r.MinLength)
	case r.MaxLength > 0 && utf8.RuneCountInString(value) > r.MaxLength:
		return fmt.Sprintf("Use at most %d characters.", r.MaxLength)
	}
	if !r.Number && !r.Whole {
		return ""
	}
	number, ok := ParseFieldNumber(trimmed)
	switch {
	case !ok:
		return "Enter a number."
	case r.Whole && number != math.Trunc(number):
		return "Enter a whole number."
	case r.Min != nil && number < *r.Min:
		return "Enter " + formatFieldNumber(*r.Min) + " or more."
	case r.Max != nil && number > *r.Max:
		return "Enter " + formatFieldNumber(*r.Max) + " or less."
	case r.Step != nil && !onStep(number, *r.Step, r.Min):
		if r.Min != nil && *r.Min != 0 {
			return "Use steps of " + formatFieldNumber(*r.Step) + " from " + formatFieldNumber(*r.Min) + "."
		}
		return "Use steps of " + formatFieldNumber(*r.Step) + "."
	}
	return ""
}

func formatFieldNumber(number float64) string { return strconv.FormatFloat(number, 'f', -1, 64) }

// onStep reports whether number is a whole count of steps from base, or from zero.
func onStep(number, step float64, base *float64) bool {
	if base != nil {
		number -= *base
	}
	count := number / step
	return math.Abs(count-math.Round(count)) <= 1e-9*max(1, math.Abs(count))
}

// isEmail accepts what a browser's email field does, without its ASCII limit.
func isEmail(value string) bool {
	local, domain, found := strings.Cut(value, "@")
	return found && local != "" && domain != "" && !strings.ContainsAny(value, " \t\r\n") && !strings.Contains(domain, "@") &&
		!strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".") && !strings.Contains(domain, "..")
}

func isURL(value string) bool {
	address, err := url.Parse(value)
	return err == nil && address.Scheme != "" && (address.Host != "" || address.Opaque != "") && !strings.ContainsAny(value, " \t\r\n")
}

// Forms runs the forms and validated fields of a UI. Connect widget definitions
// to it before adding them. Fields check when they are left and when their form
// submits. Enter in a single-line field submits its form, as does a Form.Button;
// Enter in a textarea does not. Failing fields show their message and are marked
// Invalid, and focus moves to the first of them. Hidden, disabled and read-only
// fields pass. Everything here runs on the UI goroutine.
type Forms struct {
	// Submit runs what a valid form does and calls done when it has finished, on
	// the UI goroutine. done reports whether the form cleared itself. A form's
	// buttons hold until then, so it cannot submit twice. Nil submits at once.
	Submit func(form string, done func(ok bool) (reset bool))

	view   *UI
	fields map[string]*formField
	forms  []*Form
	// controls finds a control from its ID or its Field's, for FormOf.
	controls map[string]string
}

// Form is one form of Forms.
type Form struct {
	id      string
	reset   bool
	forms   *Forms
	fields  []*formField
	buttons []string
	held    []bool // what each button's Disabled was before submitting
	busy    bool
}

type formField struct {
	form           *Form
	control, label string
	rules          FieldRules
	message        string // what is showing
	set            string // what SetFieldMessage last set
	armed          bool   // focused since the last check, so leaving it checks it
}

// NewForms creates the forms of view.
func NewForms(view *UI) *Forms {
	forms := &Forms{view: view, fields: map[string]*formField{}}
	if view != unmounted {
		view.forms = append(view.forms, forms)
	}
	return forms
}

// Form creates a form. With reset, a successful submit empties its fields.
func (f *Forms) Form(id string, reset bool) *Form {
	form := &Form{id: id, reset: reset, forms: f}
	f.forms = append(f.forms, form)
	return form
}

// renameIDs gives what the forms hold their elements' final IDs, as a window names
// the elements that were added with none.
func (f *Forms) renameIDs(rename func(string) string) {
	fields := make(map[string]*formField, len(f.fields))
	for _, field := range f.fields {
		field.control, field.label = rename(field.control), rename(field.label)
		fields[field.control] = field
	}
	f.fields = fields
	for _, form := range f.forms {
		form.id = rename(form.id)
		for i, id := range form.buttons {
			form.buttons[i] = rename(id)
		}
	}
	controls := make(map[string]string, len(f.controls))
	for id, control := range f.controls {
		controls[rename(id)] = rename(control)
	}
	f.controls = controls
}

// Field connects a control's definition to its rules, and to form unless that is
// nil. errorID names the NewFieldError to show messages in; a Field element's is
// its ID plus "::error".
func (f *Forms) Field(form *Form, control *Widget, errorID string, rules FieldRules) {
	field := &formField{form: form, control: control.ID, label: errorID, rules: rules}
	f.fields[control.ID] = field
	if form != nil {
		form.fields = append(form.fields, field)
	}
	listen(control, func(event Event) {
		switch event.Type {
		case Focus:
			field.armed = true
		case Blur:
			// An open date picker has moved focus to its own calendar.
			if control, ok := f.view.Lookup(field.control); ok && field.armed && !control.Open {
				field.armed = false
				f.check(field)
			}
		case Change:
			field.set = ""
			if field.message != "" {
				f.check(field)
			}
		case Commit:
			if field.form != nil {
				f.submit(field.form)
			}
		}
	})
}

// Button makes pressing a button's definition submit the form. With any buttons,
// Enter stops submitting while they are all disabled.
func (form *Form) Button(button *Widget) {
	form.buttons = append(form.buttons, button.ID)
	listen(button, func(event Event) {
		if event.Type == Click {
			form.forms.submit(form)
		}
	})
}

func listen(w *Widget, handle func(Event)) {
	previous := w.OnEvent
	w.OnEvent = func(event Event) {
		if previous != nil {
			previous(event)
		}
		handle(event)
	}
}

// check applies a field's rules, shows the outcome and reports whether it passed.
func (f *Forms) check(field *formField) bool {
	message := ""
	if control, ok := f.view.Lookup(field.control); ok && f.view.Visible(control.ID) && f.view.Enabled(control.ID) && !control.ReadOnly {
		if message = field.rules.Problem(f.value(control)); message == "" {
			message = field.set
		}
	}
	f.show(field, message)
	return message == ""
}

func (f *Forms) value(control *Widget) string {
	selection, err := f.view.DatePickerSelection(control.ID)
	switch {
	case err != nil:
		return control.Text
	case len(selection.Dates) > 0:
		return selection.Dates[0].Format(time.DateOnly)
	}
	return ""
}

func (f *Forms) show(field *formField, message string) {
	field.message = message
	if control, ok := f.view.Lookup(field.control); ok {
		control.Invalid = message != ""
	}
	if label, ok := f.view.Lookup(field.label); ok {
		label.Text, label.Hidden = message, message == ""
	}
}

// SetFieldMessage shows an error from outside the rules on a field, such as a
// server's. Empty takes it away, and leaves a message from the rules alone. It
// lasts until the user edits the field or the form next submits, and one still
// set when a submit finishes means that submit failed.
func (f *Forms) SetFieldMessage(control, message string) {
	field := f.fields[control]
	if field == nil {
		return
	}
	previous := field.set
	field.set = message
	if message != "" || field.message == previous {
		f.show(field, message)
	}
}

// ClearMessages takes away every message the fields of form show, its rules' and those
// set from outside, as a form that starts on another record does: what was refused of
// the last one says nothing of the next. Its fields are checked again once they are
// next left or submitted.
func (f *Forms) ClearMessages(form string) {
	for _, field := range f.fields {
		if field.form != nil && field.form.id == form {
			field.set, field.armed = "", false
			f.show(field, "")
		}
	}
}

// WholeNumbers makes a field refuse a fraction, as one bound to an int is: what is
// typed there waits unsaved until it is a whole number, and this says why. A control
// that is no form's field is left as it is.
func (f *Forms) WholeNumbers(control string) {
	if field := f.fields[control]; field != nil {
		field.rules.Whole = true
	}
}

// Revalidate rechecks a field showing an error, after its value changes in code.
func (f *Forms) Revalidate(control string) {
	if field := f.fields[control]; field != nil && field.message != "" {
		f.check(field)
	}
}

// submit sends a form unless something stops it: it is already sending, every
// button that could send it is disabled, or a field fails.
func (f *Forms) submit(form *Form) {
	if form.busy || len(form.buttons) > 0 && !slices.ContainsFunc(form.buttons, f.view.Enabled) {
		return
	}
	var first *formField
	for _, field := range form.fields {
		field.set = ""
		if !f.check(field) && first == nil {
			first = field
		}
	}
	if first != nil {
		f.view.FocusWidget(first.control)
		return
	}
	form.busy = true
	form.held = form.held[:0]
	for _, id := range form.buttons {
		button, _ := f.view.Lookup(id)
		form.held = append(form.held, button.Disabled)
		button.Disabled = true
	}
	done := func(ok bool) bool { return f.finish(form, ok) }
	if f.Submit == nil {
		done(true)
		return
	}
	f.Submit(form.id, done)
}

// finish ends a submit. A message set from outside means it failed, whatever the
// action returned, and takes focus as a failing rule would.
func (f *Forms) finish(form *Form, ok bool) (reset bool) {
	form.busy = false
	for i, id := range form.buttons {
		if button, found := f.view.Lookup(id); found {
			button.Disabled = form.held[i]
		}
	}
	for _, field := range form.fields {
		if field.set != "" {
			f.view.FocusWidget(field.control)
			return false
		}
	}
	if !ok || !form.reset {
		return false
	}
	for _, field := range form.fields {
		if control, found := f.view.Lookup(field.control); found {
			control.Text = ""
			_ = f.view.SetDatePickerSelection(control.ID)
		}
		field.armed = false // Still focused after Enter, and leaving it is no attempt.
		f.show(field, "")
	}
	return true
}
