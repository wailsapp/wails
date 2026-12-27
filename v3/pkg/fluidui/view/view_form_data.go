package view

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A form on a data-source edits its current record: its fields bind
// notes.current.title and the rest, and it submits to notes.save. Two things follow
// from that, which a form on a model of its own does not need.
//
// A save that refuses a value says which, with a *fluidui.FieldError, and the form
// shows the message on that field, as FormOf does, rather than in a toast. Several
// can come at once, in an errors.Join. A form with summary set lists them above its
// fields too.
//
// A form that clears after it submits starts a new record, with notes.new, rather
// than emptying the fields of the one it saved: that is still current, with its ID,
// so the next submit would change it instead of adding another.

// dataFormRenew is the new action of the data-source whose save a form submits to,
// or nil for a form that submits to anything else.
func dataFormRenew(bindings *Bindings, submit string) *fluidui.Action {
	source, ok := strings.CutSuffix(submit, ".save")
	if !ok || !bindings.fromSources[submit] || !bindings.fromSources[source+".new"] {
		return nil
	}
	action, ok := bindings.actions[source+".new"]
	if !ok {
		return nil
	}
	return &action
}

// renewing has a data-source's new action, as a New button runs it, clear the
// messages of the forms that save to that data-source once it has started the new
// record, and their summaries: what was refused of the last record says nothing of
// the next, and a required field left empty is not wrong before it is filled in.
func (v *View) renewing(name string, action fluidui.Action, bindings *Bindings) fluidui.Action {
	source, ok := strings.CutSuffix(name, ".new")
	if !ok || !bindings.fromSources[name] {
		return action
	}
	given := action.Done
	action.Done = func(err error) {
		if given != nil {
			given(err)
		}
		if err != nil {
			return
		}
		for _, event := range v.events {
			if event.name == "submit" && event.actionName == source+".save" {
				v.forms.ClearMessages(event.node.ID)
				v.showFieldProblems(event.node.ID, nil, nil)
			}
		}
	}
	return action
}

// dataFormSaves reports whether a form's submit is a data-source's save.
func dataFormSaves(bindings *Bindings, submit string) bool {
	return strings.HasSuffix(submit, ".save") && bindings.fromSources[submit]
}

// formDialog is the overlay of the dialog or sheet a form is in, which the form
// closes once a save to its data-source works, so that adding a record does not
// leave the dialog to be closed by hand each time. It is "" for a form in neither,
// and for one whose closeDialogOnSubmit is off, which stays open for the next record.
func (v *View) formDialog(form string) string {
	var found string
	var walk func(node *viewdoc.Node, dialog *viewdoc.Node) bool
	walk = func(node *viewdoc.Node, dialog *viewdoc.Node) bool {
		if node.ID == form {
			if closes, set := viewdoc.NodeProps(node)["closeDialogOnSubmit"].(bool); dialog != nil && (!set || closes) {
				found = viewdoc.OverlayID(dialog)
			}
			return true
		}
		if node.Type == "dialog" || node.Type == "sheet" {
			dialog = node
		}
		for _, child := range node.Children {
			if walk(child, dialog) {
				return true
			}
		}
		return false
	}
	walk(v.window.Root, nil)
	return found
}

// formFields finds the controls of a form's fields by the names a save may give
// them: the field a control binds, as notes.current.dueAt gives dueAt, and the
// node's own ID. Names are compared as fieldKey spells them. A field that has no line
// to show a message on, such as a tick box, is one only for a form with a summary to
// list it in: otherwise its refusal is the save's error, which the view shows as any
// refusal it cannot put on a field.
func (v *View) formFields(form string, inside map[string]bool) map[string]string {
	fields := map[string]string{}
	_, summary := v.native.UI.Lookup(viewdoc.FormSummaryID(viewdoc.WidgetID(form)))
	for _, binding := range v.bindings {
		if !inside[binding.node.ID] || !binding.twoWay || binding.target != "value" && binding.target != "checked" {
			continue
		}
		control := v.control(binding.node.ID)
		if control == nil {
			continue
		}
		if _, lined := v.native.UI.Lookup(viewdoc.WidgetID(binding.node.ID) + "::error"); !lined && !summary {
			continue
		}
		if field := boundField(binding.node, binding.target); field != "" {
			fields[fieldKey(field)] = control.ID
		}
		// A data-source's checks name a field by what binds it: notes.current.title.
		if binding.source != "" {
			fields[fieldKey(binding.source)] = control.ID
		}
		if _, taken := fields[fieldKey(binding.node.ID)]; !taken {
			fields[fieldKey(binding.node.ID)] = control.ID
		}
	}
	return fields
}

// boundField is the last part of what a node's target binds: title, for
// notes.current.title.
func boundField(node *viewdoc.Node, target string) string {
	var bindings map[string]struct {
		Source string `json:"source"`
	}
	raw, ok := node.Extra["bindings"]
	if !ok || json.Unmarshal(raw, &bindings) != nil {
		return ""
	}
	source := bindings[target].Source
	if source == "" {
		return ""
	}
	return source[strings.LastIndex(source, ".")+1:]
}

// fieldKey is a field's name as the form compares it: a data file's ID (due_at),
// its Go name (DueAt) and its name in a view (dueAt) are one field.
func fieldKey(name string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(strings.TrimSpace(name)))
}

// splitFieldErrors takes from err the field errors that name a field the form has,
// and returns them with whatever else err says. A save that refuses two values
// joins two errors, and each goes to its own field.
func splitFieldErrors(err error, known func(string) bool) (fields []*fluidui.FieldError, rest error) {
	if err == nil {
		return nil, nil
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var others []error
		for _, inner := range joined.Unwrap() {
			found, other := splitFieldErrors(inner, known)
			fields = append(fields, found...)
			if other != nil {
				others = append(others, other)
			}
		}
		return fields, errors.Join(others...)
	}
	var field *fluidui.FieldError
	if errors.As(err, &field) && known(field.Field) {
		return []*fluidui.FieldError{field}, nil
	}
	return nil, err
}

// catchFieldErrors has an action keep the field errors it returns for the form, and
// report only the rest. problems is read once the action's queue reaches the form's
// Done, which runs after it.
func catchFieldErrors(action fluidui.Action, fields map[string]string, problems *[]*fluidui.FieldError) fluidui.Action {
	known := func(name string) bool { _, ok := fields[fieldKey(name)]; return ok }
	filter := func(err error) error {
		found, rest := splitFieldErrors(err, known)
		*problems = append(*problems, found...)
		return rest
	}
	if action.Run != nil {
		run := action.Run
		action.Run = func() error { return filter(run()) }
	}
	action.With = action.With.Filtered(filter)
	return action
}

// showFieldProblems puts each problem on its field, and lists them in the form's
// summary, if it has one. None clears the summary.
func (v *View) showFieldProblems(form string, fields map[string]string, problems []*fluidui.FieldError) {
	var messages []string
	for _, problem := range problems {
		v.forms.SetFieldMessage(fields[fieldKey(problem.Field)], problem.Message)
		messages = append(messages, problem.Message)
	}
	summary, ok := v.native.UI.Lookup(viewdoc.FormSummaryID(viewdoc.WidgetID(form)))
	if !ok {
		return
	}
	switch len(messages) {
	case 0:
		summary.Text = ""
	case 1:
		summary.Text = "Fix this to save: " + messages[0]
	default:
		summary.Text = "Fix these to save: " + strings.Join(messages, "; ")
	}
	summary.Hidden = summary.Text == ""
}
