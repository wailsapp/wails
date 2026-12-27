package viewdoc

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"regexp"
	"slices"
	"strings"
)

// validatedTypes are the components with field rules and a bound error.
var validatedTypes = []string{"input", "textarea", "date"}

// formProperties adds what forms and their fields read to the imported catalogue.
func formProperties(spec *ComponentSpec) {
	requiredMessage := PropertySpec{Key: "requiredMessage", Label: "Required message", Type: "string", Group: "Behaviour", Default: "",
		Help: "Shown when a required field is empty. Leave empty for a default."}
	length := func(key, label string) PropertySpec {
		return PropertySpec{Key: key, Label: label, Type: "number", Group: "Behaviour", Default: 0., Min: bound(0), Step: bound(1), Help: "Characters; 0 means no limit."}
	}
	switch spec.Type {
	case "form":
		spec.Props = append(spec.Props, PropertySpec{Key: "reset", Label: "Clear after submit", Type: "bool", Group: "Behaviour", Default: false,
			Help: "After a successful submit, empty the form's text fields and the values bound two-way inside it. A form that saves a data-source's record starts a new one."},
			PropertySpec{Key: "summary", Label: "List problems above the fields", Type: "bool", Group: "Behaviour", Default: false,
				Help: "When a save refuses values, list why above the fields, as well as on each field."},
			PropertySpec{Key: "closeDialogOnSubmit", Label: "Close its dialog after saving", Type: "bool", Group: "Behaviour", Default: true,
				Help: "For a form in a Dialog or Sheet that saves a data-source's record: once the save stores it, the dialog closes. A save that refuses a value keeps it open. Turn off to keep it open for the next record."})
		spec.Defaults["reset"], spec.Defaults["summary"] = false, false
	case "button":
		spec.Props[slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == "buttonType" })].Help =
			"In a form, submit sends it. With no submit button, the form's last primary button sends it."
	case "input":
		spec.Props = append(spec.Props, requiredMessage,
			PropertySpec{Key: "pattern", Label: "Pattern", Type: "string", Group: "Behaviour", Default: "", Help: "A regular expression the whole value must match."},
			length("minlength", "Minimum length"), length("maxlength", "Maximum length"),
			PropertySpec{Key: "min", Label: "Minimum", Type: "string", Group: "Behaviour", Default: "", Help: "The lowest number allowed. Makes this a number field."},
			PropertySpec{Key: "max", Label: "Maximum", Type: "string", Group: "Behaviour", Default: "", Help: "The highest number allowed. Makes this a number field."})
	case "textarea":
		spec.Props = append(spec.Props, PropertySpec{Key: "required", Label: "Required", Type: "bool", Group: "State", Default: false},
			requiredMessage, length("minlength", "Minimum length"), length("maxlength", "Maximum length"))
		spec.Defaults["required"] = false
	case "date":
		spec.Props = append(spec.Props, requiredMessage)
	}
}

// formScope is the form being compiled. form is nil when nothing will run it.
type formScope struct {
	form    *fluidui.Form
	chosen  []*fluidui.Widget // buttons with buttonType submit
	primary *fluidui.Widget   // the last primary button
}

// live reports whether the compiled controls will respond to input.
func (b *widgetCompiler) live() bool { return !b.design && b.options.Forms != nil }

// enterForm makes fields and buttons compiled until leave belong to n. The form
// submits from its buttons with buttonType submit, or else its last primary one.
func (b *widgetCompiler) enterForm(n *Node, p Props) (leave func()) {
	outer := b.form
	scope := &formScope{}
	if b.live() {
		scope.form = b.options.Forms.Form(n.ID, p.flag("reset"))
	}
	if p.flag("summary") {
		b.formSummary(n)
	}
	b.form = scope
	return func() {
		b.form = outer
		if scope.form == nil {
			return
		}
		buttons := scope.chosen
		if len(buttons) == 0 && scope.primary != nil {
			buttons = []*fluidui.Widget{scope.primary}
		}
		for _, button := range buttons {
			scope.form.Button(button)
		}
	}
}

// shortWindow is the height at and below which a field's error lies over the gap
// under the field.
const shortWindow = 400

