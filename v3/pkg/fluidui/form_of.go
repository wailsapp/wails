package fluidui

import (
	"errors"
	"fmt"
)

// FieldError is what a submit function returns to put a message on one field of a
// form, rather than in a toast. Field names the Field element or the control.
type FieldError struct {
	Field, Message string
}

func (e *FieldError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// FormOf is a form on a struct. Its fields bind to parts of r, usually with FieldOf,
// and a valid submit passes the whole value to submit:
//
//	fluidui.FormOf(
//		current, save,
//		fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
//		fluidui.Textarea().BindValue(body),
//		fluidui.Button("Save"))
//
// It is a column of its children, and any modifier applies to that column. Forms
// checks it: a Required field cannot be empty, and shows why in its error text as it
// is left and as the form submits, with focus going to the first that fails. Enter
// in a single-line field submits, as does the last Button of the default variant.
//
// submit runs through the window's action queue, off the UI thread, with r's value
// when the form was submitted. Until it returns the button is held, so a form cannot
// submit twice. An error shows as any failed action's does, and a *FieldError shows
// on its field instead. Use Into with a *Forms to reach the form, for
// Forms.SetFieldMessage.
func FormOf[T any](r Ref[T], submit func(T) error, children ...Element) Element {
	return idFormOf[T](placeholderID(), r, submit, children...)
}

// idFormOf is FormOf with the ID it is given.
func idFormOf[T any](id string, r Ref[T], submit func(T) error, children ...Element) Element {
	if r == nil || submit == nil {
		return failedElement(id, errors.New("a form needs a Ref and a submit function"))
	}
	forms := NewForms(unmounted)
	form := forms.Form(id, false)
	built := resolveForm(forms, form, children)
	forms.controls = built.controls
	root := idFlexColumn(id, built.children...).Gap(12)
	// The form's ID is final only when it is added: until then it may be a placeholder.
	id = ""
	formID := func() string { return root.Widget.ID }
	forms.Submit = func(_ string, done func(ok bool) (reset bool)) {
		var problem *FieldError
		forms.view.Enqueue(Action{Name: formID(), With: With(r, func(value T) error {
			err := submit(value)
			if errors.As(err, &problem) {
				return nil
			}
			return err
		}), Done: func(err error) {
			if problem != nil {
				if control, ok := forms.controls[problem.Field]; ok {
					forms.SetFieldMessage(control, problem.Message)
				} else {
					forms.view.failed(formID(), problem)
				}
			}
			forms.view.Quietly(func() { done(err == nil && problem == nil) })
		}})
	}
	return mounted(root, forms, func(view *UI) {
		form.id = formID()
		forms.view = view
		view.forms = append(view.forms, forms)
	}, func(view *UI) error {
		_, err := Bind(view, formID(), r, Target[T]{Name: "form", OneWay: true, Apply: func(view *UI, _ *Widget, _ T) error {
			// What the value's own bindings show may not have landed yet.
			view.Post(forms.revalidateAll)
			return nil
		}})
		return err
	})
}

// formContents is a form's children, resolved and connected to it.
type formContents struct {
	children []Element
	// controls finds a control from its ID or its Field's.
	controls map[string]string
}

// resolveForm builds the form's children and connects what it finds in them, as a
// view file's form does: every text field, and the last primary button.
func resolveForm(forms *Forms, form *Form, children []Element) formContents {
	contents := formContents{children: make([]Element, len(children)), controls: map[string]string{}}
	fields := map[string]*fieldState{}
	errorIDs := map[string]string{}
	var primary *Widget
	var visit func(Element) Element
	visit = func(e Element) Element {
		e = e.built()
		w := e.Widget
		if w == nil {
			return e
		}
		if w.component != nil {
			if state, ok := w.component.state.(*fieldState); ok {
				fields[state.controlID] = state
				errorIDs[state.controlID] = w.ID + "::error"
				contents.controls[w.ID] = state.controlID
			}
		}
		switch {
		case w.Kind == InputKind || w.Kind == TextareaKind:
			contents.controls[w.ID] = w.ID
			var rules FieldRules
			if state := fields[w.ID]; state != nil {
				rules.Required = state.required
			}
			forms.Field(form, w, errorIDs[w.ID], rules)
		case w.Kind == ButtonKind && (w.Variant == "" || w.Variant == Default):
			primary = w
		}
		children := make([]Element, len(e.Children))
		for i, child := range e.Children {
			children[i] = visit(child)
		}
		e.Children = children
		return e
	}
	for i, child := range children {
		contents.children[i] = visit(child)
	}
	if primary != nil {
		form.Button(primary)
	}
	return contents
}

// revalidateAll brings every message up to date with a value changed in code, which
// also takes away what was said of the value before.
func (f *Forms) revalidateAll() {
	for _, field := range f.fields {
		field.set = ""
		if field.message != "" {
			f.check(field)
		}
	}
}