// field adds what a compiled control needs from its form, and its rules.
func (b *widgetCompiler) field(n *Node, w, control *fluidui.Widget, p Props) {
	switch n.Type {
	case "button":
		b.formButton(n, control, p)
		return
	case "input", "search", "textarea", "date":
	case "select":
		// A select has no rules of its own, but a save can refuse its value.
		if !DataFormField(n) {
			return
		}
	default:
		return
	}
	checked := validated(n, p)
	// A field of a data-source's record can show an error too, because a save can
	// refuse its value. It has no rules of its own to break as the person types, so
	// its message lies over the gap under it, as in a short window, and the form
	// keeps the shape it had: see DataFormField.
	refusable := !checked && control != w && DataFormField(n)
	var rules fluidui.FieldRules
	errorID := ""
	if checked || refusable {
		rules = b.fieldRules(n, p)
		errorID = w.ID + "::error"
		message := fluidui.NewFieldError("").ID(errorID).Widget
		message.Parent = w.ID
		if b.short || refusable {
			// Taking a line would push the form's buttons out of the window, just as
			// the person goes to press one. The gap below the field can hold it.
			message.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Right: fluidui.Px(0), Top: fluidui.Percent(100)}
		} else {
			// The message has its line from the start, so that nothing below moves when
			// it appears: the person has just pressed the button that is there.
			row := &fluidui.Widget{ID: errorID + "-row", Parent: w.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, MinHeight: fluidui.Px(fluidui.FieldErrorHeight), NoShrink: true}}
			b.add(row)
			message.Parent = row.ID
		}
		b.add(message)
		control.Accessibility = &fluidui.AccessibilityOptions{DescribedBy: []string{errorID}}
	}
	var form *fluidui.Form
	if b.form != nil {
		form = b.form.form
	}
	if b.live() && (checked || refusable || form != nil) {
		b.options.Forms.Field(form, control, errorID, rules)
	}
}

// formButton notes a button that might send the form.
func (b *widgetCompiler) formButton(n *Node, control *fluidui.Widget, p Props) {
	if b.form == nil {
		if p.str("buttonType") == "submit" {
			b.note(n, "buttonType", "A submit button does nothing outside a form")
		}
		return
	}
	if p.str("buttonType") == "submit" {
		b.form.chosen = append(b.form.chosen, control)
	}
	if p.str("variant") == "primary" {
		b.form.primary = control
	}
}

// validated reports whether a node can show an error. Other fields keep the plain
// shape of a control with nothing around it.
func validated(n *Node, p Props) bool {
	if !slices.Contains(validatedTypes, n.Type) {
		return false
	}
	var bindings map[string]json.RawMessage
	if raw, ok := n.Extra["bindings"]; ok && json.Unmarshal(raw, &bindings) == nil && bindings["error"] != nil {
		return true
	}
	switch p.str("inputType") {
	case "email", "url", "number":
		return true
	}
	return p.flag("required") || p.num("minlength", 0) > 0 || p.num("maxlength", 0) > 0 ||
		slices.ContainsFunc([]string{"pattern", "min", "max", "step"}, func(key string) bool { return strings.TrimSpace(p.str(key)) != "" })
}

// fieldLabel is a control's caption. Required is stated, not shown by colour alone.
func fieldLabel(p Props) string {
	if label := p.str("label"); label != "" && p.flag("required") {
		return label + " *"
	}
	return p.str("label")
}

// fieldRules reads a node's rules, and reports the ones that cannot work.
func (b *widgetCompiler) fieldRules(n *Node, p Props) fluidui.FieldRules {
	rules := fluidui.FieldRules{Required: p.flag("required"), RequiredMessage: p.str("requiredMessage"),
		MinLength: int(p.num("minlength", 0)), MaxLength: int(p.num("maxlength", 0))}
	if label := p.str("label"); rules.RequiredMessage == "" && label != "" {
		rules.RequiredMessage = label + " is required."
	}
	if n.Type == "date" {
		rules.Earliest, rules.Latest = strings.TrimSpace(p.str("min")), strings.TrimSpace(p.str("max"))
		return rules
	}
	if source := p.str("pattern"); source != "" {
		pattern, err := regexp.Compile(`^(?:` + source + `)$`)
		if err != nil {
			b.issueOn(n, "pattern", fmt.Sprintf("%q is not a regular expression: %v", source, err))
		}
		rules.Pattern = pattern
	}
	switch p.str("inputType") {
	case "email", "url":
		rules.Format = p.str("inputType")
	}
	number := func(key string) *float64 {
		text := strings.TrimSpace(p.str(key))
		if text == "" {
			return nil
		}
		rules.Number = true
		if key == "step" && text == "any" {
			return nil
		}
		value, ok := fluidui.ParseFieldNumber(text)
		if !ok || key == "step" && value <= 0 {
			b.issueOn(n, key, fmt.Sprintf("%q is not a usable number", text))
			return nil
		}
		return &value
	}
	rules.Min, rules.Max, rules.Step = number("min"), number("max"), number("step")
	rules.Number = rules.Number || p.str("inputType") == "number"
	return rules
}
